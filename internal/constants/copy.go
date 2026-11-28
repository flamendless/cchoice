package constants

// Home trust banner copy — edit these strings for marketing without touching templates.
const (
	HomeTrustBannerBadge    = "Authorized Bosch Dealer"
	HomeTrustBannerHeadline = "Your Bosch partner in General Trias, Cavite"
	HomeHeroIntro           = "Browse genuine Bosch tools by brand or category, delivered from our store in General Trias, Cavite."
)

// HomeTrustBannerPoints are short supporting claims shown as chips on the homepage trust strip.
func HomeTrustBannerPoints() []string {
	return []string{
		"Nationwide delivery",
		"Genuine warranty support",
		"Showroom pickup available",
	}
}

// Deprecated: use HomeTrustBannerHeadline. Kept for backwards compatibility during refactors.
const HomeHeroTagline = HomeTrustBannerHeadline