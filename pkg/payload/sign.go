package payload

import "github.com/e-identification/bankid-go/pkg/internal/http"

// SignPayload holds the required and optional fields for the sign payload.
type SignPayload struct {
	http.Payload `json:"-"`
	// The User IP address as seen by RP. String, IPv4 and IPv6 is allowed.
	EndUserIP string `validate:"ip" json:"endUserIp"`
	// Requirements on how the auth or sign order must be performed.
	Requirement *Requirement `json:"requirement,omitempty"`
	// The text to be displayed and signed. The text can be formatted using CR, LF and CRLF for new lines.
	// 1--40 000 characters after base 64 encoding.
	UserVisibleData UserDataString `validate:"required,base64Length=40000" json:"userVisibleData"`
	// Data not displayed for the User.
	// 1-200 000 characters after base 64-encoding.
	UserNonVisibleData UserDataString `validate:"omitempty,base64Length=200000" json:"userNonVisibleData,omitempty"`
	// The format of userVisibleData, either "plaintext" (default) or "simpleMarkdownV1".
	UserVisibleDataFormat string `validate:"omitempty,oneof=plaintext simpleMarkdownV1" json:"userVisibleDataFormat,omitempty"` // nolint:lll
	// If this is set to true a risk indicator will be included in the collect response when the order completes.
	// The risk indication requires that the endUserIp is correct (otherwise a high risk indication may be returned
	// erroneously).
	ReturnRisk bool `json:"returnRisk,omitempty"`
	// The URL called when an order started on the same device (with the autostart token) completes.
	// It should include a nonce to the session.
	ReturnURL string `validate:"omitempty,max=512" json:"returnUrl,omitempty"`
	// Information about the app the order is started from. Can not be combined with Web.
	App *App `json:"app,omitempty"`
	// Information about the web page the order is started from. Can not be combined with App.
	Web *Web `json:"web,omitempty"`
}
