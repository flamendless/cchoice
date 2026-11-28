package constants

import "regexp"

const (
	Pattern1280               = `/1280x1280/`
	PatternPassword           = `[a-zA-Z0-9\-_.!?#@]{8,32}`
	PatternEmail              = `[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`
	PatternName               = `[a-zA-Z\s\-]+`
	PatternMobileNumberFE     = `[0-9]{10}`
	PatternMobileNumber       = `\+63[0-9]{10}`
	PatternOrderReference     = `CCO-[0-9a-zA-Z]+[0-9A-F]{6}`
	PatternPostalCode         = `[0-9]{4}`
	PatternSize               = `/\d+x\d+/`
	PatternSubcategory        = `[a-zA-Z0-9\s\-_]+`
	PatternProductName        = `[a-zA-Z0-9\s\-_.,]+`
	PatternSerialNumber       = `[a-zA-Z0-9\-_]+`
	PatternMultipleSpaces     = `\s+`
	PatternStaffLogSuccessID  = `success\. ID '([^']+)'`
	PatternExternalURL        = `https?://[^\s]+`
	PatternExportPriceCleanup = `[^0-9.\-]`
	PatternThemeTitle         = `[a-zA-Z0-9]{1,24}`
	PatternThemeColor         = `#[0-9a-fA-F]{6}`
	PatternGooseMigrationFile = `^(\d{14})_.+\.sql$`
)

var (
	ReSize               = regexp.MustCompile(PatternSize)
	ReMultipleSpaces     = regexp.MustCompile(PatternMultipleSpaces)
	ReOrderReference     = regexp.MustCompile(`^` + PatternOrderReference + `$`)
	RePassword           = regexp.MustCompile(`^` + PatternPassword + `$`)
	ReEmail              = regexp.MustCompile(`^` + PatternEmail + `$`)
	ReName               = regexp.MustCompile(`^` + PatternName + `$`)
	ReMobileNumber       = regexp.MustCompile(`^` + PatternMobileNumber + `$`)
	RePostalCode         = regexp.MustCompile(`^` + PatternPostalCode + `$`)
	ReStaffLogSuccessID  = regexp.MustCompile(`^` + PatternStaffLogSuccessID + `$`)
	ReExternalURL        = regexp.MustCompile(`^` + PatternExternalURL + `$`)
	ReExportPriceCleanup = regexp.MustCompile(PatternExportPriceCleanup)
	ReThemeTitle         = regexp.MustCompile(`^` + PatternThemeTitle + `$`)
	ReThemeColor         = regexp.MustCompile(`^` + PatternThemeColor + `$`)
	ReGooseMigrationFile = regexp.MustCompile(PatternGooseMigrationFile)
)

var YoutubePatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?:https?://)?(?:www\.)?youtube\.com/watch\?v=([a-zA-Z0-9_-]{11})`),
	regexp.MustCompile(`(?:https?://)?(?:www\.)?youtu\.be/([a-zA-Z0-9_-]{11})`),
	regexp.MustCompile(`(?:https?://)?(?:www\.)?youtube\.com/embed/([a-zA-Z0-9_-]{11})`),
	regexp.MustCompile(`(?:https?://)?(?:www\.)?youtube\.com/v/([a-zA-Z0-9_-]{11})`),
}

func ToPath1280(path string) string {
	return ReSize.ReplaceAllString(path, Pattern1280)
}

func ToPathSize(path, size string) string {
	if path == "" || size == "" {
		return path
	}
	return ReSize.ReplaceAllString(path, "/"+size+"/")
}
