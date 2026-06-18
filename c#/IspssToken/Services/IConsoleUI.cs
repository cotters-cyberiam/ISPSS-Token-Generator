using IspssToken.Models;

namespace IspssToken.Services;

public interface IConsoleUI
{
    Mechanism SelectMechanism(List<Mechanism> mechanisms);
    string ReadPassword(string prompt);
    string ReadInput(string prompt);
    string? ReadInputWithTimeout(string prompt, int timeoutSeconds);
    string? ReadInputSilent(int timeoutSeconds);
    void WriteMessage(string message);
    void WriteWarning(string message);
    void WriteSuccess(string message);
    void OpenBrowser(string url);
}
