package seo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"cchoice/internal/constants"
	"cchoice/internal/utils"
)

const (
	ProductRobots      = "index, follow, max-image-preview:large"
	ProductOGType      = "product"
	ProductTwitterCard = "summary_large_image"
	DefaultOGImage     = "https://imagedelivery.net/YnES7emCTPeSEVA2N0dB_g/favicons-192x192/public"
	SitemapPlaceholder = "# __SITEMAP__"
)

type Product struct {
	BrandName          string
	BrandSlug          string
	Name               string
	Serial             string
	Description        string
	ProductCategory    string
	ProductSubcategory string
	Power              string
	OnSale             bool
}

type ProductMeta struct {
	Title          string
	Description    string
	CanonicalURL   string
	OGImage        string
	OGType         string
	Robots         string
	Keywords       string
	TwitterCard    string
	PriceAmount    string
	PriceCurrency  string
	StructuredData json.RawMessage
}

type SitemapEntry struct {
	Loc        string
	LastMod    time.Time
	ChangeFreq string
	Priority   string
}

type breadcrumbItem struct {
	Type     string `json:"@type"`
	Position int    `json:"position"`
	Name     string `json:"name"`
	Item     string `json:"item,omitempty"`
}

type reviewAuthor struct {
	Type string `json:"@type"`
	Name string `json:"name"`
}

type reviewSchema struct {
	Type       string       `json:"@type"`
	Name       string       `json:"name,omitempty"`
	ReviewBody string       `json:"reviewBody,omitempty"`
	Author     reviewAuthor `json:"author"`
}

func ProductCanonicalURL(siteBaseURL, slug string) string {
	return strings.TrimSuffix(siteBaseURL, "/") + "/product/" + slug
}

func InjectSitemapLine(content, sitemapURL string) string {
	return strings.Replace(content, SitemapPlaceholder, "Sitemap: "+sitemapURL, 1)
}

func EscapeXML(s string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		"'", "&apos;",
		"\"", "&quot;",
	)
	return replacer.Replace(s)
}

func WriteSitemapURL(buf *bytes.Buffer, entry SitemapEntry) {
	fmt.Fprintf(buf, "<url><loc>%s</loc>", EscapeXML(entry.Loc))
	fmt.Fprintf(buf, "<lastmod>%s</lastmod>", entry.LastMod.Format("2006-01-02"))
	fmt.Fprintf(buf, "<changefreq>%s</changefreq>", entry.ChangeFreq)
	fmt.Fprintf(buf, "<priority>%s</priority></url>", entry.Priority)
}

func BuildSitemapXML(homeURL string, products []SitemapEntry) string {
	var buf bytes.Buffer
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	buf.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)

	WriteSitemapURL(&buf, SitemapEntry{
		Loc:        homeURL,
		LastMod:    time.Now().UTC(),
		ChangeFreq: "daily",
		Priority:   "1.0",
	})

	for _, product := range products {
		WriteSitemapURL(&buf, product)
	}

	buf.WriteString(`</urlset>`)
	return buf.String()
}

func buildProductTitle(product Product) string {
	const suffix = " | Price Philippines | C-Choice"
	title := strings.TrimSpace(product.BrandName + " " + product.Name)

	subcategory := utils.SlugToTile(product.ProductSubcategory)
	if subcategory != "" && !strings.Contains(strings.ToLower(title), strings.ToLower(subcategory)) {
		title += " " + subcategory
	}
	power := strings.TrimSpace(product.Power)
	if power != "" && !strings.Contains(strings.ToLower(title), strings.ToLower(power)) {
		title += " " + power
	}
	return title + suffix
}

func buildProductMetaDescription(product Product) string {
	subcategory := utils.SlugToTile(product.ProductSubcategory)
	category := utils.SlugToTile(product.ProductCategory)
	productType := subcategory
	if productType == "" {
		productType = category
	}

	desc := fmt.Sprintf(
		"Buy %s %s",
		product.BrandName,
		product.Name,
	)
	if productType != "" {
		desc += fmt.Sprintf(" — %s", productType)
	}
	power := strings.TrimSpace(product.Power)
	if power != "" {
		desc += fmt.Sprintf(" (%s)", power)
	}
	desc += fmt.Sprintf(
		". Authentic power tools and construction supplies from C-Choice with delivery across the Philippines. SKU %s.",
		product.Serial,
	)
	if product.OnSale {
		desc += " Limited-time sale pricing."
	}
	if len(desc) > 155 {
		desc = desc[:152] + "..."
	}
	return desc
}

func GenerateProductMeta(
	product Product,
	canonicalURL string,
	homeURL string,
	imageURL string,
	priceAmount string,
	priceCurrency string,
) ProductMeta {
	title := buildProductTitle(product)

	description := buildProductMetaDescription(product)

	keywordsParts := []string{
		product.BrandName,
		product.Name,
		product.Serial,
		product.ProductCategory,
		product.ProductSubcategory,
	}
	keywordsParts = append(keywordsParts, BaseProductKeywords()...)
	if strings.EqualFold(product.BrandName, "Bosch") {
		keywordsParts = append(keywordsParts, "bosch philippines", "bosh")
	}
	if strings.EqualFold(product.BrandName, "INGCO") {
		keywordsParts = append(keywordsParts, "ingco philippines")
	}
	keywords := strings.Join(keywordsParts, ", ")

	ogImage := imageURL
	if ogImage == "" {
		ogImage = DefaultOGImage
	}

	return ProductMeta{
		Title:          title,
		Description:    description,
		CanonicalURL:   canonicalURL,
		OGImage:        ogImage,
		OGType:         ProductOGType,
		Robots:         ProductRobots,
		Keywords:       keywords,
		TwitterCard:    ProductTwitterCard,
		PriceAmount:    priceAmount,
		PriceCurrency:  priceCurrency,
		StructuredData: BuildProductStructuredData(product, canonicalURL, ogImage, priceAmount, priceCurrency, homeURL),
	}
}

func categoryBreadcrumbURL(siteBaseURL, categorySlug string) string {
	return CategoryPageURL(siteBaseURL, categorySlug, "")
}

func buildProductBreadcrumbItems(product Product, siteBaseURL string) []breadcrumbItem {
	homeURL := strings.TrimSuffix(siteBaseURL, "/") + "/"
	items := []breadcrumbItem{
		{Type: "ListItem", Position: 1, Name: "Home", Item: homeURL},
	}

	position := 2
	if product.BrandSlug != "" {
		items = append(items, breadcrumbItem{
			Type:     "ListItem",
			Position: position,
			Name:     product.BrandName,
			Item:     BrandPageURL(siteBaseURL, product.BrandSlug),
		})
		position++
	}

	var categoryURL string
	if product.ProductCategory != "" {
		categoryURL = categoryBreadcrumbURL(siteBaseURL, product.ProductCategory)
		items = append(items, breadcrumbItem{
			Type:     "ListItem",
			Position: position,
			Name:     utils.SlugToTile(product.ProductCategory),
			Item:     categoryURL,
		})
		position++
	}

	subcategory := product.ProductSubcategory
	if subcategory != "" && !strings.EqualFold(subcategory, product.ProductCategory) {
		items = append(items, breadcrumbItem{
			Type:     "ListItem",
			Position: position,
			Name:     utils.SlugToTile(subcategory),
			Item:     CategoryPageURL(siteBaseURL, product.ProductCategory, subcategory),
		})
		position++
	}

	items = append(items, breadcrumbItem{
		Type:     "ListItem",
		Position: position,
		Name:     product.Name,
	})

	return items
}

func buildProductReview(product Product) *reviewSchema {
	description := strings.TrimSpace(product.Description)
	if description == "" {
		return nil
	}

	return &reviewSchema{
		Type:       "Review",
		Name:       "Product Overview",
		ReviewBody: description,
		Author: reviewAuthor{
			Type: "Organization",
			Name: "C-Choice",
		},
	}
}

func offerPriceValidUntil() string {
	return time.Now().UTC().AddDate(1, 0, 0).Format(constants.DateLayoutISO)
}

func BuildProductStructuredData(
	product Product,
	canonicalURL string,
	imageURL string,
	priceAmount string,
	priceCurrency string,
	siteBaseURL string,
) json.RawMessage {
	type brand struct {
		Type string `json:"@type"`
		Name string `json:"name"`
	}
	type offer struct {
		Type            string `json:"@type"`
		URL             string `json:"url"`
		PriceCurrency   string `json:"priceCurrency"`
		Price           string `json:"price"`
		PriceValidUntil string `json:"priceValidUntil,omitempty"`
		Availability    string `json:"availability"`
		ItemCondition   string `json:"itemCondition"`
	}
	type breadcrumbList struct {
		Type     string           `json:"@type"`
		ItemList []breadcrumbItem `json:"itemListElement"`
	}
	type productSchema struct {
		Type        string        `json:"@type"`
		Name        string        `json:"name"`
		Description string        `json:"description,omitempty"`
		Image       []string      `json:"image,omitempty"`
		SKU         string        `json:"sku"`
		URL         string        `json:"url"`
		Brand       brand         `json:"brand"`
		Review      *reviewSchema `json:"review,omitempty"`
		Offers      offer         `json:"offers"`
	}
	type graph struct {
		Context string `json:"@context"`
		Graph   []any  `json:"@graph"`
	}

	description := buildProductMetaDescription(product)
	images := []string{}
	if imageURL != "" {
		images = append(images, imageURL)
	}

	schema := graph{
		Context: "https://schema.org",
		Graph: []any{
			productSchema{
				Type:        "Product",
				Name:        fmt.Sprintf("%s %s", product.BrandName, product.Name),
				Description: description,
				Image:       images,
				SKU:         product.Serial,
				URL:         canonicalURL,
				Brand:       brand{Type: "Brand", Name: product.BrandName},
				Review:      buildProductReview(product),
				Offers: offer{
					Type:            "Offer",
					URL:             canonicalURL,
					PriceCurrency:   priceCurrency,
					Price:           priceAmount,
					PriceValidUntil: offerPriceValidUntil(),
					Availability:    "https://schema.org/InStock",
					ItemCondition:   "https://schema.org/NewCondition",
				},
			},
			breadcrumbList{
				Type:     "BreadcrumbList",
				ItemList: buildProductBreadcrumbItems(product, siteBaseURL),
			},
		},
	}

	data, err := json.Marshal(schema)
	if err != nil {
		return nil
	}
	return data
}
