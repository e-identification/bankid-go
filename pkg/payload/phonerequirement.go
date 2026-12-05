package payload

// PhoneRequirement holds the required and optional fields of the Requirement payload.
type PhoneRequirement struct {
	// Whether the user needs to complete the order using a card reader, either CardReaderClass1 or CardReaderClass2.
	// Should always be combined with CertificatePolicies for a smart card.
	CardReader string `validate:"omitempty,oneof=class1 class2" json:"cardReader,omitempty"`
	// The OIDs in certificate policies in the user certificate. One wildcard is allowed from position 5 and forward,
	// e.g. "1.2.752.78.*".
	CertificatePolicies []string `json:"certificatePolicies,omitempty"`
	// If true. the client needs to provide MRTD (Machine readable travel document) information to
	// complete the order.
	Mrtd bool `json:"mrtd,omitempty"`
	// If true, users are required to sign the transaction with their PIN code.
	PinCode bool `json:"pinCode,omitempty"`
	// Whether the user needs to perform a step up, using StepUpMrtd and/or StepUpFace. Multiple values let the user
	// choose. Can not be combined with Mrtd, and StepUpFace can not be the only value.
	StepUp []string `json:"stepUp,omitempty"`
}
