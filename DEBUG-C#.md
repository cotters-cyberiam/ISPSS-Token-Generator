# Debug Log — C# ISPSS Token Generator

## 1. Init-only property mutation (`AdvanceAuthenticationRequest`)

**Issue:** `HandleChallengeAsync` creates a base `AdvanceAuthenticationRequest` with `init` properties, then tries to mutate `Action` and `Answer` after construction.

**Fix:** Changed all properties in `AdvanceAuthenticationRequest` from `init` to `set`.

**File:** `Models/AdvanceAuthenticationRequest.cs`

---

## 2. MockHttp single-use expectations (tests)

**Issue:** Tests used `mockHttp.Expect(...)` for the `/Security/AdvanceAuthentication` endpoint. `Expect` creates a single-use expectation — once consumed, subsequent calls to the same endpoint fail with `MockHttpMatchException`. The polling flow makes multiple POSTs to this endpoint.

**Fix:** Changed `/Security/AdvanceAuthentication` to `mockHttp.When(...)` in tests that make multiple calls (OOB polling, OATH, DUO, etc.). `When` creates a persistent handler that matches any number of requests. Used `Queue<string>` of pre-built responses to control the sequence of replies.

**File:** `Tests/Auth/IspssAuthServiceTests.cs`

---

## 3. MockHttp `Respond` lambda return type (tests)

**Issue:** MockHttp's `Respond(Func<Task<HttpResponseMessage>>)` overload was being selected over `Respond(Func<HttpResponseMessage>)`. The `JsonResponse` helper returned `HttpResponseMessage` synchronously, but the compiler resolved the lambda to the `Task`-based overload, causing a type mismatch.

**Fix:** Changed `JsonResponse` to return `Task<HttpResponseMessage>` and made all lambdas `async`.

**File:** `Tests/Auth/IspssAuthServiceTests.cs`

---

## 4. Missing newline after Enter in `ReadInputSilent`

**Issue:** When the user pressed Enter in `ReadInputSilent`, the method returned `input.ToString()` without writing a newline. This caused the next console output to appear on the same line as the entered text (e.g., `38453646Unhandled exception`).

**Fix:** Added `System.Console.WriteLine()` before returning in the Enter key branch.

**File:** `Console/ConsoleUI.cs`

---

## 5. Unhandled exception on authentication failure

**Issue:** `AdvanceAuthenticationAsync` threw `InvalidOperationException` when the API returned `"success": false`. This bypassed the natural error flow in `AuthenticateAsync` (which checks `lastResponse.Success` at the end) and caused an unhandled crash dump instead of a clean error message.

**Fix:** Removed the `if (!result.Success) throw` block from `AdvanceAuthenticationAsync`. The failed response now propagates naturally: `PollForCompletionAsync` exits the loop (since `Summary != "OobPending"`), `AuthenticateAsync` sees `!lastResponse.Success` and throws a clean `InvalidOperationException` with the server's error message.

**File:** `Services/IspssAuthService.cs` — `AdvanceAuthenticationAsync` method

---

## 6. Missing top-level exception handler

**Issue:** All exceptions from the auth flow were unhandled at the Program level, producing a raw stack trace dump.

**Fix:** Wrapped the entire `Main` logic in `try/catch`, printing `Error: {message}` in red and setting `Environment.ExitCode = 1`.

**File:** `Program.cs`

---

## 7. `GetPCloudExternalVersionAsync` creates its own HttpClient

**Issue:** When `asPassSession` is true, the service creates a new `HttpClient` internally to fetch the PCloud version. This bypasses the injected/mocked `HttpClient`, making the AsPASSession test impossible to mock and causing real network calls during testing.

**Fix:** Changed `GetPCloudExternalVersionAsync` to use the existing `_http` instance via `HttpRequestMessage` with an absolute URL and an `Authorization` header.

**File:** `Services/IspssAuthService.cs` — `GetPCloudExternalVersionAsync` method

---

## 8. Recurring "Code:" prompt during OOB polling

**Issue:** Each poll iteration called `ReadInputWithTimeout("Code", 10)`, which reprinted `Code: ` each time. This produced repeated lines like:
```
Code:
Code:
Code: 123456
```

**Fix:** 
- Added `ReadInputSilent(int timeoutSeconds)` to `IConsoleUI` and `ConsoleUI` — reads input without printing any prompt.
- Moved the prompt write out of the loop. The service now prints `"Code: (or press Enter to poll)"` once before the loop, then calls `ReadInputSilent` on each iteration.

**Files:** `Services/IConsoleUI.cs`, `Console/ConsoleUI.cs`, `Services/IspssAuthService.cs`

---

## 9. Long poll delay after MFA acceptance

**Issue:** `ReadInputSilent` had a 10-second timeout. After the user accepted an MFA challenge on their device (e.g., email link, push notification), the app could wait up to 10 seconds before sending the next `Poll` request and receiving the success response.

**Fix:** Reduced the silent read timeout from 10 seconds to 2 seconds.

**File:** `Services/IspssAuthService.cs` — `PollForCompletionAsync` method

---

## 10. Fixed total timeout too short for code entry (runtime — user reported)

**Issue:** `ReadInputSilent` used a fixed total time budget (`endTime = DateTime.UtcNow.AddSeconds(timeoutSeconds)`). With `timeoutSeconds = 2`, the user had only 2 seconds to type an 8-digit MFA code. The timeout would fire before the user finished typing, returning `null` and triggering a Poll request instead of sending the code as an Answer.

**Fix:** Changed `ReadInputSilent` from a fixed total time budget to a per-character idle timeout. Tracks `lastKeyPress` — if `timeoutSeconds` have elapsed since the last key press and no input has been typed, returns `null` (auto-poll). If the user has partially typed a code and pauses, the idle timeout extends to 60 seconds, preserving the partial input.

**File:** `Console/ConsoleUI.cs` — `ReadInputSilent` method

---

## 11. `ReadInputWithTimeout` fixed total timeout (dead code, fixed for consistency)

**Issue:** `ReadInputWithTimeout` used a fixed total time budget (`endTime`) — the same bug as `ReadInputSilent` originally had. It is not called anywhere in the service (dead code), but was fixed for consistency.

**Fix:** Changed to per-character idle timeout matching `ReadInputSilent`.

**File:** `Console/ConsoleUI.cs` — `ReadInputWithTimeout` method

---

## 12. Empty string Answer sent on Enter-without-code in polling loop

**Issue:** `PollForCompletionAsync` checked `if (code != null)`. When the user pressed Enter without typing a code, `ReadInputSilent` returned `""` (not null), which passed the check and sent an `Answer` action with an empty code to the server instead of a `Poll` action.

**Fix:** Changed the check to `!string.IsNullOrEmpty(code)`, matching the Go version's `if code != nil && *code != ""`.

**File:** `Services/IspssAuthService.cs` — `PollForCompletionAsync` method
