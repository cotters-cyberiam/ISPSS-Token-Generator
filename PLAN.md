# ISPSS Token Generator — C# Console Application Plan

## 1. Project Setup
- [ ] Create a .NET 9 console application project under `c#/`
- [ ] Add `Microsoft.Extensions.Http` NuGet package for typed `HttpClient`
- [ ] Add test project using xUnit + `Microsoft.NET.Test.Sdk` under `c#/tests/`
- [ ] Add `RichardSzalay.MockHttp` (or equivalent) for mocking HTTP in tests
- [ ] Configure solution file for main project + test project

## 2. Domain Model / DTOs
- [ ] Map `StartAuthentication` request/response
  - `StartAuthenticationRequest` (TenantId, User, Version)
  - `StartAuthenticationResponse` (SessionId, TenantId, Challenges[])
- [ ] Map `AdvanceAuthentication` request/response
  - `AdvanceAuthenticationRequest` (SessionId, Tenant, MechanismId, Action, Answer)
  - `AdvanceAuthenticationResponse` (Success, Result.Summary, Result.Token, etc.)
- [ ] Map Mechanism model (MechanismId, Name, AnswerType, PromptMechChosen, PromptSelectMech, ThirdPartyMfaRequest)
- [ ] Map Challenge model (Mechanisms[])

## 3. Core Service — `IspssAuthService`
- [ ] Method `StartAuthenticationAsync(tenantUrl, username)` → session + challenges
- [ ] Method `AdvanceAuthenticationAsync(...)` → response
- [ ] Method `PollForOobAsync(...)` — polls `AdvanceAuthentication` with `Action = 'Poll'` until summary != `OobPending`
- [ ] Method `HandleChallengeAsync(...)` — dispatches based on mechanism type:
  - `Text` → prompt for password, send `Answer`
  - `StartTextOob` / `StartOob` → send `StartOOB`, then poll
  - `OATH` → send `StartOOB`, prompt for OTP, send `Answer`
  - `DUO` → open browser with `ThirdPartyMfaRequest`, then poll
- [ ] Method `AuthenticateAsync(tenantUrl, username)` → orchestrates the full flow:
  - Start auth → for each challenge → handle mechanism → return final token

## 4. Console UI
- [ ] Clean prompts (no recurring newlines, inline updates)
- [ ] Mechanism selection with arrow-key navigation (reuse existing pattern from PowerShell)
- [ ] Password input with secure masking
- [ ] OTP code input with optional timeout/polling fallback
- [ ] Spinner or status indicator for OOB polling
- [ ] Final output: JWT token or PASSession object

## 5. Program Entry Point
- [ ] Parse CLI args: `--tenant-url`, `--username`, `--as-passession`, `--pcloud-base-url`
- [ ] Inject `HttpClient` via `IHttpClientFactory`
- [ ] Instantiate `IspssAuthService`, call `AuthenticateAsync`
- [ ] Handle output (token string or serialized PASSession)

## 6. Tests
- [ ] Test `StartAuthenticationAsync` — mock valid + invalid responses
- [ ] Test `AdvanceAuthenticationAsync` — mock answer + poll responses
- [ ] Test `HandleChallengeAsync` — each mechanism type (Text, OOB, OATH, DUO)
- [ ] Test polling loop — succeeds, times out, errors
- [ ] Test `AuthenticateAsync` — full happy path with multiple challenges
- [ ] Test `AuthenticateAsync` — failed challenge, error propagation
- [ ] Test `Select-Mechanism` equivalent (input parsing)
- [ ] All tests use mocked HTTP to avoid network calls

## 7. Verification
- [ ] Build solution with no warnings/errors
- [ ] Run all tests — all pass
- [ ] Run E2E with real tenant credentials (manual)

---

## 8. Retrospective Lessons Learned (C# + Go conversions)

These pitfalls were encountered during the C# and Go conversions of the PowerShell original. Any future work (new language, refactors) should proactively guard against them.

### 8.1 Mutable vs immutable DTOs
**Traps:** Using `init`-only properties on DTOs that need post-construction mutation (C# `init` keyword).  
**Rule:** If a DTO is built incrementally (e.g., set required fields first, then Action/Answer later), all properties must be mutable (`set` in C#, plain fields in Go/others).

### 8.2 HTTP mock scope for polling endpoints
**Traps:** Using single-use expectations (C# `Expect`) for endpoints called multiple times in a loop. The polling flow (`/Security/AdvanceAuthentication`) is called repeatedly — single-use matchers fail after the first call.  
**Rule:** For any endpoint invoked more than once in a test, use a persistent handler (`When`/`Any` in C#, response-queue handler in Go) and control the reply sequence with a queue.

### 8.3 No newline after console input in raw mode
**Traps:** When reading input character-by-character in raw mode, pressing Enter returns the collected string but the cursor stays on the same line. Subsequent output appears concatenated.  
**Rule:** Always write `\r\n` (or equivalent terminator) immediately after consuming an Enter keypress in raw-mode input functions.

### 8.4 Exception/error propagation — don't throw early
**Traps:** Throwing an exception from a helper method (`AdvanceAuthenticationAsync`) on `success=false` bypasses the caller's natural error handling and produces a raw crash dump instead of a clean error message.  
**Rule:** Let the top-level orchestrator (`AuthenticateAsync`) own error handling. Lower-level methods should return failure in the response object, not throw.

### 8.5 Top-level error handler required
**Traps:** No `try/catch` or `recover` at the entry point. Any unhandled exception produces a raw stack trace.  
**Rule:** Always wrap the entry-point logic in a try/catch (or `defer/recover` in Go, or `try`/`catch` in C#) that prints `Error: {message}` in red and sets a non-zero exit code.

### 8.6 All HTTP must go through the injected client
**Traps:** Creating a separate `HttpClient` (or doing a raw network call) inside a method that is part of a service with an injected client. This bypasses mocking and causes real network calls during tests.  
**Rule:** Every HTTP request — including cross-tenant calls like PCloud version lookup — must use the same injected `HttpClient`/`http.Client` instance.

### 8.7 Prompt placement in polling loops
**Traps:** Re-printing a prompt ("Code:") on every loop iteration, or printing newlines on timeout. This clutters the terminal with repeated prompts or blank lines.  
**Rule:** Print the prompt exactly **once** before the loop starts. Inside the loop, use a silent reader (no prompt output, no trailing newline on timeout). Only write a newline when the user actually presses Enter.

### 8.8 Empty input vs timeout semantics
**Traps:** Treating `null`/`nil` as the only "no input" signal. Pressing Enter without typing returns a non-null empty string, which then gets submitted as a valid answer.  
**Rule:** A silent reader should return `nil`/`null` for *both* timeout and empty-Enter. Alternatively, the calling code must explicitly check both `nil` and empty string before treating the input as a real answer.

### 8.9 Mock HTTP for multi-host scenarios
**Traps:** In tests, using a single test server but having the code under test make requests to a different host (e.g., PCloud base URL). The injected client's transport only covers the test server's host.  
**Rule:** Use a single test server that registers routes for every endpoint the code might hit, and make all test URLs point to that server. Avoid hardcoding external hostnames in test data.

### 8.10 Test-before-build workflow
**Traps:** Making code changes and forgetting to run tests before building/running the executable.  
**Rule:** Always run `go test ./...` (or equivalent) before `go build`. A CI script or `build.ps1` should enforce this ordering — build must fail if any test fails.
