using IspssToken.ConsoleIO;
using IspssToken.Services;

var tenantUrl = GetArg("--tenant-url") ?? Prompt("Tenant URL");
var username = GetArg("--username") ?? Prompt("Username");
var asPassSession = ArgsContains("--as-passession");
var pcloudBaseUrl = GetArg("--pcloud-base-url");

try
{
    var httpClient = new HttpClient
    {
        BaseAddress = new Uri(tenantUrl.TrimEnd('/'))
    };

    var console = new ConsoleUI();
    var authService = new IspssAuthService(httpClient, console);

    console.WriteMessage("Authenticating...");
    var result = await authService.AuthenticateAsync(username, asPassSession, pcloudBaseUrl);
    console.WriteSuccess(result);
}
catch (Exception ex)
{
    System.Console.ForegroundColor = ConsoleColor.Red;
    System.Console.Error.WriteLine($"Error: {ex.Message}");
    System.Console.ResetColor();
    Environment.ExitCode = 1;
}

static string? GetArg(string name)
{
    var args = Environment.GetCommandLineArgs();
    for (var i = 1; i < args.Length; i++)
    {
        if (!args[i].StartsWith(name)) continue;
        var parts = args[i].Split('=', 2);
        return parts.Length == 2 ? parts[1] : (i + 1 < args.Length ? args[++i] : null);
    }
    return null;
}

static bool ArgsContains(string name)
{
    return Environment.GetCommandLineArgs().Any(a => a == name);
}

static string Prompt(string label)
{
    System.Console.Write($"{label}: ");
    return System.Console.ReadLine() ?? string.Empty;
}
