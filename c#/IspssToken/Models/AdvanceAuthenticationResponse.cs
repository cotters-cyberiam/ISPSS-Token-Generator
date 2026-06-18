using System.Text.Json.Serialization;

namespace IspssToken.Models;

public class AdvanceAuthenticationResult
{
    [JsonPropertyName("Summary")]
    public string? Summary { get; init; }

    [JsonPropertyName("Token")]
    public string? Token { get; init; }
}

public class AdvanceAuthenticationResponse
{
    [JsonPropertyName("success")]
    public bool Success { get; init; }

    [JsonPropertyName("Result")]
    public AdvanceAuthenticationResult Result { get; init; } = new();

    [JsonPropertyName("Message")]
    public string? Message { get; init; }
}
