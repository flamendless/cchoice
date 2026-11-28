package models

import (
	"encoding/json"

	"cchoice/internal/seo"
	"cchoice/internal/utils"
)

type ProductsMeta struct {
	Title          string
	Content        string
	CanonicalURL   string
	OGImage        string
	OGType         string
	Robots         string
	Keywords       string
	StructuredData json.RawMessage
	PriceAmount    string
	PriceCurrency  string
	TwitterCard    string
}

type SiteSEO struct {
	Title          string
	Description    string
	CanonicalURL   string
	Robots         string
	Keywords       string
	OGTitle        string
	OGDescription  string
	OGType         string
	OGURL          string
	OGImage        string
	TwitterCard    string
	StructuredData json.RawMessage
}

func DefaultSiteSEO() SiteSEO {
	canonical := utils.SiteURL("/")
	ogImage := seo.DefaultOGImage
	return SiteSEO{
		Title:          seo.SiteTitle,
		Description:    seo.SiteDescription,
		CanonicalURL:   canonical,
		Robots:         "index, follow, max-image-preview:large",
		Keywords:       seo.SiteKeywords,
		OGTitle:        seo.SiteOGTitle,
		OGDescription:  seo.SiteOGDescription,
		OGType:         "website",
		OGURL:          canonical,
		OGImage:        ogImage,
		TwitterCard:    "summary_large_image",
		StructuredData: seo.BuildSiteStructuredData(canonical, ogImage),
	}
}

func NotFoundSEO() SiteSEO {
	seoMeta := DefaultSiteSEO()
	seoMeta.Robots = "noindex, follow"
	seoMeta.CanonicalURL = ""
	seoMeta.OGURL = ""
	return seoMeta
}

func HomePageSEO(filters HomePageFilters) SiteSEO {
	seoMeta := DefaultSiteSEO()
	if filters.BrandID != "" {
		seoMeta.Robots = "noindex, follow"
	}
	return seoMeta
}

func CategoryPageSEO(categorySlug, subcategorySlug string) SiteSEO {
	meta := seo.GenerateCategoryMeta(categorySlug, subcategorySlug)
	return SiteSEO{
		Title:          meta.Title,
		Description:    meta.Description,
		CanonicalURL:   meta.CanonicalURL,
		Robots:         meta.Robots,
		Keywords:       meta.Keywords,
		OGTitle:        meta.Title,
		OGDescription:  meta.Description,
		OGType:         meta.OGType,
		OGURL:          meta.CanonicalURL,
		OGImage:        meta.OGImage,
		TwitterCard:    meta.TwitterCard,
		StructuredData: meta.StructuredData,
	}
}

func BrandsListingPageSEO() SiteSEO {
	meta := seo.GenerateBrandsListingMeta()
	return SiteSEO{
		Title:          meta.Title,
		Description:    meta.Description,
		CanonicalURL:   meta.CanonicalURL,
		Robots:         meta.Robots,
		Keywords:       meta.Keywords,
		OGTitle:        meta.Title,
		OGDescription:  meta.Description,
		OGType:         meta.OGType,
		OGURL:          meta.CanonicalURL,
		OGImage:        meta.OGImage,
		TwitterCard:    meta.TwitterCard,
		StructuredData: meta.StructuredData,
	}
}

func staticPageSEO(path, title, description, robots string) SiteSEO {
	canonical := utils.SiteURL(path)
	ogImage := seo.DefaultOGImage
	return SiteSEO{
		Title:          title,
		Description:    description,
		CanonicalURL:   canonical,
		Robots:         robots,
		Keywords:       seo.SiteKeywords,
		OGTitle:        title,
		OGDescription:  description,
		OGType:         "website",
		OGURL:          canonical,
		OGImage:        ogImage,
		TwitterCard:    "summary_large_image",
		StructuredData: seo.BuildSiteStructuredData(utils.SiteURL("/"), ogImage),
	}
}

func CartPageSEO() SiteSEO {
	return staticPageSEO(
		"/carts/",
		"Shopping Cart | C-Choice Construction Supply",
		"Review items in your C-Choice shopping cart, enter shipping details, and proceed to checkout for power tools and construction supplies in the Philippines.",
		"noindex, follow",
	)
}

func TermsPageSEO() SiteSEO {
	return staticPageSEO(
		"/terms",
		"Terms and Conditions | C-Choice Construction Supply",
		"Read the terms and conditions for using the C-Choice online store, including orders, payments, and acceptable use.",
		"index, follow",
	)
}

func PrivacyPageSEO() SiteSEO {
	return staticPageSEO(
		"/privacy",
		"Privacy Policy | C-Choice Construction Supply",
		"Learn how C-Choice collects, uses, and protects your information when you shop for power tools and construction supplies online.",
		"index, follow",
	)
}

func ReturnPolicyPageSEO() SiteSEO {
	return staticPageSEO(
		"/return",
		"Return Policy | C-Choice Construction Supply",
		"C-Choice return policy for defective products: eligibility, inspection, and how to contact customer support in the Philippines.",
		"index, follow",
	)
}

func BrandPageSEO(brandSlug, brandName, ogImageURL string) SiteSEO {
	meta := seo.GenerateBrandMeta(brandSlug, brandName, ogImageURL)
	return SiteSEO{
		Title:          meta.Title,
		Description:    meta.Description,
		CanonicalURL:   meta.CanonicalURL,
		Robots:         meta.Robots,
		Keywords:       meta.Keywords,
		OGTitle:        meta.Title,
		OGDescription:  meta.Description,
		OGType:         meta.OGType,
		OGURL:          meta.CanonicalURL,
		OGImage:        meta.OGImage,
		TwitterCard:    meta.TwitterCard,
		StructuredData: meta.StructuredData,
	}
}
