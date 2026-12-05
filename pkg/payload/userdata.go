package payload

import (
	"encoding/base64"
	"encoding/json"
)

// UserDataString holds the user data.
type UserDataString string

// UnmarshalJSON unmarshal a JSON into a UserDataString.
func (u *UserDataString) UnmarshalJSON(bytes []byte) error {
	var encoded string
	if err := json.Unmarshal(bytes, &encoded); err != nil {
		return err // nolint:wrapcheck
	}

	result, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return err // nolint:wrapcheck
	}

	*u = UserDataString(result)

	return nil
}

// MarshalJSON marshals the type into JSON.
func (u UserDataString) MarshalJSON() ([]byte, error) {
	return json.Marshal(base64.StdEncoding.EncodeToString([]byte(u))) // nolint:wrapcheck
}
