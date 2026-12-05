package payload

import "github.com/e-identification/bankid-go/pkg/internal/http"

// PhoneSignPayload holds the required and optional fields for the phone sign payload.
type PhoneSignPayload struct {
	http.Payload `json:"-"`
	// A personal identification number to be used to complete the transaction.
	PersonalNumber string `validate:"required,numeric,len=12" json:"personalNumber"`
	// Indicate if the user or the RP initiated the phone call.
	CallInitiator string `validate:"oneof=user RP" json:"callInitiator"`
	// Requirements on how the auth or sign order must be performed.
	Requirement *PhoneRequirement `json:"requirement,omitempty"`
	// The text to be displayed and signed. The text can be formatted using CR, LF and CRLF for new lines.
	// 1--40 000 characters after base 64 encoding.
	UserVisibleData UserDataString `validate:"required,base64Length=40000" json:"userVisibleData"`
	// Data not displayed for the User.
	// 1-200 000 characters after base 64-encoding.
	UserNonVisibleData UserDataString `validate:"omitempty,base64Length=200000" json:"userNonVisibleData,omitempty"`
	// The format of userVisibleData, either "plaintext" (default) or "simpleMarkdownV1".
	UserVisibleDataFormat string `validate:"omitempty,oneof=plaintext simpleMarkdownV1" json:"userVisibleDataFormat,omitempty"` // nolint:lll
}
