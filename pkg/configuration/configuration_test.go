package configuration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewConfigurationTimeout(t *testing.T) {
	assert.Equal(t, DefaultTimeout, NewConfiguration(TestEnvironment, nil).Timeout)
	assert.Equal(t, 5*time.Second, NewConfiguration(TestEnvironment, nil, WithTimeout(5*time.Second)).Timeout)
}
