package constants

import "strings"

// Home trust banner copy — edit these strings for marketing without touching templates.
const (
	HomeTrustBannerBadge = "Authorized Bosch Dealer"
	HomeHeroHeadline = "Your Bosch partner"
	HomeHeroIntro    = "Browse genuine Bosch tools by brand or category."
)

// HomeTrustBannerSupportLine is plain supporting copy (not pill chips) for the credential strip.
const HomeTrustBannerSupportLine = "Nationwide delivery · Showroom pickup · Genuine Bosch warranty"

// Deprecated: use HomeHeroHeadline.
const HomeTrustBannerHeadline = HomeHeroHeadline

// Deprecated: use HomeTrustBannerSupportLine.
func HomeTrustBannerPoints() []string {
	return strings.Split(HomeTrustBannerSupportLine, " · ")
}

// Deprecated: use HomeHeroHeadline.
const HomeHeroTagline = HomeHeroHeadline