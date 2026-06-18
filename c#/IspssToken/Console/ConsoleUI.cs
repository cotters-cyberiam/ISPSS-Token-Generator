using System.Diagnostics;
using IspssToken.Models;
using IspssToken.Services;

namespace IspssToken.ConsoleIO;

public class ConsoleUI : IConsoleUI
{
    public Mechanism SelectMechanism(List<Mechanism> mechanisms)
    {
        var index = 0;

        while (true)
        {
            System.Console.Clear();
            System.Console.WriteLine("Select a mechanism to authenticate with:\n");

            for (var i = 0; i < mechanisms.Count; i++)
            {
                if (i == index)
                {
                    System.Console.ForegroundColor = ConsoleColor.Cyan;
                    System.Console.WriteLine($"> {mechanisms[i].Name} - {mechanisms[i].PromptSelectMech}");
                    System.Console.ResetColor();
                }
                else
                {
                    System.Console.WriteLine($"  {mechanisms[i].Name} - {mechanisms[i].PromptSelectMech}");
                }
            }

            System.Console.WriteLine("\n(Use Up/Down arrow keys, Enter to select)");

            var key = System.Console.ReadKey(true);
            switch (key.Key)
            {
                case ConsoleKey.UpArrow:
                    if (index > 0) index--;
                    break;
                case ConsoleKey.DownArrow:
                    if (index < mechanisms.Count - 1) index++;
                    break;
                case ConsoleKey.Enter:
                    return mechanisms[index];
            }
        }
    }

    public string ReadPassword(string prompt)
    {
        System.Console.Write($"{prompt}: ");
        var password = new System.Text.StringBuilder();

        while (true)
        {
            var key = System.Console.ReadKey(true);

            if (key.Key == ConsoleKey.Enter)
            {
                System.Console.WriteLine();
                return password.ToString();
            }

            if (key.Key == ConsoleKey.Backspace && password.Length > 0)
            {
                password.Length--;
                System.Console.Write("\b \b");
            }
            else if (!char.IsControl(key.KeyChar))
            {
                password.Append(key.KeyChar);
                System.Console.Write('*');
            }
        }
    }

    public string ReadInput(string prompt)
    {
        System.Console.Write($"{prompt}: ");
        return System.Console.ReadLine() ?? string.Empty;
    }

    public string? ReadInputWithTimeout(string prompt, int timeoutSeconds)
    {
        System.Console.Write($"{prompt}: ");

        var input = new System.Text.StringBuilder();
        var idleTimeout = TimeSpan.FromSeconds(timeoutSeconds);
        var lastKeyPress = DateTime.UtcNow;

        while (true)
        {
            if (System.Console.KeyAvailable)
            {
                var key = System.Console.ReadKey(true);
                lastKeyPress = DateTime.UtcNow;

                if (key.Key == ConsoleKey.Enter)
                {
                    System.Console.WriteLine();
                    return input.ToString();
                }

                if (key.Key == ConsoleKey.Backspace && input.Length > 0)
                {
                    input.Length--;
                    System.Console.Write("\b \b");
                    continue;
                }

                if (!char.IsControl(key.KeyChar))
                {
                    input.Append(key.KeyChar);
                    System.Console.Write(key.KeyChar);
                }
            }

            if (DateTime.UtcNow - lastKeyPress >= idleTimeout)
            {
                if (input.Length == 0)
                {
                    System.Console.WriteLine();
                    return null;
                }
                idleTimeout = TimeSpan.FromSeconds(60);
                lastKeyPress = DateTime.UtcNow;
            }

            Thread.Sleep(100);
        }
    }

    public string? ReadInputSilent(int timeoutSeconds)
    {
        var input = new System.Text.StringBuilder();
        var idleTimeout = TimeSpan.FromSeconds(timeoutSeconds);
        var lastKeyPress = DateTime.UtcNow;

        while (true)
        {
            if (System.Console.KeyAvailable)
            {
                var key = System.Console.ReadKey(true);
                lastKeyPress = DateTime.UtcNow;

                if (key.Key == ConsoleKey.Enter)
                {
                    System.Console.WriteLine();
                    return input.ToString();
                }

                if (key.Key == ConsoleKey.Backspace && input.Length > 0)
                {
                    input.Length--;
                    System.Console.Write("\b \b");
                    continue;
                }

                if (!char.IsControl(key.KeyChar))
                {
                    input.Append(key.KeyChar);
                    System.Console.Write(key.KeyChar);
                }
            }

            if (DateTime.UtcNow - lastKeyPress >= idleTimeout)
            {
                if (input.Length == 0)
                    return null;
                idleTimeout = TimeSpan.FromSeconds(60);
                lastKeyPress = DateTime.UtcNow;
            }

            Thread.Sleep(100);
        }
    }

    public void WriteMessage(string message)
    {
        System.Console.WriteLine(message);
    }

    public void WriteWarning(string message)
    {
        System.Console.ForegroundColor = ConsoleColor.Yellow;
        System.Console.WriteLine(message);
        System.Console.ResetColor();
    }

    public void WriteSuccess(string message)
    {
        System.Console.ForegroundColor = ConsoleColor.Green;
        System.Console.WriteLine(message);
        System.Console.ResetColor();
    }

    public void OpenBrowser(string url)
    {
        Process.Start(new ProcessStartInfo
        {
            FileName = url,
            UseShellExecute = true
        });
    }
}
