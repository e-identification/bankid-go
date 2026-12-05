package payload

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUserDataString_RoundTrip(t *testing.T) {
	encoded, err := json.Marshal(SignPayload{UserVisibleData: "Test"})
	if err != nil {
		t.Fatal(err)
	}

	assert.Contains(t, string(encoded), `"userVisibleData":"VGVzdA=="`)

	var decoded SignPayload
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, UserDataString("Test"), decoded.UserVisibleData)
}
