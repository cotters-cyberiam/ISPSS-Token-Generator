package ispss

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"ispss-token/console"
	"ispss-token/models"
)

type AuthService struct {
	http    *http.Client
	console console.UI
	baseURL string
}

func NewAuthService(httpClient *http.Client, con console.UI, baseURL string) *AuthService {
	return &AuthService{
		http:    httpClient,
		console: con,
		baseURL: baseURL,
	}
}

func (s *AuthService) Authenticate(username string, asPassSession bool, pcloudBaseURL string) (string, error) {
	startResp, err := s.startAuthentication(username)
	if err != nil {
		return "", err
	}

	sessionID := startResp.Result.SessionId
	tenantID := startResp.Result.TenantId
	challenges := startResp.Result.Challenges

	var lastResponse *models.AdvanceAuthenticationResponse

	for _, challenge := range challenges {
		var mechanism models.Mechanism
		if len(challenge.Mechanisms) == 1 {
			mechanism = challenge.Mechanisms[0]
		} else {
			mechanism = s.console.SelectMechanism(challenge.Mechanisms)
		}

		lastResponse, err = s.handleChallenge(sessionID, tenantID, mechanism)
		if err != nil {
			return "", err
		}
	}

	if lastResponse == nil || !lastResponse.Success {
		msg := "Authentication failed."
		if lastResponse != nil && lastResponse.Message != "" {
			msg = lastResponse.Message
		}
		return "", errors.New(msg)
	}

	token := lastResponse.Result.Token
	if token == "" {
		return "", errors.New("No token in response.")
	}

	if asPassSession {
		externalVersion, err := s.getPCloudExternalVersion(pcloudBaseURL, token)
		if err != nil {
			return "", err
		}

		session := models.PassSession{
			User:            username,
			BaseUri:         pcloudBaseURL + "/PasswordVault",
			ExternalVersion: externalVersion,
			Token:           token,
		}

		data, err := json.Marshal(session)
		if err != nil {
			return "", err
		}
		return string(data), nil
	}

	return token, nil
}

func (s *AuthService) startAuthentication(username string) (*models.StartAuthenticationResponse, error) {
	body := models.StartAuthenticationRequest{
		User:    username,
		Version: "1.0",
	}

	data, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	resp, err := s.http.Post(s.baseURL+"/Security/StartAuthentication", "application/json", bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result models.StartAuthenticationResponse
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("Failed to parse StartAuthentication response: %w", err)
	}

	return &result, nil
}

func (s *AuthService) handleChallenge(sessionID, tenantID string, mechanism models.Mechanism) (*models.AdvanceAuthenticationResponse, error) {
	body := models.AdvanceAuthenticationRequest{
		SessionId:   sessionID,
		Tenant:      tenantID,
		MechanismId: mechanism.MechanismId,
	}

	if mechanism.AnswerType == "Text" {
		body.Action = "Answer"
		answer := s.console.ReadPassword(mechanism.PromptMechChosen)
		body.Answer = &answer
		return s.advanceAuthentication(body)
	}

	if mechanism.AnswerType == "StartTextOob" || mechanism.AnswerType == "StartOob" {
		body.Action = "StartOOB"
		_, err := s.advanceAuthentication(body)
		if err != nil {
			return nil, err
		}

		if mechanism.Name == "DUO" {
			s.console.WriteWarning("Launching browser for Duo authentication...")
			if mechanism.ThirdPartyMfaRequest != nil && *mechanism.ThirdPartyMfaRequest != "" {
				s.console.OpenBrowser(*mechanism.ThirdPartyMfaRequest)
			}
		}

		if mechanism.AnswerType == "StartTextOob" && mechanism.Name != "OATH" {
			s.console.WriteMessage(mechanism.PromptMechChosen)
		}

		return s.pollForCompletion(sessionID, tenantID, mechanism, body)
	}

	return nil, fmt.Errorf("Unsupported mechanism answer type: %s", mechanism.AnswerType)
}

func (s *AuthService) pollForCompletion(sessionID, tenantID string, mechanism models.Mechanism, body models.AdvanceAuthenticationRequest) (*models.AdvanceAuthenticationResponse, error) {
	if mechanism.Name == "OATH" {
		code := s.console.ReadInput("Enter OATH OTP code")
		answerBody := models.AdvanceAuthenticationRequest{
			SessionId:   sessionID,
			Tenant:      tenantID,
			MechanismId: mechanism.MechanismId,
			Action:      "Answer",
			Answer:      &code,
		}
		return s.advanceAuthentication(answerBody)
	}

	s.console.WriteMessage("Code: (or press Enter to poll)")

	for {
		code := s.console.ReadInputSilent(2)

		var pollBody models.AdvanceAuthenticationRequest
		if code != nil && *code != "" {
			pollBody = models.AdvanceAuthenticationRequest{
				SessionId:   sessionID,
				Tenant:      tenantID,
				MechanismId: mechanism.MechanismId,
				Action:      "Answer",
				Answer:      code,
			}
		} else {
			pollBody = models.AdvanceAuthenticationRequest{
				SessionId:   sessionID,
				Tenant:      tenantID,
				MechanismId: mechanism.MechanismId,
				Action:      "Poll",
			}
		}

		response, err := s.advanceAuthentication(pollBody)
		if err != nil {
			return nil, err
		}

		if response.Result.Summary != "OobPending" {
			return response, nil
		}
	}
}

func (s *AuthService) advanceAuthentication(request models.AdvanceAuthenticationRequest) (*models.AdvanceAuthenticationResponse, error) {
	data, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	resp, err := s.http.Post(s.baseURL+"/Security/AdvanceAuthentication", "application/json", bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result models.AdvanceAuthenticationResponse
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("Failed to parse AdvanceAuthentication response: %w", err)
	}

	return &result, nil
}

func (s *AuthService) getPCloudExternalVersion(pcloudBaseURL, token string) (string, error) {
	req, err := http.NewRequest("GET", pcloudBaseURL+"/PasswordVault/WebServices/PIMServices.svc/Server", nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := s.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var doc map[string]interface{}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return "", err
	}

	externalVersion, ok := doc["ExternalVersion"].(string)
	if !ok {
		return "Unknown", nil
	}

	return externalVersion, nil
}
