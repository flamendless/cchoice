package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFeaturedProductsFromPreload(t *testing.T) {
	t.Parallel()
	preloaded := map[string]CategorySectionProducts{
		"a": {Products: []CategorySectionProduct{{Slug: "one"}, {Slug: "two"}}},
		"b": {Products: []CategorySectionProduct{{Slug: "three"}}},
	}
	got := FeaturedProductsFromPreload(preloaded, 2)
	assert.Len(t, got, 2)
	assert.Empty(t, FeaturedProductsFromPreload(nil, 5))
}