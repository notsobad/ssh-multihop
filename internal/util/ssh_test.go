package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestResolveHost_Localhost(t *testing.T) {
	ip, err := ResolveHost("local")
	assert.NoError(t, err)
	assert.Equal(t, "127.0.0.1", ip)
}
