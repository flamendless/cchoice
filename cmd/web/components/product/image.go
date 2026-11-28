package product

import "cchoice/cmd/web/models"

func heroImageURL(data models.ProductPageData) string {
	if data.Meta.OGImage != "" {
		return data.Meta.OGImage
	}
	if data.CDNURL1280 != "" {
		return data.CDNURL1280
	}
	return data.CDNURL
}
