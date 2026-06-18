using System.Text.Json.Serialization;

namespace IspssToken.Models;

public class StartAuthenticationRequest
{
    [JsonPropertyName("TenantId")]
    public string? TenantId { get; init; }

    [JsonPropertyName("User")]
    public string User { get; init; } = string.Empty;

    [JsonPropertyName("Version")]
    public string Version { get; init; } = "1.0";
}
