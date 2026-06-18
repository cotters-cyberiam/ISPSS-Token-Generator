using System.Text.Json.Serialization;

namespace IspssToken.Models;

public class StartAuthenticationResult
{
    [JsonPropertyName("SessionId")]
    public string SessionId { get; init; } = string.Empty;

    [JsonPropertyName("TenantId")]
    public string TenantId { get; init; } = string.Empty;

    [JsonPropertyName("Challenges")]
    public List<Challenge> Challenges { get; init; } = [];
}

public class StartAuthenticationResponse
{
    [JsonPropertyName("Result")]
    public StartAuthenticationResult Result { get; init; } = new();
}
