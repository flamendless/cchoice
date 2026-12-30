package models

import (
	"cchoice/internal/constants"
	"cchoice/internal/database/queries"
	"cchoice/internal/encode"
	"cchoice/internal/enums"
	"cchoice/internal/utils"
	"time"
)

type HeaderRowText struct {
	Label string
	URL   string
}

type FooterRowText struct {
	Label    string
	URL      string
	Hideable bool
}

type CategorySidePanelText struct {
	Label          string
	URL            string
	ScrollTargetID string
}

type BrandSidePanelText struct {
	Label   string
	URL     string
	BrandID string
	Slug    string
}

type Brand struct {
	ID     string
	Name   string
	Status enums.BrandStatus
}

type CategorySection struct {
	ID    string
	Label string
}

type Subcategory struct {
	CategoryID string
	Label      string
}

type GroupedCategorySection struct {
	Label          string
	ScrollTargetID string
	Subcategories  []Subcategory
}

type CategorySectionProduct struct {
	ProductID          string
	Slug               string
	CDNURL             string
	CDNURL1280         string
	OrigPriceDisplay   string
	PriceDisplay       string
	DiscountPercentage string
	queries.GetProductsByCategoryIDRow
}

type CategorySectionProducts struct {
	ID           string
	Category     string
	Subcategory  string
	Products     []CategorySectionProduct
	HighPriority bool
	LargeGrid    bool
}

func (p CategorySectionProducts) WithHighPriority(highPriority bool) CategorySectionProducts {
	p.HighPriority = highPriority
	return p
}

type CDNURLFunc func(path string) string

func ToCategorySectionProducts[T queries.GetProductsByCategoryIDRow](
	encoder encode.IEncode,
	getCDNURL CDNURLFunc,
	data []T,
) []CategorySectionProduct {
	res := make([]CategorySectionProduct, 0, len(data))
	for _, d := range data {
		r := queries.GetProductsByCategoryIDRow(d)
		origPrice, discountedPrice, discountPercentage := utils.GetOrigAndDiscounted(
			r.IsOnSale,
			r.UnitPriceWithVat,
			r.UnitPriceWithVatCurrency,
			r.SalePriceWithVat,
			r.SalePriceWithVatCurrency,
		)

		gridURL := utils.GridProductCDNURL(r.ThumbnailPath, r.CdnUrlThumbnail.String, getCDNURL)
		if gridURL == "" {
			gridURL = getCDNURL(r.ThumbnailPath)
		}
		cdn1280 := r.CdnUrl.String
		if cdn1280 == "" {
			cdn1280 = getCDNURL(constants.ToPath1280(r.ThumbnailPath))
		}
		res = append(res, CategorySectionProduct{
			GetProductsByCategoryIDRow: r,
			ProductID:                  encoder.Encode(r.ID),
			Slug:                       r.Slug.String,
			CDNURL:                     gridURL,
			CDNURL1280:                 cdn1280,
			OrigPriceDisplay:           origPrice.Display(),
			PriceDisplay:               discountedPrice.Display(),
			DiscountPercentage:         discountPercentage,
		})
	}
	return res
}

type SearchResultProduct struct {
	ProductID    string
	CDNURL       string
	CDNURL1280   string
	PriceDisplay string
	queries.GetProductsBySearchQueryRow
}

func ToSearchResultProduct[T queries.GetProductsBySearchQueryRow](
	encoder encode.IEncode,
	getCDNURL CDNURLFunc,
	data T,
) SearchResultProduct {
	r := queries.GetProductsBySearchQueryRow(data)
	price := utils.NewMoney(r.UnitPriceWithVat, r.UnitPriceWithVatCurrency)

	cdnURL := r.CdnUrl.String
	if cdnURL == "" {
		cdnURL = getCDNURL(r.ThumbnailPath)
	}
	cdnURLThumbnail := r.CdnUrlThumbnail.String
	if cdnURLThumbnail == "" {
		cdnURLThumbnail = getCDNURL(constants.ToPath1280(r.ThumbnailPath))
	}

	return SearchResultProduct{
		GetProductsBySearchQueryRow: r,
		ProductID:                   encoder.Encode(r.ID),
		CDNURL:                      cdnURL,
		CDNURL1280:                  cdnURLThumbnail,
		PriceDisplay:                price.Display(),
	}
}

type AdminStaffProfile struct {
	MyAttendance     *Attendance
	InShop           *bool
	OutShop          *bool
	FullName         string
	FirstName        string
	MiddleName       string
	LastName         string
	Birthdate        string
	DateHired        string
	Position         string
	Email            string
	MobileNo         string
	ScheduledTimeIn  string
	ScheduledTimeOut string
	SelectedDate     string
	CurrentDate      string
	CurrentTime      string
	LocationDisplay  string
	DistanceMeters   float64
	Lat              float64
	Lng              float64
	UserType         enums.StaffUserType
	Status           enums.StaffStatus
	HasTimeIn        bool
	HasTimeOut       bool
	CanTimeIn        bool
	CanTimeOut       bool
	CanLunchBreakIn  bool
	CanLunchBreakOut bool
	RequireInShop    bool
}

type CustomerProfile struct {
	FullName     string
	FirstName    string
	MiddleName   string
	LastName     string
	Birthdate    string
	Sex          string
	Email        string
	MobileNo     string
	CompanyName  string
	CustomerType enums.CustomerType
	Status       enums.CustomerStatus
}

type CustomerOrderListItem struct {
	ID             string
	OrderReference string
	Status         enums.OrderStatus
	IsPaid         bool
	OrderedAt      string
	EarnedCPoints  string
}

type CustomerOrderDetailPageData struct {
	Profile CustomerProfile
	Details AdminOrderDetails
	Track   AdminOrderTrackModalData
}

type CustomerQuotationListItem struct {
	ID           string
	Status       enums.QuotationStatus
	TotalItems   int64
	TotalDisplay string
	SubmittedAt  string
}

type CustomerQuotationDetailPageData struct {
	ID             string
	Status         enums.QuotationStatus
	SubmittedAt    string
	UpdatedAt      string
	Lines          []AdminQuotationLineItem
	TotalItems     int64
	TotalPrice     string
	TotalDiscounts string
	Total          string
	History        []AdminQuotationStatusHistoryEntry
	FlowSteps      []enums.QuotationStatus
	CurrentStatus  enums.QuotationStatus
}

type AttendanceStat struct {
	In            string
	Out           string
	Duration      string
	DurationColor string
	InLocation    string
	OutLocation   string
	InDeviceInfo  string
	OutDeviceInfo string
	InStatus      enums.TimeInStatus
	OutStatus     enums.TimeOutStatus
	InLate        time.Duration
	Undertime     time.Duration
	EarlyIn       time.Duration
	InShop        bool
	OutShop       bool
}

type Attendance struct {
	StaffID          string
	FullName         string
	Date             string
	ScheduledTimeIn  string
	ScheduledTimeOut string
	Attendance       AttendanceStat
	LunchBreak       AttendanceStat
}

type AdminSuperuserPage struct {
	FullName     string
	CurrentDate  string
	CurrentTime  string
	SelectedDate string
	Attendances  []Attendance
}

type AdminBrand struct {
	ID   string
	Name string
}

type AdminCategory struct {
	Category      string
	Subcategories []string
}

type AdminSubcategory struct {
	Category    string
	Subcategory string
}

type AdminProductForm struct {
	CategoriesJSON string
	VATPercentage  string
	Brands         []AdminBrand
	Categories     []AdminCategory
	Subcategories  []AdminSubcategory
}

type AdminProductSpecsForm struct {
	Colours       string
	Sizes         string
	Segmentation  string
	PartNumber    string
	Power         string
	Capacity      string
	ScopeOfSupply string
	Weight        string
	WeightUnit    enums.WeightUnit
}

type AdminProductListItem struct {
	ID            string
	Name          string
	Slug          string
	Serial        string
	Description   string
	Brand         string
	Price         string
	SalePrice     string
	Category      string
	Subcategory   string
	ThumbnailPath string
	CDNURL        string
	CDNURL1280    string
	CreatedAt     string
	UpdatedAt     string
	Colours       string
	Sizes         string
	Segmentation  string
	PartNumber    string
	Power         string
	Capacity      string
	ScopeOfSupply string
	Weight        string
	WeightUnit    string
	Status        enums.ProductStatus
	Stocks        string
}

type AdminProductInventoryListItem struct {
	ID            string
	ProductID     string
	ProductSerial string
	ProductSlug   string
	ProductName   string
	BrandName     string
	Status        enums.ProductStatus
	StocksIn      enums.StocksIn
	Stocks        int64
	UpdatedAt     string
}

type AdminProductEditForm struct {
	ProductID      string
	Serial         string
	Name           string
	Description    string
	BrandID        string
	BrandName      string
	Category       string
	Subcategory    string
	Price          string
	Status         enums.ProductStatus
	Specs          AdminProductSpecsForm
	ImagePath      string
	ImageCDNURL    string
	CategoriesJSON string
	VATPercentage  string
	Brands         []AdminBrand
	Categories     []AdminCategory
	StocksIn       enums.StocksIn
	Stocks         string
	SalePrice      string
	SaleStartDate  string
	SaleEndDate    string
	StatusReadOnly bool
	DraftPriceOnly bool
	UpdateURL      string
	ListPageURL    string
	ExternalLinks  []AdminProductExternalLink
}

type AdminProductExternalLink struct {
	Platform enums.ExternalPlatform
	URL      string
}

type LeaveCreditSummary struct {
	Granted           float64
	Used              float64
	Remaining         float64
	ValidUntilDisplay string
}

type LeaveRangeWorkingHoursPreview struct {
	InvalidRange        bool
	WorkingDays         int
	WorkingHours        float64
	ExceedsBalance      bool
	UsedDefaultSchedule bool
}

type TimeOffGrantFormState struct {
	StaffID        string
	Hours          string
	Note           string
	ValidFromDate  string
	ValidFromTime  string
	ValidUntilDate string
	ValidUntilTime string
	FormError      string
}

type StaffTimeOff struct {
	ID           string
	StaffID      string
	FullName     string
	StartDate    string
	EndDate      string
	Hours        float64
	Description  string
	CreatedAt    string
	Status       enums.TimeOffStatus
	RejectReason string
	ApprovedBy   string
	ApprovedAt   string
	Type         enums.TimeOff
	Approved     bool
}

type Staff struct {
	ID       string
	FullName string
	Email    string
	Position string
	UserType enums.StaffUserType
}

type AdminStaffListItem struct {
	ID       string
	FullName string
	Position string
	Email    string
	MobileNo string
	Roles    []enums.StaffRole
	UserType enums.StaffUserType
	Status   enums.StaffStatus
}

type AdminStaffEditItem struct {
	ID              string
	FullName        string
	Status          enums.StaffStatus
	Position        string
	TimeInSchedule  string
	TimeOutSchedule string
	RequireInShop   bool
}

type AdminHolidayListItem struct {
	ID   string
	Date string
	Name string
	Type enums.HolidayType
}

type AdminBrandListItem struct {
	ID           string
	Name         string
	LogoS3URL    string
	BrandImageID string
	ProductCount int64
	CreatedAt    string
	Status       enums.BrandStatus
}

type StaffLog struct {
	ID              string
	StaffID         string
	FullName        string
	FirstName       string
	MiddleName      string
	LastName        string
	CreatedAt       string
	Action          string
	Module          string
	Result          string
	ReferenceLabel  string
	ReferenceURL    string
	ReferenceNewTab bool
}

type TablePagination struct {
	Page          int
	PerPage       int
	TotalCount    int64
	TableURL      string
	Include       string
	ContentTarget string
}

type AdminCustomerListItem struct {
	ID           string
	Email        string
	FirstName    string
	MiddleName   string
	LastName     string
	Birthdate    string
	Sex          string
	CompanyName  string
	CreatedAt    string
	CustomerType enums.CustomerType
	IsVerified   enums.CustomerStatus
}

type AdminThemeListItem struct {
	ID                string
	Title             string
	Status            enums.ThemeStatus
	StartDate         string
	EndDate           string
	Configuration     map[string]string
	ConfigurationType enums.ThemeConfigType
	Active            bool
	CreatedAt         string
}

type AdminTrackedLinkListItem struct {
	ID             string
	Name           string
	Slug           string
	DestinationURL string
	Source         enums.TrackedLinkSource
	Medium         enums.TrackedLinkMedium
	Campaign       string
	Clicks         int64
	Status         enums.TrackedLinkStatus
}

type QuotationLine struct {
	ID                    string
	ProductSerial         string
	ProductName           string
	BrandName             string
	Quantity              int64
	TotalPrice            string
	TotalDiscount         string
	OriginalPriceSnapshot string
	SalePriceSnapshot     string
}

type QuotationSummary struct {
	TotalItems     int64
	TotalPrice     string
	TotalDiscounts string
	Total          string
}

type QuotationProduct struct {
	ID                 string
	Slug               string
	Serial             string
	Name               string
	BrandName          string
	Category           string
	Subcategory        string
	Quantity           int64
	OrigPriceDisplay   string
	PriceDisplay       string
	DiscountPercentage string
}
