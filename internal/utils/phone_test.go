package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDisplayMobileNo(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "0997 689 4824", DisplayMobileNo("+639976894824"))
	assert.Equal(t, "short", DisplayMobileNo("short"))
}