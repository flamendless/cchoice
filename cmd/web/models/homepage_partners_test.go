package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSectionHasVisiblePartners(t *testing.T) {
	t.Parallel()
	section := PostHomeContentSection{
		Href: "partners",
		Others: []PostHomeContent{
			{BrandImage: &BrandImage{IsComingSoon: true}},
			{BrandImage: &BrandImage{IsComingSoon: false}},
		},
	}
	assert.True(t, SectionHasVisiblePartners(section))
	assert.Len(t, VisiblePartners(section), 1)
}