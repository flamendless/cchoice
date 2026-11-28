
package constants

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToPathSize(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "images/96x96/product.jpg", ToPathSize("images/640x640/product.jpg", "96x96"))
	assert.Equal(t, "images/product.jpg", ToPathSize("images/product.jpg", "96x96"))
}