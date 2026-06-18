using System.Text.Json.Serialization;

namespace IspssToken.Models;

public class AdvanceAuthenticationRequest
{
    [JsonPropertyName("SessionId")]
    public string SessionId { get; set; } = string.Empty;

    [JsonPropertyName("Tenant")]
    public string Tenant { get; set; } = string.Empty;

    [JsonPropertyName("MechanismId")]
    public string MechanismId { get; set; } = string.Empty;

    [JsonPropertyName("Action")]
    public string Action { get; set; } = string.Empty;

    [JsonPropertyName("Answer")]
    public string? Answer { get; set; }
}
