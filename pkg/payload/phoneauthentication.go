package payload

import "github.com/e-identification/bankid-go/pkg/internal/http"

// PhoneAuthenticationPayload holds the required and optional fields of the phone authentication request.
type PhoneAuthenticationPayload struct {
	http.Payload `json:"-"`
	// A personal identification number to be used to complete the transaction.
	PersonalNumber string `validate:"required,numeric,len=12" json:"personalNumber"`
	// Indicate if the user or the RP initiated the phone call.
	CallInitiator string `validate:"oneof=user RP" json:"callInitiator"`
	// Requirements on how the auth or sign order must be performed.
	Requirement *PhoneRequirement `json:"requirement,omitempty"`
	// The text to be displayed during authentication. The value must be base 64-encoded.
	// The text can be formatted using CR, LF and CRLF for new lines.
	// 1-1 500 characters after base 64 encoding.
	UserVisibleData UserDataString `validate:"omitempty,base64Length=1500" json:"userVisibleData,omitempty"`
	// Data is not displayed to the user. The value must be base 64-encoded.
	// 1-1 500 characters after base 64-encoding.
	UserNonVisibleData UserDataString `validate:"omitempty,base64Length=1500" json:"userNonVisibleData,omitempty"`
	// The format of userVisibleData, either "plaintext" (default) or "simpleMarkdownV1".
	UserVisibleDataFormat string `validate:"omitempty,oneof=plaintext simpleMarkdownV1" json:"userVisibleDataFormat,omitempty"` // nolint:lll
}
