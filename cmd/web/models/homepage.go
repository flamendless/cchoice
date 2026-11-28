package models

import (
	"cchoice/internal/database/queries"
	"cchoice/internal/enums"
)

type BrandImage struct {
	Filename     string
	Alt          string
	CDNURL       string
	IsComingSoon bool
}

type PostHomeContent struct {
	BrandImage  *BrandImage
	Title       string
	Description string
}

type PostHomeContentSection struct {
	Title  string
	Href   string
	Others []PostHomeContent
}

type PromoItem struct {
	ID          string
	Title       string
	Description string
	MediaURL    string
	Type        enums.PromoType
	BannerOnly  bool
	Href        string
}

type HomePageFilters struct {
	BrandID string
}

type HomePageData struct {
	RandomSaleProduct         RandomSaleProduct
	Sections                  []PostHomeContentSection
	ActivePromos              []PromoItem
	Filters                   HomePageFilters
	ThemeCSS                  string
	CategoryTiles             []CategorySidePanelText
	FeaturedProducts          []CategorySectionProduct
	CategorySections          []GroupedCategorySection
	PreloadedCategoryProducts map[string]CategorySectionProducts
}

func FeaturedProductsFromPreload(preloaded map[string]CategorySectionProducts, limit int) []CategorySectionProduct {
	if limit <= 0 || len(preloaded) == 0 {
		return nil
	}
	out := make([]CategorySectionProduct, 0, limit)
	for _, section := range preloaded {
		for _, product := range section.Products {
			out = append(out, product)
			if len(out) >= limit {
				return out
			}
		}
	}
	return out
}

type RandomSaleProduct struct {
	ProductID          string
	Slug               string
	CDNURL             string
	CDNURL1280         string
	OrigPriceDisplay   string
	PriceDisplay       string
	DiscountPercentage string
	queries.GetRandomProductOnSaleRow
}

type ProductSpec struct {
	Label string
	Value string
}

type ProductExternalPlatformLink struct {
	Platform enums.ExternalPlatform
	URL      string
}

type ProductPageData struct {
	Meta                       ProductsMeta
	Slug                       string
	ProductID                  string
	Serial                     string
	Name                       string
	Description                string
	BrandID                    string
	BrandSlug                  string
	BrandName                  string
	BrandThumbnail             string
	ProductCategory            string
	ProductSubcategory         string
	ImagePath                  string
	ThumbnailPath              string
	CDNURL                     string
	CDNURL1280                 string
	UnitPriceWithoutVat        int64
	UnitPriceWithVat           int64
	UnitPriceWithoutVatDisplay string
	PriceDisplay               string
	OrigPriceDisplay           string
	DiscountPercentage         string
	IsOnSale                   bool
	Colours                    []string
	Sizes                      []string
	Specs                      []ProductSpec
	ExternalLinks              []ProductExternalPlatformLink
}

type RelatedProduct struct {
	ProductID          string
	Slug               string
	Name               string
	Serial             string
	BrandName          string
	CDNURL             string
	CDNURL1280         string
	OrigPriceDisplay   string
	PriceDisplay       string
	DiscountPercentage string
}

type BrandLogoURLFunc func(filename string) string

func BuildPostHomeContentSections(getBrandLogoURL BrandLogoURLFunc) []PostHomeContentSection {
	return []PostHomeContentSection{
		{
			Title: "About Us",
			Href:  "about-us",
			Others: []PostHomeContent{
				{
					Title:       "Who We Are",
					Description: "We are a dedicated company and trusted dealer, committed to selecting the right partners who provide high-quality tools and accessories to drive better progress in the future",
				},
				{
					Title:       "Vision",
					Description: "To be one of the leading importers of advance and innovative construction and fabrication tools and equipments",
				},
				{
					Title:       "Mission",
					Description: "To provide quality products certified by international manufacturers in both construction and fabrication materials industries",
				},
			},
		},

		{
			Title:  "Our Store",
			Href:   "store",
			Others: []PostHomeContent{},
		},

		{
			Title: "Our Services",
			Href:  "services",
			Others: []PostHomeContent{
				{
					Title:       "Sales",
					Description: "Quality construction tools and materials, competitively priced and sourced from trusted brands for every project scale",
				},
				{
					Title:       "Service",
					Description: "Reliable soonest delivery, after-sales support, product guidance, and technical assistance to keep your operations running smoothly",
				},
				{
					Title:       "Spare Parts",
					Description: "Genuine spare parts availability to extend equipment life and minimize downtime on site",
				},
			},
		},

		{
			Title: "Our Partners",
			Href:  "partners",
			Others: []PostHomeContent{
				{
					BrandImage: &BrandImage{
						Filename: "BOSCH.webp",
						Alt:      "Bosch image",
						CDNURL:   getBrandLogoURL("BOSCH.webp"),
					},
				},
				{
					BrandImage: &BrandImage{
						Filename: "INGCO.webp",
						Alt:      "Ingco image",
						CDNURL:   getBrandLogoURL("INGCO.webp"),
					},
				},
				{
					BrandImage: &BrandImage{
						Filename:     "TAILIN.webp",
						Alt:          "Tailin image",
						CDNURL:       getBrandLogoURL("TAILIN.webp"),
						IsComingSoon: true,
					},
				},
				{
					BrandImage: &BrandImage{
						Filename:     "BOSUN.webp",
						Alt:          "Bosun image",
						CDNURL:       getBrandLogoURL("BOSUN.webp"),
						IsComingSoon: true,
					},
				},
				{
					BrandImage: &BrandImage{
						Filename:     "NORTON.webp",
						Alt:          "NORTON image",
						CDNURL:       getBrandLogoURL("NORTON.webp"),
						IsComingSoon: true,
					},
				},
				{
					BrandImage: &BrandImage{
						Filename:     "DONGCHENG.webp",
						Alt:          "DONGCHENG image",
						CDNURL:       getBrandLogoURL("DONGCHENG.webp"),
						IsComingSoon: true,
					},
				},
				{
					BrandImage: &BrandImage{
						Filename:     "BERNMANN.webp",
						Alt:          "BERNMANN image",
						CDNURL:       getBrandLogoURL("BERNMANN.webp"),
						IsComingSoon: true,
					},
				},
				{
					BrandImage: &BrandImage{
						Filename:     "YOHINO.webp",
						Alt:          "YOHINO image",
						CDNURL:       getBrandLogoURL("YOHINO.webp"),
						IsComingSoon: true,
					},
				},
				{
					BrandImage: &BrandImage{
						Filename:     "ZEKOKI.webp",
						Alt:          "ZEKOKI image",
						CDNURL:       getBrandLogoURL("ZEKOKI.webp"),
						IsComingSoon: true,
					},
				},
				{
					BrandImage: &BrandImage{
						Filename:     "POWERCRAFT.webp",
						Alt:          "POWERCRAFT image",
						CDNURL:       getBrandLogoURL("POWERCRAFT.webp"),
						IsComingSoon: true,
					},
				},
				{
					BrandImage: &BrandImage{
						Filename:     "TATARA.webp",
						Alt:          "TATARA image",
						CDNURL:       getBrandLogoURL("TATARA.webp"),
						IsComingSoon: true,
					},
				},
			},
		},

	}
}

// SectionHasVisiblePartners reports whether the partners section has at least one non–coming-soon logo.
func SectionHasVisiblePartners(section PostHomeContentSection) bool {
	if section.Href != "partners" {
		return true
	}
	for _, content := range section.Others {
		if content.BrandImage != nil && !content.BrandImage.IsComingSoon {
			return true
		}
	}
	return false
}

// VisiblePartners returns partner entries that are not marked coming soon.
func VisiblePartners(section PostHomeContentSection) []PostHomeContent {
	out := make([]PostHomeContent, 0, len(section.Others))
	for _, content := range section.Others {
		if content.BrandImage != nil && !content.BrandImage.IsComingSoon {
			out = append(out, content)
		}
	}
	return out
}
