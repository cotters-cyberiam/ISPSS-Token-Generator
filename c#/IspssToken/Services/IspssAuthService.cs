using System.Net.Http.Json;
using System.Text.Json;
using IspssToken.Models;

namespace IspssToken.Services;

public class IspssAuthService
{
    private readonly HttpClient _http;
    private readonly IConsoleUI _console;
    private static readonly JsonSerializerOptions JsonOptions = new()
    {
        PropertyNamingPolicy = JsonNamingPolicy.CamelCase
    };

    public IspssAuthService(HttpClient http, IConsoleUI console)
    {
        _http = http;
        _console = console;
    }

    public async Task<string> AuthenticateAsync(string username, bool asPassSession, string? pcloudBaseUrl)
    {
        var startResponse = await StartAuthenticationAsync(username);
        var sessionId = startResponse.Result.SessionId;
        var tenantId = startResponse.Result.TenantId;
        var challenges = startResponse.Result.Challenges;

        AdvanceAuthenticationResponse? lastResponse = null;

        foreach (var challenge in challenges)
        {
            Mechanism mechanism;
            if (challenge.Mechanisms.Count == 1)
            {
                mechanism = challenge.Mechanisms[0];
            }
            else
            {
                mechanism = _console.SelectMechanism(challenge.Mechanisms);
            }

            lastResponse = await HandleChallengeAsync(sessionId, tenantId, mechanism);
        }

        if (lastResponse == null || !lastResponse.Success)
        {
            throw new InvalidOperationException(lastResponse?.Message ?? "Authentication failed.");
        }

        var token = lastResponse.Result.Token
            ?? throw new InvalidOperationException("No token in response.");

        if (asPassSession)
        {
            var externalVersion = await GetPCloudExternalVersionAsync(pcloudBaseUrl!, token);
            var session = new PassSession
            {
                User = username,
                BaseUri = $"{pcloudBaseUrl}/PasswordVault",
                ExternalVersion = externalVersion,
                Token = token
            };
            return JsonSerializer.Serialize(session, JsonOptions);
        }

        return token;
    }

    private async Task<StartAuthenticationResponse> StartAuthenticationAsync(string username)
    {
        var request = new StartAuthenticationRequest
        {
            User = username,
            Version = "1.0"
        };

        var response = await _http.PostAsJsonAsync("/Security/StartAuthentication", request, JsonOptions);
        response.EnsureSuccessStatusCode();

        var result = await response.Content.ReadFromJsonAsync<StartAuthenticationResponse>(JsonOptions)
            ?? throw new InvalidOperationException("Failed to parse StartAuthentication response.");

        return result;
    }

    private async Task<AdvanceAuthenticationResponse> HandleChallengeAsync(
        string sessionId, string tenantId, Mechanism mechanism)
    {
        var body = new AdvanceAuthenticationRequest
        {
            SessionId = sessionId,
            Tenant = tenantId,
            MechanismId = mechanism.MechanismId
        };

        if (mechanism.AnswerType == "Text")
        {
            body.Action = "Answer";
            body.Answer = _console.ReadPassword(mechanism.PromptMechChosen);
            return await AdvanceAuthenticationAsync(body);
        }

        if (mechanism.AnswerType is "StartTextOob" or "StartOob")
        {
            body.Action = "StartOOB";
            var response = await AdvanceAuthenticationAsync(body);

            if (mechanism.Name == "DUO")
            {
                _console.WriteWarning("Launching browser for Duo authentication...");
                if (!string.IsNullOrEmpty(mechanism.ThirdPartyMfaRequest))
                {
                    _console.OpenBrowser(mechanism.ThirdPartyMfaRequest);
                }
            }

            if (mechanism.AnswerType == "StartTextOob" && mechanism.Name != "OATH")
            {
                _console.WriteMessage(mechanism.PromptMechChosen);
            }

            return await PollForCompletionAsync(sessionId, tenantId, mechanism, body);
        }

        throw new InvalidOperationException($"Unsupported mechanism answer type: {mechanism.AnswerType}");
    }

    private async Task<AdvanceAuthenticationResponse> PollForCompletionAsync(
        string sessionId, string tenantId, Mechanism mechanism, AdvanceAuthenticationRequest body)
    {
        if (mechanism.Name == "OATH")
        {
            var code = _console.ReadInput("Enter OATH OTP code");
            var answerBody = new AdvanceAuthenticationRequest
            {
                SessionId = sessionId,
                Tenant = tenantId,
                MechanismId = mechanism.MechanismId,
                Action = "Answer",
                Answer = code
            };
            return await AdvanceAuthenticationAsync(answerBody);
        }

        _console.WriteMessage("Code: (or press Enter to poll)");

        while (true)
        {
            var code = _console.ReadInputSilent(2);

            AdvanceAuthenticationRequest pollBody;
            if (!string.IsNullOrEmpty(code))
            {
                pollBody = new AdvanceAuthenticationRequest
                {
                    SessionId = sessionId,
                    Tenant = tenantId,
                    MechanismId = mechanism.MechanismId,
                    Action = "Answer",
                    Answer = code
                };
            }
            else
            {
                pollBody = new AdvanceAuthenticationRequest
                {
                    SessionId = sessionId,
                    Tenant = tenantId,
                    MechanismId = mechanism.MechanismId,
                    Action = "Poll"
                };
            }

            var response = await AdvanceAuthenticationAsync(pollBody);

            if (response.Result.Summary != "OobPending")
            {
                return response;
            }
        }
    }

    private async Task<AdvanceAuthenticationResponse> AdvanceAuthenticationAsync(
        AdvanceAuthenticationRequest request)
    {
        var response = await _http.PostAsJsonAsync("/Security/AdvanceAuthentication", request, JsonOptions);
        response.EnsureSuccessStatusCode();

        return await response.Content.ReadFromJsonAsync<AdvanceAuthenticationResponse>(JsonOptions)
            ?? throw new InvalidOperationException("Failed to parse AdvanceAuthentication response.");
    }

    private async Task<string> GetPCloudExternalVersionAsync(string pcloudBaseUrl, string token)
    {
        using var request = new HttpRequestMessage(HttpMethod.Get,
            $"{pcloudBaseUrl}/PasswordVault/WebServices/PIMServices.svc/Server");
        request.Headers.Authorization =
            new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", token);

        var response = await _http.SendAsync(request);
        response.EnsureSuccessStatusCode();

        var content = await response.Content.ReadAsStringAsync();
        var doc = JsonDocument.Parse(content);
        return doc.RootElement.GetProperty("ExternalVersion").GetString() ?? "Unknown";
    }
}
