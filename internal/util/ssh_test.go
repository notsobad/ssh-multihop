package util

import (
	"testing"

	"github.com/hallelujah-shih/ssh-multihop/internal/config"
	"github.com/stretchr/testify/assert"
)

func TestResolveHost_Localhost(t *testing.T) {
	ip, err := config.ResolveHost("local")
	assert.NoError(t, err)
	assert.Equal(t, "127.0.0.1", ip)
}
