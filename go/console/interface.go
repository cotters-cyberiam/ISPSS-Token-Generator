package console

import "ispss-token/models"

type UI interface {
	SelectMechanism(mechanisms []models.Mechanism) models.Mechanism
	ReadPassword(prompt string) string
	ReadInput(prompt string) string
	ReadInputWithTimeout(prompt string, timeoutSeconds int) *string
	ReadInputSilent(timeoutSeconds int) *string
	WriteMessage(message string)
	WriteWarning(message string)
	WriteSuccess(message string)
	OpenBrowser(url string)
}
