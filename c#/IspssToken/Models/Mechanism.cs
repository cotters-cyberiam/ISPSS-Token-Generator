using System.Text.Json.Serialization;

namespace IspssToken.Models;

public class Mechanism
{
    [JsonPropertyName("MechanismId")]
    public string MechanismId { get; init; } = string.Empty;

    [JsonPropertyName("Name")]
    public string Name { get; init; } = string.Empty;

    [JsonPropertyName("AnswerType")]
    public string AnswerType { get; init; } = string.Empty;

    [JsonPropertyName("PromptMechChosen")]
    public string PromptMechChosen { get; init; } = string.Empty;

    [JsonPropertyName("PromptSelectMech")]
    public string PromptSelectMech { get; init; } = string.Empty;

    [JsonPropertyName("ThirdPartyMfaRequest")]
    public string? ThirdPartyMfaRequest { get; init; }
}
