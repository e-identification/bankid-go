package payload

const (
	// CardReaderClass1 requires a card reader where the PIN code is entered on a computer keyboard, or a card reader
	// of higher class.
	CardReaderClass1 = "class1"
	// CardReaderClass2 requires a card reader where the PIN code is entered on the reader.
	CardReaderClass2 = "class2"
	// StepUpMrtd requires the user to confirm their identity with a valid Swedish passport or national ID card.
	StepUpMrtd = "mrtd"
	// StepUpFace requires the user to confirm their identity with facial recognition.
	StepUpFace = "face"
)

// Requirement holds the required and optional fields of the Requirement payload.
type Requirement struct {
	// Whether the user needs to complete the order using a card reader, either CardReaderClass1 or CardReaderClass2.
	// Should always be combined with CertificatePolicies for a smart card.
	CardReader string `validate:"omitempty,oneof=class1 class2" json:"cardReader,omitempty"`
	// The OIDs in certificate policies in the user certificate. One wildcard is allowed from position 5 and forward,
	// e.g. "1.2.752.78.*".
	CertificatePolicies []string `json:"certificatePolicies,omitempty"`
	// A personal identification number to be used to complete the transaction.
	PersonalNumber string `validate:"omitempty,numeric,len=12" json:"personalNumber,omitempty"`
	// If true. the client needs to provide MRTD (Machine readable travel document) information to
	// complete the order.
	Mrtd bool `json:"mrtd,omitempty"`
	// If true, users are required to sign the transaction with their PIN code.
	PinCode bool `json:"pinCode,omitempty"`
	// Whether the user needs to perform a step up, using StepUpMrtd and/or StepUpFace. Multiple values let the user
	// choose. Can not be combined with Mrtd, and StepUpFace can not be the only value.
	StepUp []string `json:"stepUp,omitempty"`
}
