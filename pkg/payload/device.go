package payload

// App holds information about the device the user is using when the order is started from an app.
// At least one field must be set. App and Web can not be used in the same order.
type App struct {
	// The Android package name or iOS bundle identifier of the app.
	AppIdentifier string `validate:"omitempty,min=2,max=256" json:"appIdentifier,omitempty"`
	// The operating system of the device.
	DeviceOS string `validate:"omitempty,max=128" json:"deviceOS,omitempty"`
	// The model of the device.
	DeviceModelName string `validate:"omitempty,max=128" json:"deviceModelName,omitempty"`
	// A unique identifier for the device, e.g. a hash of a device ID.
	DeviceIdentifier string `validate:"omitempty,max=64" json:"deviceIdentifier,omitempty"`
}

// Web holds information about the user's browser when the order is started from a web page.
// At least one field must be set. App and Web can not be used in the same order.
type Web struct {
	// The domain that started the order. Internationalized domain names must be punycode-encoded.
	ReferringDomain string `validate:"omitempty,min=3,max=253" json:"referringDomain,omitempty"`
	// The user agent of the user's browser.
	UserAgent string `validate:"omitempty,max=512" json:"userAgent,omitempty"`
	// A unique identifier for the browser. Do not use a session cookie, use a separate cookie or the hash of one.
	DeviceIdentifier string `validate:"omitempty,max=64" json:"deviceIdentifier,omitempty"`
}
