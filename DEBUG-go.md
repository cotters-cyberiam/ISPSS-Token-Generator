# Debug Log — Go ISPSS Token Generator

## 1. `os.StartProcess` return value mismatch (build error)

**Issue:** `OpenBrowser` used `os.StartProcess` which returns `(*os.Process, error)` — two values. The assignment was treated as a single-value expression.

**Fix:** Replaced with `os/exec` package: `exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()`

**File:** `console/console.go` — `OpenBrowser` method

---

## 2. Unused `response` variable (build error)

**Issue:** In `handleChallenge`, the `StartOOB` branch assigned the result of `advanceAuthentication(body)` to `response` but never used it — the function immediately calls `pollForCompletion` which returns the final response.

**Fix:** Changed `response, err :=` to `_, err :=` to discard the intermediate response.

**File:** `ispss/auth.go` — `handleChallenge` method (StartOOB branch)

---

## 3. `fmt.Println` redundant newline (vet warning)

**Issue:** `fmt.Println("Select a mechanism to authenticate with:\n")` — `Println` appends its own newline, so the trailing `\n` in the string created a double-newline and caused a vet warning about a redundant newline.

**Fix:** Removed the `\n` from the string literal.

**File:** `console/console.go` — `SelectMechanism` method

---

## 4. Non-constant format string in `fmt.Errorf` (vet error)

**Issue:** Go 1.26 vet requires `fmt.Errorf` format strings to be compile-time constants if they contain no `%` verbs. Two call sites used `fmt.Errorf(msg)` where `msg` was a variable, and `fmt.Errorf("No token in response.")` with a literal string but no format verbs.

**Fix:** Replaced both with `errors.New(...)`.

**File:** `ispss/auth.go` — `Authenticate` method (lines 60 and 65)

---

## 5. `AsPASSession` test made real network call (test failure)

**Issue:** The `TestAuthenticateWithAsPassSessionReturnsSessionJson` test passed `"https://acme.privilegecloud.cyberark.cloud"` as the `pcloudBaseURL`. The `getPCloudExternalVersion` method sends a GET to this URL, which is a different host than the test server, causing a real DNS lookup and connection failure.

**Fix:** Changed the test to use `server.URL` as the `pcloudBaseURL`, so all HTTP traffic flows through the local test server where the `/PasswordVault/WebServices/PIMServices.svc/Server` route is registered.

**File:** `ispss/auth_test.go` — `TestAuthenticateWithAsPassSessionReturnsSessionJson`

---

## 6. Excessive blank lines during polling loop (runtime — user reported)

**Issue:** Each iteration of the poll loop called `ReadInputSilent(2)`. On timeout (no keypress), `readCharsWithTimeout` printed `\r\n` before returning `nil`. This produced one blank line per poll cycle — visible as a stack of empty lines between the "Code:" prompt and the final token output.

**Fix:** Removed `fmt.Print("\r\n")` from the timeout branch in `readCharsWithTimeout`. The `defer term.Restore(...)` already restores the terminal to cooked mode cleanly.

**File:** `console/console.go` — `readCharsWithTimeout` function

---

## 7. Empty Enter treated as Answer instead of Poll (runtime — user reported)

**Issue:** When the user pressed Enter without typing anything, `readCharsWithTimeout` returned `&""` (pointer to empty string). The service's poll loop checked `if code != nil`, which was true for `&""`, so it submitted an "Answer" action with an empty code instead of a "Poll" action.

**Fix:** Changed the condition from `if code != nil` to `if code != nil && *code != ""`. Empty Enter now correctly triggers a Poll request.

**File:** `ispss/auth.go` — `pollForCompletion` method

---

## 8. Build script created

**Issue:** No automated workflow to run tests before compilation.

**Fix:** Created `build.ps1` — runs `go test ./...` and only proceeds to `go build` if all tests pass. Added to `go/` directory.

**File:** `go/build.ps1`

---

## 9. ANSI escape codes printed literally on non-ANSI terminals (runtime — user reported)

**Issue:** On terminals that don't support ANSI escape sequences (e.g., Windows Server console without virtual terminal processing enabled), codes like `\033[H\033[2J` (clear screen) and `\033[36m` (color) were printed as literal text, garbling the display.

**Fix:** Added an `ansiSupported()` function that:
- Checks if stdout is a terminal (`term.IsTerminal`)
- On Windows, checks for `ENABLE_VIRTUAL_TERMINAL_PROCESSING` in the console mode, and attempts to enable it via `SetConsoleMode`
- If ANSI is not supported, all color codes and screen-clearing sequences are skipped

**Files:**
- `console/console.go` — new `ansiSupported()` function; `SelectMechanism`, `WriteWarning`, `WriteSuccess` now conditionally use ANSI codes
- `main.go` — error output uses `con.Red()`/`con.Reset()` instead of hardcoded ANSI codes

---

## 10. Tight polling loop when raw mode unavailable (runtime — user reported)

**Issue:** When `term.MakeRaw` fails (non-interactive terminal, redirected stdin), `readCharsWithTimeout` returned `nil` immediately. The poll loop then sent Poll requests in a tight loop with no delay, potentially causing server-side rejections.

**Fix:** Added `time.Sleep(time.Duration(timeoutSeconds) * time.Second)` before returning `nil` when `MakeRaw` fails, preserving the intended polling interval even without raw terminal access.

**File:** `console/console.go` — `readCharsWithTimeout` function

---

## 11. Mechanism selection fallback without raw terminal (runtime)

**Issue:** When `SelectMechanism` cannot enter raw mode (non-interactive stdin), arrow-key detection is impossible. The original code just returned `mechanisms[0]`, bypassing user choice.

**Fix:** Added a `selectMechanismFallback` method that prints a numbered list and reads a numeric choice from stdin. Active when `MakeRaw` fails or stdin is not a terminal.

**File:** `console/console.go` — `selectMechanismFallback` method

---

## 12. Total timeout too short + goroutine leaks on code entry (runtime — user reported)

**Issue:** `readCharsWithTimeout` used a goroutine + `time.After` for a fixed total timeout. With 2 seconds, the user couldn't type an 8-digit code before timeout. Worse, the goroutine leaked on timeout and remained blocked on `os.Stdin.Read`. On the next poll iteration, the stale goroutine could consume the user's Enter keypress, causing the program to hang indefinitely.

**Fix:** Eliminated the goroutine entirely. Now uses `windows.WaitForSingleObject(stdinHandle, timeoutMs)` to synchronously wait for input availability. When a key is pressed, `WaitForSingleObject` returns and the byte is read directly. When idle timeout expires, returns `nil` for auto-poll. This is a true per-character idle timeout with no goroutines, no leaks, and no race conditions — identical in behavior to the C# version's synchronous `Console.KeyAvailable` loop.

**File:** `console/console.go` — `readCharsWithTimeout` function
