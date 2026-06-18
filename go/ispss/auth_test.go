package ispss

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"ispss-token/console"
	"ispss-token/models"
)

type mockConsole struct {
	mechanismQueue   []models.Mechanism
	passwordQueue    []string
	inputQueue       []string
	timeoutInputQueue []*string
	messages         []string
	warnings         []string
	successes        []string
	openedURLs       []string
	mu               sync.Mutex
}

func (m *mockConsole) SelectMechanism(mechanisms []models.Mechanism) models.Mechanism {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.mechanismQueue) > 0 {
		mech := m.mechanismQueue[0]
		m.mechanismQueue = m.mechanismQueue[1:]
		return mech
	}
	return mechanisms[0]
}

func (m *mockConsole) ReadPassword(prompt string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.passwordQueue) > 0 {
		pwd := m.passwordQueue[0]
		m.passwordQueue = m.passwordQueue[1:]
		return pwd
	}
	return ""
}

func (m *mockConsole) ReadInput(prompt string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.inputQueue) > 0 {
		inp := m.inputQueue[0]
		m.inputQueue = m.inputQueue[1:]
		return inp
	}
	return ""
}

func (m *mockConsole) ReadInputWithTimeout(prompt string, timeoutSeconds int) *string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.timeoutInputQueue) > 0 {
		val := m.timeoutInputQueue[0]
		m.timeoutInputQueue = m.timeoutInputQueue[1:]
		return val
	}
	return nil
}

func (m *mockConsole) ReadInputSilent(timeoutSeconds int) *string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.timeoutInputQueue) > 0 {
		val := m.timeoutInputQueue[0]
		m.timeoutInputQueue = m.timeoutInputQueue[1:]
		return val
	}
	return nil
}

func (m *mockConsole) WriteMessage(message string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = append(m.messages, message)
}

func (m *mockConsole) WriteWarning(message string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.warnings = append(m.warnings, message)
}

func (m *mockConsole) WriteSuccess(message string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.successes = append(m.successes, message)
}

func (m *mockConsole) OpenBrowser(url string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.openedURLs = append(m.openedURLs, url)
}

type routeHandler struct {
	mu        sync.Mutex
	responses map[string][]string
}

func (h *routeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()

	path := r.URL.Path
	resps, ok := h.responses[path]
	if !ok || len(resps) == 0 {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	resp := resps[0]
	h.responses[path] = resps[1:]

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(resp))
}

var (
	sessionID = "test-session-id"
	tenantID  = "test-tenant-id"

	textMechanism = models.Mechanism{
		MechanismId:      "text-mech-id",
		Name:             "Password",
		AnswerType:       "Text",
		PromptMechChosen: "Enter your password",
		PromptSelectMech: "Password authentication",
	}

	oobMechanism = models.Mechanism{
		MechanismId:      "oob-mech-id",
		Name:             "Email",
		AnswerType:       "StartOob",
		PromptMechChosen: "Check your email for the code",
		PromptSelectMech: "Email OTP",
	}

	oathMechanism = models.Mechanism{
		MechanismId:      "oath-mech-id",
		Name:             "OATH",
		AnswerType:       "StartTextOob",
		PromptMechChosen: "Enter OATH code",
		PromptSelectMech: "OATH OTP",
	}

	duoMechanism = models.Mechanism{
		MechanismId:       "duo-mech-id",
		Name:              "DUO",
		AnswerType:        "StartOob",
		PromptMechChosen:  "Approve Duo request",
		PromptSelectMech:  "Duo Push",
		ThirdPartyMfaRequest: strPtr("https://duo.example.com/auth"),
	}

	stOobMechanism = models.Mechanism{
		MechanismId:      "st-oob-mech-id",
		Name:             "SMS",
		AnswerType:       "StartTextOob",
		PromptMechChosen: "SMS code sent to your phone",
		PromptSelectMech: "SMS OTP",
	}
)

func strPtr(s string) *string { return &s }

func startAuthResponse(challenges []models.Challenge) string {
	resp := models.StartAuthenticationResponse{
		Result: models.StartAuthenticationResult{
			SessionId:  sessionID,
			TenantId:   tenantID,
			Challenges: challenges,
		},
	}
	data, _ := json.Marshal(resp)
	return string(data)
}

func advAuthResponse(success bool, summary, token, message string) string {
	resp := models.AdvanceAuthenticationResponse{
		Success: success,
		Result: models.AdvanceAuthenticationResult{
			Summary: summary,
			Token:   token,
		},
		Message: message,
	}
	data, _ := json.Marshal(resp)
	return string(data)
}

func TestAuthenticateWithTextMechanismReturnsToken(t *testing.T) {
	handler := &routeHandler{
		responses: map[string][]string{
			"/Security/StartAuthentication": {
				startAuthResponse([]models.Challenge{{Mechanisms: []models.Mechanism{textMechanism}}}),
			},
			"/Security/AdvanceAuthentication": {
				advAuthResponse(true, "Success", "test-jwt-token", ""),
			},
		},
	}
	server := httptest.NewServer(handler)
	defer server.Close()

	con := &mockConsole{
		passwordQueue: []string{"mypassword"},
	}

	service := NewAuthService(server.Client(), con, server.URL)
	result, err := service.Authenticate("testuser", false, "")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "test-jwt-token" {
		t.Fatalf("expected test-jwt-token, got %s", result)
	}
}

func TestAuthenticateWithOobMechanismPollsUntilSuccess(t *testing.T) {
	handler := &routeHandler{
		responses: map[string][]string{
			"/Security/StartAuthentication": {
				startAuthResponse([]models.Challenge{{Mechanisms: []models.Mechanism{oobMechanism}}}),
			},
			"/Security/AdvanceAuthentication": {
				advAuthResponse(true, "OobPending", "", ""),
				advAuthResponse(true, "OobPending", "", ""),
				advAuthResponse(true, "Success", "test-jwt-token", ""),
			},
		},
	}
	server := httptest.NewServer(handler)
	defer server.Close()

	con := &mockConsole{
		timeoutInputQueue: []*string{nil, strPtr("123456")},
	}

	service := NewAuthService(server.Client(), con, server.URL)
	result, err := service.Authenticate("testuser", false, "")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "test-jwt-token" {
		t.Fatalf("expected test-jwt-token, got %s", result)
	}
}

func TestAuthenticateWithOathMechanismPromptsForOtp(t *testing.T) {
	handler := &routeHandler{
		responses: map[string][]string{
			"/Security/StartAuthentication": {
				startAuthResponse([]models.Challenge{{Mechanisms: []models.Mechanism{oathMechanism}}}),
			},
			"/Security/AdvanceAuthentication": {
				advAuthResponse(true, "OobPending", "", ""),
				advAuthResponse(true, "Success", "test-jwt-token", ""),
			},
		},
	}
	server := httptest.NewServer(handler)
	defer server.Close()

	con := &mockConsole{
		inputQueue: []string{"123456"},
	}

	service := NewAuthService(server.Client(), con, server.URL)
	result, err := service.Authenticate("testuser", false, "")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "test-jwt-token" {
		t.Fatalf("expected test-jwt-token, got %s", result)
	}
}

func TestAuthenticateWithDuoMechanismOpensBrowserAndPolls(t *testing.T) {
	handler := &routeHandler{
		responses: map[string][]string{
			"/Security/StartAuthentication": {
				startAuthResponse([]models.Challenge{{Mechanisms: []models.Mechanism{duoMechanism}}}),
			},
			"/Security/AdvanceAuthentication": {
				advAuthResponse(true, "OobPending", "", ""),
				advAuthResponse(true, "Success", "test-jwt-token", ""),
			},
		},
	}
	server := httptest.NewServer(handler)
	defer server.Close()

	con := &mockConsole{
		timeoutInputQueue: []*string{nil, nil},
	}

	service := NewAuthService(server.Client(), con, server.URL)
	result, err := service.Authenticate("testuser", false, "")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "test-jwt-token" {
		t.Fatalf("expected test-jwt-token, got %s", result)
	}
	if len(con.openedURLs) != 1 || con.openedURLs[0] != "https://duo.example.com/auth" {
		t.Fatalf("expected browser to open duo URL, got %v", con.openedURLs)
	}
}

func TestAuthenticateWithStartTextOobMechanismShowsPromptAndPolls(t *testing.T) {
	handler := &routeHandler{
		responses: map[string][]string{
			"/Security/StartAuthentication": {
				startAuthResponse([]models.Challenge{{Mechanisms: []models.Mechanism{stOobMechanism}}}),
			},
			"/Security/AdvanceAuthentication": {
				advAuthResponse(true, "OobPending", "", ""),
				advAuthResponse(true, "Success", "test-jwt-token", ""),
			},
		},
	}
	server := httptest.NewServer(handler)
	defer server.Close()

	con := &mockConsole{
		timeoutInputQueue: []*string{nil},
	}

	service := NewAuthService(server.Client(), con, server.URL)
	result, err := service.Authenticate("testuser", false, "")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "test-jwt-token" {
		t.Fatalf("expected test-jwt-token, got %s", result)
	}
	found := false
	for _, msg := range con.messages {
		if msg == "SMS code sent to your phone" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected SMS prompt message")
	}
}

func TestAuthenticateMultipleChallengesProcessesAll(t *testing.T) {
	handler := &routeHandler{
		responses: map[string][]string{
			"/Security/StartAuthentication": {
				startAuthResponse([]models.Challenge{
					{Mechanisms: []models.Mechanism{textMechanism}},
					{Mechanisms: []models.Mechanism{oobMechanism}},
				}),
			},
			"/Security/AdvanceAuthentication": {
				advAuthResponse(true, "Success", "", ""),
				advAuthResponse(true, "OobPending", "", ""),
				advAuthResponse(true, "Success", "final-token", ""),
			},
		},
	}
	server := httptest.NewServer(handler)
	defer server.Close()

	con := &mockConsole{
		passwordQueue:    []string{"password123"},
		timeoutInputQueue: []*string{nil},
	}

	service := NewAuthService(server.Client(), con, server.URL)
	result, err := service.Authenticate("testuser", false, "")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "final-token" {
		t.Fatalf("expected final-token, got %s", result)
	}
}

func TestAuthenticateMultipleMechanismsUsesConsoleSelection(t *testing.T) {
	handler := &routeHandler{
		responses: map[string][]string{
			"/Security/StartAuthentication": {
				startAuthResponse([]models.Challenge{
					{Mechanisms: []models.Mechanism{oobMechanism, duoMechanism}},
				}),
			},
			"/Security/AdvanceAuthentication": {
				advAuthResponse(true, "OobPending", "", ""),
				advAuthResponse(true, "Success", "selected-token", ""),
			},
		},
	}
	server := httptest.NewServer(handler)
	defer server.Close()

	con := &mockConsole{
		mechanismQueue:    []models.Mechanism{oobMechanism},
		timeoutInputQueue: []*string{nil},
	}

	service := NewAuthService(server.Client(), con, server.URL)
	result, err := service.Authenticate("testuser", false, "")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "selected-token" {
		t.Fatalf("expected selected-token, got %s", result)
	}
}

func TestAuthenticateFailedAuthenticationThrows(t *testing.T) {
	handler := &routeHandler{
		responses: map[string][]string{
			"/Security/StartAuthentication": {
				startAuthResponse([]models.Challenge{{Mechanisms: []models.Mechanism{textMechanism}}}),
			},
			"/Security/AdvanceAuthentication": {
				advAuthResponse(false, "", "", "Invalid credentials"),
			},
		},
	}
	server := httptest.NewServer(handler)
	defer server.Close()

	con := &mockConsole{
		passwordQueue: []string{"wrongpassword"},
	}

	service := NewAuthService(server.Client(), con, server.URL)
	_, err := service.Authenticate("testuser", false, "")

	if err == nil {
		t.Fatal("expected error but got none")
	}
	if !strings.Contains(err.Error(), "Invalid credentials") {
		t.Fatalf("expected error containing 'Invalid credentials', got: %v", err)
	}
}

func TestAuthenticateHttpErrorOnStartThrows(t *testing.T) {
	handler := &routeHandler{
		responses: map[string][]string{
			"/Security/StartAuthentication": {},
		},
	}
	server := httptest.NewServer(handler)
	defer server.Close()

	con := &mockConsole{}

	service := NewAuthService(server.Client(), con, server.URL)
	_, err := service.Authenticate("testuser", false, "")

	if err == nil {
		t.Fatal("expected error but got none")
	}
}

func TestAuthenticateNoTokenInResponseThrows(t *testing.T) {
	handler := &routeHandler{
		responses: map[string][]string{
			"/Security/StartAuthentication": {
				startAuthResponse([]models.Challenge{{Mechanisms: []models.Mechanism{textMechanism}}}),
			},
			"/Security/AdvanceAuthentication": {
				advAuthResponse(true, "Success", "", ""),
			},
		},
	}
	server := httptest.NewServer(handler)
	defer server.Close()

	con := &mockConsole{
		passwordQueue: []string{"password"},
	}

	service := NewAuthService(server.Client(), con, server.URL)
	_, err := service.Authenticate("testuser", false, "")

	if err == nil {
		t.Fatal("expected error but got none")
	}
	if !strings.Contains(err.Error(), "No token") {
		t.Fatalf("expected error containing 'No token', got: %v", err)
	}
}

func TestAuthenticateWithAsPassSessionReturnsSessionJson(t *testing.T) {
	handler := &routeHandler{
		responses: map[string][]string{
			"/Security/StartAuthentication": {
				startAuthResponse([]models.Challenge{{Mechanisms: []models.Mechanism{textMechanism}}}),
			},
			"/Security/AdvanceAuthentication": {
				advAuthResponse(true, "Success", "jwt-token", ""),
			},
			"/PasswordVault/WebServices/PIMServices.svc/Server": {
				`{"ExternalVersion":"13.2"}`,
			},
		},
	}
	server := httptest.NewServer(handler)
	defer server.Close()

	con := &mockConsole{
		passwordQueue: []string{"password"},
	}

	service := NewAuthService(server.Client(), con, server.URL)
	result, err := service.Authenticate("testuser", true, server.URL)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "testuser") {
		t.Fatal("expected result to contain testuser")
	}
	if !strings.Contains(result, "jwt-token") {
		t.Fatal("expected result to contain jwt-token")
	}
	if !strings.Contains(result, "13.2") {
		t.Fatal("expected result to contain 13.2")
	}
}

func TestAuthenticateSingleMechanismAutoSelected(t *testing.T) {
	handler := &routeHandler{
		responses: map[string][]string{
			"/Security/StartAuthentication": {
				startAuthResponse([]models.Challenge{{Mechanisms: []models.Mechanism{textMechanism}}}),
			},
			"/Security/AdvanceAuthentication": {
				advAuthResponse(true, "Success", "auto-token", ""),
			},
		},
	}
	server := httptest.NewServer(handler)
	defer server.Close()

	con := &mockConsole{
		passwordQueue: []string{"password"},
	}

	service := NewAuthService(server.Client(), con, server.URL)
	result, err := service.Authenticate("testuser", false, "")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "auto-token" {
		t.Fatalf("expected auto-token, got %s", result)
	}
}

var _ console.UI = (*mockConsole)(nil)
