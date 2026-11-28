package utils

import (
	"fmt"
	"net/http"
	"strings"

	"cchoice/internal/constants"
	"cchoice/internal/enums"
)

const cloudflareImageDeliveryHost = "imagedelivery.net"

// GridProductCDNURL returns a small image URL suitable for product grid cells (~96px).
func GridProductCDNURL(thumbnailPath, cdnThumbnail string, getCDNURL func(string) string) string {
	if cdnThumbnail != "" {
		return CloudflareGridVariantURL(cdnThumbnail)
	}
	if thumbnailPath != "" && !strings.HasSuffix(thumbnailPath, constants.EmptyImageFilename) {
		gridPath := constants.ToPathSize(thumbnailPath, constants.DefaultThumbnailSize)
		return getCDNURL(gridPath)
	}
	return ""
}

// CloudflareGridVariantURL requests a ~96px flexible variant from Cloudflare Images delivery URLs.
func CloudflareGridVariantURL(cdnURL string) string {
	if !strings.Contains(cdnURL, cloudflareImageDeliveryHost) {
		return cdnURL
	}
	if idx := strings.LastIndex(cdnURL, "/"); idx >= 0 {
		return cdnURL[:idx+1] + "w=96,h=96,fit=contain,format=auto"
	}
	return cdnURL
}

func GetContentType(ext string) string {
	imgFormat := enums.ParseImageFormatExtToEnum(ext)
	if imgFormat != enums.IMAGE_FORMAT_UNDEFINED {
		return imgFormat.MIMEType()
	}

	switch ext {
	case ".md":
		return "text/markdown"
	case ".txt":
		return "text/plain"
	case ".html":
		return "text/html"
	case ".json":
		return "application/json"
	default:
		return "application/octet-stream"
	}
}

func IsYouTubeURL(url string) bool {
	for _, pattern := range constants.YoutubePatterns {
		if pattern.MatchString(url) {
			return true
		}
	}
	return false
}

func IsValidProductImageContentType(contentType string) bool {
	switch contentType {
	case enums.IMAGE_FORMAT_JPEG.MIMEType(), enums.IMAGE_FORMAT_PNG.MIMEType(), enums.IMAGE_FORMAT_WEBP.MIMEType():
		return true
	default:
		return false
	}
}

func DetectProductImageContentType(data []byte) (string, error) {
	contentType := http.DetectContentType(data)
	if !IsValidProductImageContentType(contentType) {
		return "", fmt.Errorf("invalid image content type: %s", contentType)
	}
	return contentType, nil
}

func ConvertYouTubeToEmbed(url string) string {
	for _, pattern := range constants.YoutubePatterns {
		matches := pattern.FindStringSubmatch(url)
		if len(matches) >= 2 {
			videoID := matches[1]
			return "https://www.youtube.com/embed/" + videoID
		}
	}
	return url
}
