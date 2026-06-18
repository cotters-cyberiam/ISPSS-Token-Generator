# ISPSS Token Generator
* ISPSS is the Identity Security Platform for Shared Services, a CyberArk SaaS platform
* ISPSS generates an access token that can be used when making requests - this token is generated upon successful authentication which will use a selection of multi-factor authentication patterns
* The two powersheel files in this repo show exactly how this is done

# Requirements
* New code is required that uses async await patterns to wait for the various MFA challenges to succeed
* This should be a console application with a neat set of prompts and no recurring new lines that is the case with the existing powershell deployment
Do not add any additional functionality unless asked to do so
Do not make anything up and ensure that all code has sufficient tests written - all tests must pass successfully

# Build Workflow
Every time a code change is made, the following MUST be done in order:
1. Run ALL tests: `go test ./...` (Go) or `dotnet test` (C#)
2. If any test fails, fix the code first — never build with failing tests
3. Recompile the binary: `go build -o ispss-token.exe .` (Go) or `dotnet build --configuration Release` (C#)
4. The existing `go/build.ps1` script automatically enforces this order for Go; use it instead of manual steps when possible