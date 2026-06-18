using System.Net;
using System.Text.Json;
using IspssToken.Models;
using IspssToken.Services;
using RichardSzalay.MockHttp;

namespace IspssToken.Tests.Auth;

public class IspssAuthServiceTests
{
    private static readonly JsonSerializerOptions JsonOptions = new()
    {
        PropertyNamingPolicy = JsonNamingPolicy.CamelCase
    };

    private static readonly string SessionId = "test-session-id";
    private static readonly string TenantId = "test-tenant-id";

    private static readonly Mechanism TextMechanism = new()
    {
        MechanismId = "text-mech-id",
        Name = "Password",
        AnswerType = "Text",
        PromptMechChosen = "Enter your password",
        PromptSelectMech = "Password authentication"
    };

    private static readonly Mechanism OobMechanism = new()
    {
        MechanismId = "oob-mech-id",
        Name = "Email",
        AnswerType = "StartOob",
        PromptMechChosen = "Check your email for the code",
        PromptSelectMech = "Email OTP"
    };

    private static readonly Mechanism OathMechanism = new()
    {
        MechanismId = "oath-mech-id",
        Name = "OATH",
        AnswerType = "StartTextOob",
        PromptMechChosen = "Enter OATH code",
        PromptSelectMech = "OATH OTP"
    };

    private static readonly Mechanism DuoMechanism = new()
    {
        MechanismId = "duo-mech-id",
        Name = "DUO",
        AnswerType = "StartOob",
        PromptMechChosen = "Approve Duo request",
        PromptSelectMech = "Duo Push",
        ThirdPartyMfaRequest = "https://duo.example.com/auth"
    };

    private static readonly Mechanism StartTextOobMechanism = new()
    {
        MechanismId = "st-oob-mech-id",
        Name = "SMS",
        AnswerType = "StartTextOob",
        PromptMechChosen = "SMS code sent to your phone",
        PromptSelectMech = "SMS OTP"
    };

    private static string StartAuthResponse(Challenge challenge)
        => StartAuthResponse([challenge]);

    private static string StartAuthResponse(List<Challenge> challenges)
    {
        var response = new StartAuthenticationResponse
        {
            Result = new StartAuthenticationResult
            {
                SessionId = SessionId,
                TenantId = TenantId,
                Challenges = challenges
            }
        };
        return JsonSerializer.Serialize(response, JsonOptions);
    }

    private static string AdvAuthResponse(bool success, string? summary = null, string? token = null, string? message = null)
    {
        var response = new AdvanceAuthenticationResponse
        {
            Success = success,
            Result = new AdvanceAuthenticationResult
            {
                Summary = summary,
                Token = token
            },
            Message = message
        };
        return JsonSerializer.Serialize(response, JsonOptions);
    }

    private static Task<HttpResponseMessage> JsonResponse(string json, HttpStatusCode status = HttpStatusCode.OK)
        => Task.FromResult<HttpResponseMessage>(
            new(status) { Content = new StringContent(json, System.Text.Encoding.UTF8, "application/json") });

    [Fact]
    public async Task AuthenticateAsync_WithTextMechanism_ReturnsToken()
    {
        var mockHttp = new MockHttpMessageHandler();
        mockHttp.Expect(HttpMethod.Post, "/Security/StartAuthentication")
            .Respond(async () => await JsonResponse(StartAuthResponse(new Challenge { Mechanisms = [TextMechanism] })));
        mockHttp.Expect(HttpMethod.Post, "/Security/AdvanceAuthentication")
            .Respond(async () => await JsonResponse(AdvAuthResponse(true, summary: "Success", token: "test-jwt-token")));

        var console = new MockConsoleUI();
        console.PasswordQueue.Enqueue("mypassword");

        var service = CreateService(mockHttp, console);
        var result = await service.AuthenticateAsync("testuser", false, null);

        Assert.Equal("test-jwt-token", result);
        mockHttp.VerifyNoOutstandingExpectation();
    }

    [Fact]
    public async Task AuthenticateAsync_WithOobMechanism_PollsUntilSuccess()
    {
        var mockHttp = new MockHttpMessageHandler();
        mockHttp.Expect(HttpMethod.Post, "/Security/StartAuthentication")
            .Respond(async () => await JsonResponse(StartAuthResponse(new Challenge { Mechanisms = [OobMechanism] })));

        var responses = new Queue<string>([
            AdvAuthResponse(true, summary: "OobPending"),
            AdvAuthResponse(true, summary: "OobPending"),
            AdvAuthResponse(true, summary: "Success", token: "test-jwt-token")
        ]);
        mockHttp.When(HttpMethod.Post, "/Security/AdvanceAuthentication")
            .Respond(async () => await JsonResponse(responses.Dequeue()));

        var console = new MockConsoleUI();
        console.TimeoutInputQueue.Enqueue(null);
        console.TimeoutInputQueue.Enqueue("123456");

        var service = CreateService(mockHttp, console);
        var result = await service.AuthenticateAsync("testuser", false, null);

        Assert.Equal("test-jwt-token", result);
    }

    [Fact]
    public async Task AuthenticateAsync_WithOathMechanism_PromptsForOtp()
    {
        var mockHttp = new MockHttpMessageHandler();
        mockHttp.Expect(HttpMethod.Post, "/Security/StartAuthentication")
            .Respond(async () => await JsonResponse(StartAuthResponse(new Challenge { Mechanisms = [OathMechanism] })));

        var responses = new Queue<string>([
            AdvAuthResponse(true, summary: "OobPending"),
            AdvAuthResponse(true, summary: "Success", token: "test-jwt-token")
        ]);
        mockHttp.When(HttpMethod.Post, "/Security/AdvanceAuthentication")
            .Respond(async () => await JsonResponse(responses.Dequeue()));

        var console = new MockConsoleUI();
        console.InputQueue.Enqueue("123456");

        var service = CreateService(mockHttp, console);
        var result = await service.AuthenticateAsync("testuser", false, null);

        Assert.Equal("test-jwt-token", result);
    }

    [Fact]
    public async Task AuthenticateAsync_WithDuoMechanism_OpensBrowserAndPolls()
    {
        var mockHttp = new MockHttpMessageHandler();
        mockHttp.Expect(HttpMethod.Post, "/Security/StartAuthentication")
            .Respond(async () => await JsonResponse(StartAuthResponse(new Challenge { Mechanisms = [DuoMechanism] })));

        var responses = new Queue<string>([
            AdvAuthResponse(true, summary: "OobPending"),
            AdvAuthResponse(true, summary: "Success", token: "test-jwt-token")
        ]);
        mockHttp.When(HttpMethod.Post, "/Security/AdvanceAuthentication")
            .Respond(async () => await JsonResponse(responses.Dequeue()));

        var console = new MockConsoleUI();
        console.TimeoutInputQueue.Enqueue(null);
        console.TimeoutInputQueue.Enqueue(null);

        var service = CreateService(mockHttp, console);
        var result = await service.AuthenticateAsync("testuser", false, null);

        Assert.Equal("test-jwt-token", result);
        Assert.Contains("https://duo.example.com/auth", console.OpenedUrls);
    }

    [Fact]
    public async Task AuthenticateAsync_WithStartTextOobMechanism_ShowsPromptAndPolls()
    {
        var mockHttp = new MockHttpMessageHandler();
        mockHttp.Expect(HttpMethod.Post, "/Security/StartAuthentication")
            .Respond(async () => await JsonResponse(StartAuthResponse(new Challenge { Mechanisms = [StartTextOobMechanism] })));

        var responses = new Queue<string>([
            AdvAuthResponse(true, summary: "OobPending"),
            AdvAuthResponse(true, summary: "Success", token: "test-jwt-token")
        ]);
        mockHttp.When(HttpMethod.Post, "/Security/AdvanceAuthentication")
            .Respond(async () => await JsonResponse(responses.Dequeue()));

        var console = new MockConsoleUI();
        console.TimeoutInputQueue.Enqueue(null);

        var service = CreateService(mockHttp, console);
        var result = await service.AuthenticateAsync("testuser", false, null);

        Assert.Equal("test-jwt-token", result);
        Assert.Contains("SMS code sent to your phone", console.Messages);
    }

    [Fact]
    public async Task AuthenticateAsync_MultipleChallenges_ProcessesAll()
    {
        var mockHttp = new MockHttpMessageHandler();
        mockHttp.Expect(HttpMethod.Post, "/Security/StartAuthentication")
            .Respond(async () => await JsonResponse(StartAuthResponse([
                new Challenge { Mechanisms = [TextMechanism] },
                new Challenge { Mechanisms = [OobMechanism] }
            ])));

        var responses = new Queue<string>([
            AdvAuthResponse(true, summary: "Success"),
            AdvAuthResponse(true, summary: "OobPending"),
            AdvAuthResponse(true, summary: "Success", token: "final-token")
        ]);
        mockHttp.When(HttpMethod.Post, "/Security/AdvanceAuthentication")
            .Respond(async () => await JsonResponse(responses.Dequeue()));

        var console = new MockConsoleUI();
        console.PasswordQueue.Enqueue("password123");
        console.TimeoutInputQueue.Enqueue(null);

        var service = CreateService(mockHttp, console);
        var result = await service.AuthenticateAsync("testuser", false, null);

        Assert.Equal("final-token", result);
    }

    [Fact]
    public async Task AuthenticateAsync_MultipleMechanisms_UsesConsoleSelection()
    {
        var mockHttp = new MockHttpMessageHandler();
        mockHttp.Expect(HttpMethod.Post, "/Security/StartAuthentication")
            .Respond(async () => await JsonResponse(StartAuthResponse(new Challenge
            {
                Mechanisms = [OobMechanism, DuoMechanism]
            })));

        var responses = new Queue<string>([
            AdvAuthResponse(true, summary: "OobPending"),
            AdvAuthResponse(true, summary: "Success", token: "selected-token")
        ]);
        mockHttp.When(HttpMethod.Post, "/Security/AdvanceAuthentication")
            .Respond(async () => await JsonResponse(responses.Dequeue()));

        var console = new MockConsoleUI();
        console.MechanismQueue.Enqueue(OobMechanism);
        console.TimeoutInputQueue.Enqueue(null);

        var service = CreateService(mockHttp, console);
        var result = await service.AuthenticateAsync("testuser", false, null);

        Assert.Equal("selected-token", result);
    }

    [Fact]
    public async Task AuthenticateAsync_FailedAuthentication_Throws()
    {
        var mockHttp = new MockHttpMessageHandler();
        mockHttp.Expect(HttpMethod.Post, "/Security/StartAuthentication")
            .Respond(async () => await JsonResponse(StartAuthResponse(new Challenge { Mechanisms = [TextMechanism] })));
        mockHttp.Expect(HttpMethod.Post, "/Security/AdvanceAuthentication")
            .Respond(async () => await JsonResponse(AdvAuthResponse(false, message: "Invalid credentials")));

        var console = new MockConsoleUI();
        console.PasswordQueue.Enqueue("wrongpassword");

        var service = CreateService(mockHttp, console);
        var ex = await Assert.ThrowsAsync<InvalidOperationException>(
            () => service.AuthenticateAsync("testuser", false, null));

        Assert.Contains("Invalid credentials", ex.Message);
        mockHttp.VerifyNoOutstandingExpectation();
    }

    [Fact]
    public async Task AuthenticateAsync_HttpErrorOnStart_Throws()
    {
        var mockHttp = new MockHttpMessageHandler();
        mockHttp.Expect(HttpMethod.Post, "/Security/StartAuthentication")
            .Respond(HttpStatusCode.InternalServerError);

        var console = new MockConsoleUI();
        var service = CreateService(mockHttp, console);

        await Assert.ThrowsAsync<HttpRequestException>(
            () => service.AuthenticateAsync("testuser", false, null));
    }

    [Fact]
    public async Task AuthenticateAsync_NoTokenInResponse_Throws()
    {
        var mockHttp = new MockHttpMessageHandler();
        mockHttp.Expect(HttpMethod.Post, "/Security/StartAuthentication")
            .Respond(async () => await JsonResponse(StartAuthResponse(new Challenge { Mechanisms = [TextMechanism] })));
        mockHttp.Expect(HttpMethod.Post, "/Security/AdvanceAuthentication")
            .Respond(async () => await JsonResponse(AdvAuthResponse(true, summary: "Success", token: null)));

        var console = new MockConsoleUI();
        console.PasswordQueue.Enqueue("password");

        var service = CreateService(mockHttp, console);
        var ex = await Assert.ThrowsAsync<InvalidOperationException>(
            () => service.AuthenticateAsync("testuser", false, null));

        Assert.Contains("No token", ex.Message);
        mockHttp.VerifyNoOutstandingExpectation();
    }

    [Fact]
    public async Task AuthenticateAsync_WithAsPassSession_ReturnsSessionJson()
    {
        var mockHttp = new MockHttpMessageHandler();
        mockHttp.Expect(HttpMethod.Post, "/Security/StartAuthentication")
            .Respond(async () => await JsonResponse(StartAuthResponse(new Challenge { Mechanisms = [TextMechanism] })));
        mockHttp.Expect(HttpMethod.Post, "/Security/AdvanceAuthentication")
            .Respond(async () => await JsonResponse(AdvAuthResponse(true, summary: "Success", token: "jwt-token")));
        mockHttp.Expect(HttpMethod.Get, "/PasswordVault/WebServices/PIMServices.svc/Server")
            .Respond(async () => await JsonResponse("""{"ExternalVersion":"13.2"}"""));

        var console = new MockConsoleUI();
        console.PasswordQueue.Enqueue("password");

        var service = CreateService(mockHttp, console);

        var result = await service.AuthenticateAsync("testuser", true,
            "https://acme.privilegecloud.cyberark.cloud");

        Assert.Contains("testuser", result);
        Assert.Contains("jwt-token", result);
        Assert.Contains("13.2", result);
        mockHttp.VerifyNoOutstandingExpectation();
    }

    [Fact]
    public async Task AuthenticateAsync_SingleMechanism_AutoSelected()
    {
        var mockHttp = new MockHttpMessageHandler();
        mockHttp.Expect(HttpMethod.Post, "/Security/StartAuthentication")
            .Respond(async () => await JsonResponse(StartAuthResponse(new Challenge { Mechanisms = [TextMechanism] })));
        mockHttp.Expect(HttpMethod.Post, "/Security/AdvanceAuthentication")
            .Respond(async () => await JsonResponse(AdvAuthResponse(true, summary: "Success", token: "auto-token")));

        var console = new MockConsoleUI();
        console.PasswordQueue.Enqueue("password");

        var service = CreateService(mockHttp, console);
        var result = await service.AuthenticateAsync("testuser", false, null);

        Assert.Equal("auto-token", result);
        mockHttp.VerifyNoOutstandingExpectation();
    }

    private static IspssAuthService CreateService(MockHttpMessageHandler mockHttp, IConsoleUI console)
    {
        var client = mockHttp.ToHttpClient();
        client.BaseAddress = new Uri("https://tenant.id.cyberark.cloud");
        return new IspssAuthService(client, console);
    }
}
