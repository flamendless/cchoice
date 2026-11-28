package utils

import (
	"testing"

	"cchoice/internal/constants"

	"github.com/stretchr/testify/assert"
)

func TestCloudflareGridVariantURL(t *testing.T) {
	t.Parallel()
	base := "https://imagedelivery.net/hash/image-id/public"
	assert.Equal(t, base[:len(base)-len("public")]+"w=96,h=96,fit=contain,format=auto", CloudflareGridVariantURL(base))
	assert.Equal(t, "/local/path", CloudflareGridVariantURL("/local/path"))
}

func TestGridProductCDNURL(t *testing.T) {
	t.Parallel()
	called := ""
	getCDN := func(path string) string {
		called = path
		return "url:" + path
	}
	path := "static/images/product_images/bosch/webp/640x640/foo.webp"
	got := GridProductCDNURL(path, "", getCDN)
	assert.Equal(t, constants.ToPathSize(path, constants.DefaultThumbnailSize), called)
	assert.Contains(t, got, "96x96")

	staticCDN := "/cchoice/static/images/product_images/bosch/webp/96x96/foo.webp"
	staticCalled := false
	getCDNStatic := func(path string) string {
		staticCalled = true
		return "url:" + path
	}
	gotStatic := GridProductCDNURL(path, staticCDN, getCDNStatic)
	assert.Equal(t, staticCDN, gotStatic)
	assert.False(t, staticCalled)
}