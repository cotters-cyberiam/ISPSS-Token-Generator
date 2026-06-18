using System.Text.Json.Serialization;

namespace IspssToken.Models;

public class Challenge
{
    [JsonPropertyName("Mechanisms")]
    public List<Mechanism> Mechanisms { get; init; } = [];
}
