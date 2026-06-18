using IspssToken.Models;
using IspssToken.Services;

namespace IspssToken.Tests.Auth;

public class MockConsoleUI : IConsoleUI
{
    public Queue<Mechanism> MechanismQueue { get; } = new();
    public Queue<string> PasswordQueue { get; } = new();
    public Queue<string> InputQueue { get; } = new();
    public Queue<string?> TimeoutInputQueue { get; } = new();
    public List<string> Messages { get; } = [];
    public List<string> Warnings { get; } = [];
    public List<string> Successes { get; } = [];
    public List<string> OpenedUrls { get; } = [];

    public Mechanism SelectMechanism(List<Mechanism> mechanisms)
    {
        if (MechanismQueue.Count > 0)
            return MechanismQueue.Dequeue();
        return mechanisms[0];
    }

    public string ReadPassword(string prompt)
    {
        return PasswordQueue.Dequeue();
    }

    public string ReadInput(string prompt)
    {
        return InputQueue.Dequeue();
    }

    public string? ReadInputWithTimeout(string prompt, int timeoutSeconds)
    {
        if (TimeoutInputQueue.Count > 0)
            return TimeoutInputQueue.Dequeue();
        return null;
    }

    public string? ReadInputSilent(int timeoutSeconds)
    {
        if (TimeoutInputQueue.Count > 0)
            return TimeoutInputQueue.Dequeue();
        return null;
    }

    public void WriteMessage(string message) => Messages.Add(message);
    public void WriteWarning(string message) => Warnings.Add(message);
    public void WriteSuccess(string message) => Successes.Add(message);

    public void OpenBrowser(string url) => OpenedUrls.Add(url);
}
