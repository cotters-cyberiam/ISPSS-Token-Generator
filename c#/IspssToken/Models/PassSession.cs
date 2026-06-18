namespace IspssToken.Models;

public class PassSession
{
    public string User { get; init; } = string.Empty;
    public string BaseUri { get; init; } = string.Empty;
    public string ExternalVersion { get; init; } = string.Empty;
    public string Token { get; init; } = string.Empty;
}
