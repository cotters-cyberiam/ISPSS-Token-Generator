package models

type StartAuthenticationRequest struct {
	TenantId *string `json:"TenantId,omitempty"`
	User     string  `json:"User"`
	Version  string  `json:"Version"`
}

type Mechanism struct {
	MechanismId       string  `json:"MechanismId"`
	Name              string  `json:"Name"`
	AnswerType        string  `json:"AnswerType"`
	PromptMechChosen  string  `json:"PromptMechChosen"`
	PromptSelectMech  string  `json:"PromptSelectMech"`
	ThirdPartyMfaRequest *string `json:"ThirdPartyMfaRequest,omitempty"`
}

type Challenge struct {
	Mechanisms []Mechanism `json:"Mechanisms"`
}

type StartAuthenticationResult struct {
	SessionId  string      `json:"SessionId"`
	TenantId   string      `json:"TenantId"`
	Challenges []Challenge `json:"Challenges"`
}

type StartAuthenticationResponse struct {
	Result StartAuthenticationResult `json:"Result"`
}

type AdvanceAuthenticationRequest struct {
	SessionId   string  `json:"SessionId"`
	Tenant      string  `json:"Tenant"`
	MechanismId string  `json:"MechanismId"`
	Action      string  `json:"Action"`
	Answer      *string `json:"Answer,omitempty"`
}

type AdvanceAuthenticationResult struct {
	Summary string `json:"Summary"`
	Token   string `json:"Token"`
}

type AdvanceAuthenticationResponse struct {
	Success bool                        `json:"success"`
	Result  AdvanceAuthenticationResult `json:"Result"`
	Message string                      `json:"Message"`
}

type PassSession struct {
	User            string `json:"User"`
	BaseUri         string `json:"BaseUri"`
	ExternalVersion string `json:"ExternalVersion"`
	Token           string `json:"Token"`
}
