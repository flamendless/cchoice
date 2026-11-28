package server

import (
	"cmp"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	"cchoice/cmd/web/components"
	compcommon "cchoice/cmd/web/components/common"
	compfooter "cchoice/cmd/web/components/footer"
	compheader "cchoice/cmd/web/components/header"
	compsearch "cchoice/cmd/web/components/search"
	compshop "cchoice/cmd/web/components/shop"
	"cchoice/cmd/web/models"
	"cchoice/internal/conf"
	"cchoice/internal/constants"
	"cchoice/internal/database/queries"
	"cchoice/internal/enums"
	"cchoice/internal/errs"
	"cchoice/internal/httputil"
	"cchoice/internal/images"
	"cchoice/internal/logs"
	"cchoice/internal/metrics"
	"cchoice/internal/payments"
	"cchoice/internal/requests"
	"cchoice/internal/server/forms"
	"cchoice/internal/utils"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/goccy/go-json"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

func buildImageCacheKey(path, thumbnail, size, quality string, ext enums.ImageFormat) []byte {
	key := fmt.Sprintf(
		"product_image_%s_t%s_s%s_q%s_%s",
		path,
		thumbnail,
		size,
		quality,
		ext.String(),
	)
	return []byte(key)
}

func validateImagePath(path string, allowedPrefixes []string) (string, error) {
	if path == "" {
		return "", errs.ErrPathEmpty
	}

	if strings.Contains(path, "\x00") {
		return "", errs.ErrPathEmpty
	}

	cleanPath := filepath.Clean(path)

	if strings.Contains(cleanPath, "..") {
		return "", errs.ErrPathTraversalAttempt
	}

	hasValidPrefix := false
	for _, prefix := range allowedPrefixes {
		if strings.HasPrefix(cleanPath, prefix) {
			hasValidPrefix = true
			break
		}
	}
	if !hasValidPrefix {
		return "", errs.ErrPathPrefix
	}

	ext := filepath.Ext(cleanPath)
	imgFormat := enums.ParseImageFormatExtToEnum(ext)
	if imgFormat == enums.IMAGE_FORMAT_UNDEFINED {
		return "", errs.ErrPathInvalidExt
	}

	if len(cleanPath) > constants.MaxImagePathLength {
		return "", errs.ErrPathTooLong
	}

	return cleanPath, nil
}

func (s *Server) RegisterRoutes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.CleanPath)
	r.Use(middleware.RequestID)
	r.Use(PrometheusMiddleware)
	r.Use(middleware.Logger)
	r.Use(SecurityHeadersMiddleware)
	// r.Use(middleware.NoCache)
	r.Use(middleware.Compress(5))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   conf.Conf().AllowedOrigins(),
		AllowedMethods:   []string{http.MethodGet, http.MethodPost},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	urlPrefix := utils.URL("")
	if urlPrefix != "" {
		r.Route(urlPrefix, func(r chi.Router) {
			r.Use(middleware.StripPrefix(urlPrefix))
			s.registerAllRoutes(r)
		})
	} else {
		s.registerAllRoutes(r)
	}

	return r
}

func (s *Server) registerAllRoutes(r chi.Router) {
	// Use staticFS for static assets (JS, CSS, icons)
	if s.staticFS == nil {
		panic(errors.Join(errs.ErrServerInit, errs.ErrServerFSNotSetup))
	}

	// Custom static file handler with caching
	r.Handle("/static/*", http.StripPrefix("/static/", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		const logtag = "[Static Handler]"
		ctx := req.Context()

		path := req.URL.Path
		notModified, file, err := httputil.CacheHeaders(w, req, s.staticFS, path)
		if err != nil {
			logs.LogCtx(ctx).Debug(
				logtag,
				zap.String("path", path),
				zap.Error(err),
			)
			httputil.SetNoCacheHeaders(w)
			http.NotFound(w, req)
			return
		}
		defer file.Close()

		if notModified {
			return
		}

		info, err := file.Stat()
		if err != nil {
			logs.LogCtx(ctx).Error(
				logtag,
				zap.Error(err),
			)
			httputil.SetNoCacheHeaders(w)
			http.NotFound(w, req)
			return
		}

		http.ServeContent(w, req, info.Name(), info.ModTime(), file)
	})))

	r.NotFound(s.notPageHandler)
	r.Get("/terms", s.termsHandler)
	r.Get("/privacy", s.privacyHandler)
	r.Get("/return", s.returnPolicyHandler)
	r.Get("/return-policies", s.returnPoliciesRedirectHandler)
	r.Get("/compliance", s.complianceRedirectHandler)
	r.Get("/tech", s.techHandler)
	r.Get("/maintenance", s.maintenancePageHandler)
	r.Get("/changelogs", s.changelogsHandler)
	r.Get("/platforms", s.platformsPageHandler)
	r.Get("/health", s.healthHandler)
	r.Get("/version", s.versionHandler)
	r.Get("/l/{slug}", s.handleTrackedLink)

	r.With(MetricsBasicAuth).Handle("/metrics", promhttp.Handler())
	r.Post("/collect/event", s.metricsEventHandler)

	r.Get("/", s.indexHandler)
	r.Get("/preview", s.themePreviewHandler)
	r.Get("/settings/header-texts", s.headerTextsHandler)
	r.Get("/settings/footer-texts", s.footerTextsHandler)
	r.Get("/settings/store", s.storeHandler)
	r.Get("/settings/mobile-contact", s.mobileContactHandler)
	r.Get("/settings/mobile-header-contact", s.mobileHeaderContactHandler)
	r.Get("/products/image", s.productsImageHandler)
	r.Get("/brands/logo", s.brandLogoHandler)
	r.Get("/assets/image", s.assetImageHandler)

	r.Post("/search", s.searchHandler)

	AddSearchHandlers(s, r)
	AddProductCategoriesHandlers(s, r)
	AddCategoryPageHandlers(s, r)
	AddProductHandlers(s, r)
	AddSEOHandlers(s, r)
	AddBrandsHandlers(s, r)
	AddBrandPageHandlers(s, r)
	AddCartsHandlers(s, r)
	AddOrdersHandlers(s, r)
	AddShippingHandlers(s, r)
	AddPaymentHandlers(s, r)
	RegisterPaymentWebhooks(s, r)
	AddAuthHandlers(s, r)
	AddAdminHandlers(s, r)
	AddCustomerHandlers(s, r)
	AddCPointsHandlers(s, r)

	//INFO: (Brandon) - unused routes
	r.Post("/checkouts", s.checkoutsHandler)
}

func (s *Server) productsImageHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Products Image Handler]"
	ctx := r.Context()

	var q forms.ProductsImageQuery
	if err := httputil.BindQuery(r, &q); err != nil {
		logs.LogCtx(ctx).Warn(logtag, zap.Error(err))
		http.Error(w, "Invalid image path", http.StatusBadRequest)
		return
	}
	path := q.Path

	cleanPath, err := validateImagePath(path, []string{constants.PathProductImages})
	if err != nil {
		logs.LogCtx(ctx).Warn(
			logtag,
			zap.String("path", path),
			zap.Error(err),
		)
		http.Error(w, "Invalid image path", http.StatusBadRequest)
		return
	}

	ext := enums.IMAGE_FORMAT_PNG
	thumbnail := q.Thumbnail
	if thumbnail == "1" {
		ext = enums.IMAGE_FORMAT_WEBP
	}

	size := q.Size
	quality := q.Quality
	if quality == "best" {
		size = "640x640"
		ext = enums.IMAGE_FORMAT_WEBP
	}

	cacheKey := buildImageCacheKey(cleanPath, thumbnail, size, quality, ext)
	s.serveImage(w, r, cleanPath, ext, cacheKey, logtag)
}

func (s *Server) brandLogoHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Brand Logo Handler]"
	ctx := r.Context()

	var q forms.AssetFilenameQuery
	if err := httputil.BindQuery(r, &q); err != nil {
		logs.LogCtx(ctx).Debug(
			logtag,
			zap.String("error", httputil.ErrorMessage(err)),
		)
		http.Error(w, "missing filename parameter", http.StatusBadRequest)
		return
	}
	filename := q.Filename

	path := "static/images/brand_logos/" + filename

	cleanPath, err := validateImagePath(path, []string{"static/images/brand_logos/"})
	if err != nil {
		logs.LogCtx(ctx).Warn(
			logtag,
			zap.String("path", path),
			zap.Error(err),
		)
		http.Error(w, "Invalid image path", http.StatusBadRequest)
		return
	}

	ext := enums.IMAGE_FORMAT_WEBP
	cacheKey := buildImageCacheKey(cleanPath, "", "", "", ext)
	s.serveImage(w, r, cleanPath, ext, cacheKey, logtag)
}

func (s *Server) assetImageHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Asset Image Handler]"
	ctx := r.Context()

	var q forms.AssetFilenameQuery
	if err := httputil.BindQuery(r, &q); err != nil {
		logs.LogCtx(ctx).Debug(
			logtag,
			zap.String("error", httputil.ErrorMessage(err)),
		)
		http.Error(w, "missing filename parameter", http.StatusBadRequest)
		return
	}
	filename := q.Filename

	path := "static/images/" + filename

	cleanPath, err := validateImagePath(path, []string{"static/images/"})
	if err != nil {
		logs.LogCtx(ctx).Warn(
			logtag,
			zap.String("path", path),
			zap.Error(err),
		)
		http.Error(w, "Invalid image path", http.StatusBadRequest)
		return
	}

	ext := enums.IMAGE_FORMAT_WEBP
	cacheKey := buildImageCacheKey(cleanPath, "", "", "", ext)
	s.serveImage(w, r, cleanPath, ext, cacheKey, logtag)
}

func setProductImageCacheHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "public, max-age=604800, stale-while-revalidate=86400")
}

func (s *Server) serveImage(
	w http.ResponseWriter,
	r *http.Request,
	path string,
	ext enums.ImageFormat,
	cacheKey []byte,
	logtag string,
) {
	ctx := r.Context()
	if data, ok := s.cache.HasGet(nil, cacheKey); ok {
		setProductImageCacheHeaders(w)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if _, err := w.Write(data); err != nil {
			logs.LogCtx(ctx).Error(
				logtag,
				zap.Error(err),
			)
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		metrics.Cache.MemHit()
		return
	} else {
		metrics.Cache.MemMiss()
	}

	if notModified, file, err := httputil.CacheHeaders(w, r, s.productImageFS, path); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.Error(err),
		)
		httputil.SetNoCacheHeaders(w)
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	} else {
		defer file.Close()
		if notModified {
			return
		}
		setProductImageCacheHeaders(w)
	}

	imgData, err := images.GetImageDataB64(s.cache, s.productImageFS, path, ext)
	if err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("path", path),
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if _, err := w.Write([]byte(imgData)); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	s.cache.Set(cacheKey, []byte(imgData))
}

func (s *Server) indexHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Index handler]"
	ctx := r.Context()

	var randomSaleProduct models.RandomSaleProduct
	if conf.Conf().Settings.ShowRandomSaleProduct {
		requestID := middleware.GetReqID(ctx)
		saleProductCacheKey := requests.GenerateRandomSaleProductCacheKey(requestID)
		res, err := requests.GetRandomSaleProduct(
			ctx,
			s.cache,
			&s.SF,
			s.dbRO,
			s.encoder,
			s.GetCDNURL,
			saleProductCacheKey,
		)
		if err != nil {
			logs.LogCtx(ctx).Error(logtag, zap.Error(err), zap.String("message", "failed to get random sale product"))
		}
		if res != nil {
			randomSaleProduct = *res
			metrics.Promo.ProductImpressionHit(randomSaleProduct.ProductID, randomSaleProduct.Name)
		}
	}

	var promoBanners []models.PromoItem
	if conf.Conf().Settings.ShowPromoBanners {
		activePromos, err := s.services.promo.GetActivePromos(ctx)
		if err != nil {
			logs.LogCtx(ctx).Error(logtag, zap.Error(err), zap.String("message", "failed to get active promos"))
		}

		promoBanners = make([]models.PromoItem, 0, len(activePromos))
		for _, p := range activePromos {
			promoBanners = append(promoBanners, models.PromoItem{
				ID:          s.encoder.Encode(p.ID),
				Title:       p.Title,
				Description: p.Description,
				MediaURL:    p.MediaURL,
				Type:        p.Type,
				BannerOnly:  p.BannerOnly.Bool,
				Href:        resolvePromoHref(ctx, s.services.trackedLink, p),
			})
		}
	}

	var q forms.HomeBrandQuery
	if err := httputil.BindQuery(r, &q); err != nil {
		logs.LogCtx(ctx).Warn(logtag, zap.Error(err))
	}
	qBrandID := q.BrandID

	filters := GetHomePageFilters(ctx, s.sessionManager)
	if qBrandID != "" {
		filters.BrandID = qBrandID
		SetHomePageFilters(ctx, s.sessionManager, filters)
	}

	logs.Log().Info(
		logtag,
		zap.String("random sale product", randomSaleProduct.ProductID),
		zap.Int("promo banners", len(promoBanners)),
		zap.String("brand id", filters.BrandID),
	)

	var brandID int64
	if filters.BrandID != "" {
		brandID = s.encoder.Decode(filters.BrandID)
	}

	categorySections, err := requests.GetCategorySectionHandler(
		ctx,
		s.cache,
		&s.SF,
		s.dbRO,
		s.encoder,
		requests.GenerateCategorySectionCacheKey(0, constants.DefaultShopHomeCategorySections),
		0,
		constants.DefaultShopHomeCategorySections,
	)
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err), zap.String("message", "failed to get category sections"))
	}

	preloadedCategoryProducts := s.preloadCategorySectionProducts(
		ctx,
		categorySections,
		brandID,
		constants.DefaultShopInitialPreloadSubcategories,
	)

	var categoryTiles []models.CategorySidePanelText
	tiles, err := requests.GetCategoriesSidePanel(
		ctx,
		s.cache,
		&s.SF,
		s.dbRO,
		[]byte("key_categories_side_panel"),
	)
	switch {
	case err != nil:
		logs.LogCtx(ctx).Error(logtag, zap.Error(err), zap.String("message", "failed to get category tiles"))
	case len(tiles) > constants.DefaultShopHomeCategoryTiles:
		categoryTiles = tiles[:constants.DefaultShopHomeCategoryTiles]
	default:
		categoryTiles = tiles
	}

	homePageData := models.HomePageData{
		Sections:                  models.BuildPostHomeContentSections(s.GetBrandLogoCDNURL),
		RandomSaleProduct:         randomSaleProduct,
		ActivePromos:              promoBanners,
		Filters:                   filters,
		ThemeCSS:                  s.activeThemeCSS(ctx, logtag),
		CategoryTiles:             categoryTiles,
		FeaturedProducts: models.FeaturedProductsFromPreload(
			preloadedCategoryProducts,
			constants.DefaultShopHomeFeaturedProducts,
		),
		CategorySections:          categorySections,
		PreloadedCategoryProducts: preloadedCategoryProducts,
	}

	if err := compshop.HomePage(homePageData).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("path", r.URL.Path),
			zap.String("method", r.Method),
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (s *Server) changelogsHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Changelogs Handler]"
	const limit = 8
	ctx := r.Context()

	var q forms.ChangelogsQuery
	if err := httputil.BindQuery(r, &q); err != nil {
		logs.LogCtx(ctx).Warn(logtag, zap.Error(err))
	}
	queryAppEnv := q.AppEnv
	var parsedAppEnv enums.AppEnv
	if queryAppEnv == "" {
		parsedAppEnv = conf.Conf().AppEnv
	} else {
		parsedAppEnv = enums.ParseAppEnvToEnum(queryAppEnv)
	}

	cacheKey := []byte("changelogs:" + parsedAppEnv.String())
	logsData, err := requests.GetChangeLogs(
		ctx,
		s.cache,
		&s.SF,
		cacheKey,
		parsedAppEnv,
		limit,
	)
	if err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.Stringer("query", parsedAppEnv),
			zap.Int("limit", limit),
			zap.Error(err),
		)
		http.Error(w, "failed to load changelogs", http.StatusInternalServerError)
		return
	}

	if err := components.ChangeLogs(logsData, limit).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.Stringer("query", parsedAppEnv),
			zap.Int("limit", limit),
			zap.Error(err),
		)
		http.Error(w, "render error", http.StatusInternalServerError)
	}
}

func (s *Server) platformsPageHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Platforms Handler]"
	const page = "/"

	ctx := r.Context()
	cacheKey := requests.GeneratePlatformsCacheKey()
	platforms, err := requests.GetPlatforms(
		ctx,
		s.cache,
		&s.SF,
		s.dbRO,
		cacheKey,
	)
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err), zap.String("path", r.URL.Path))
		redirectHX(w, r, utils.URL(page))
		return
	}

	if err := components.Platforms(platforms).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err), zap.String("path", r.URL.Path))
		redirectHX(w, r, utils.URL(page))
	}
}

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Health Handler]"
	ctx := r.Context()

	jsonResp, err := json.Marshal(s.dbRO.Health())
	if err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write(jsonResp); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.Error(err),
		)
	}
}

func (s *Server) versionHandler(w http.ResponseWriter, r *http.Request) {
	ver := conf.GitTagProd
	if conf.Conf().IsLocal() {
		ver = conf.GitTagDev
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(ver))
}

func (s *Server) headerTextsHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Header Texts Handler]"
	cfg := conf.Conf()
	ctx := r.Context()

	logInLabel := "Log In"

	customerIDStr := s.sessionManager.GetString(ctx, SessionCustomerID)
	if customerIDStr != "" {
		profile, err := s.services.customer.BuildProfile(ctx, customerIDStr)
		if err != nil {
			logs.Log().Warn(logtag, zap.Error(err))
		} else {
			logInLabel = "Hi, " + profile.FirstName
		}
	}

	phoneDisplay := utils.DisplayMobileNo(cfg.Settings.MobileNo)
	texts := []models.HeaderRowText{
		{
			Label: phoneDisplay,
			URL:   utils.TelURI(cfg.Settings.MobileNo),
		},
		{
			Label: "Viber Chat",
			URL:   constants.ViberURIPrefix + cfg.Settings.MobileNo,
		},
		{
			Label: "E-Mail Us",
			URL:   "mailto:" + cfg.Settings.EMail,
		},
		{
			Label: logInLabel,
			URL:   utils.URL("/customer"),
		},
	}

	if err := compheader.HeaderRow1Texts(texts).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (s *Server) footerTextsHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Footer Texts Handler]"
	cfg := conf.Conf()
	phoneDisplay := utils.DisplayMobileNo(cfg.Settings.MobileNo)

	texts := []models.FooterRowText{
		{
			Label: "Home",
			URL:   utils.URL("/"),
		},
		{
			Label:    "About Us",
			URL:      utils.URL("#about-us"),
			Hideable: true,
		},
		{
			Label:    "Services",
			URL:      utils.URL("#services"),
			Hideable: true,
		},
		{
			Label:    "Physical Store",
			URL:      utils.URL("#store"),
			Hideable: true,
		},
		{
			Label:    "Partners",
			URL:      utils.URL("#partners"),
			Hideable: true,
		},
		{
			Label:    phoneDisplay,
			URL:      utils.TelURI(cfg.Settings.MobileNo),
			Hideable: true,
		},
		{
			Label:    "Viber Chat",
			URL:      constants.ViberURIPrefix + cfg.Settings.MobileNo,
			Hideable: true,
		},
		{
			Label: "E-Mail Us",
			URL:   "mailto:" + cfg.Settings.EMail,
		},
		{
			Label: "Other Platforms",
			URL:   utils.URL("/platforms"),
		},
	}

	ctx := r.Context()
	if err := compfooter.FooterRow1Texts(texts).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (s *Server) storeHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Store Handler]"
	ctx := r.Context()
	cfg := conf.Conf()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err := compshop.StoreDetails(
		cfg.Settings.Address,
		cfg.Settings.URLGMap,
		cfg.Settings.URLWaze,
	).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
	}
}

func (s *Server) mobileContactHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Mobile Contact Handler]"
	ctx := r.Context()
	cfg := conf.Conf()
	phoneDisplay := utils.DisplayMobileNo(cfg.Settings.MobileNo)
	viberURI := constants.ViberURIPrefix + cfg.Settings.MobileNo

	if err := compcommon.MobileContactFAB(
		phoneDisplay,
		utils.TelURI(cfg.Settings.MobileNo),
		viberURI,
	).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) mobileHeaderContactHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Mobile Header Contact Handler]"
	ctx := r.Context()
	cfg := conf.Conf()
	phoneDisplay := utils.DisplayMobileNo(cfg.Settings.MobileNo)
	viberURI := constants.ViberURIPrefix + cfg.Settings.MobileNo

	if err := compheader.HeaderMobileContactStrip(
		phoneDisplay,
		utils.TelURI(cfg.Settings.MobileNo),
		viberURI,
	).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) returnPoliciesRedirectHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, utils.URL("/return"), http.StatusMovedPermanently)
}

func (s *Server) complianceRedirectHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, utils.URL("/"), http.StatusMovedPermanently)
}

func (s *Server) searchHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Search Handler]"
	ctx := r.Context()

	var f forms.SearchForm
	if err := httputil.BindPostForm(r, &f); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	searchQuery := cmp.Or(f.Search, f.SearchMobile)

	products, err := s.dbRO.GetQueries().GetProductsBySearchQuery(
		ctx,
		queries.GetProductsBySearchQueryParams{
			Name:  searchQuery,
			Limit: constants.MaxSearchShowResults,
		},
	)
	if err != nil || len(products) == 0 {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("query", searchQuery),
			zap.Error(err),
		)
		return
	}

	logs.LogCtx(ctx).Info(
		logtag,
		zap.Int("count", len(products)),
		zap.Int("limit", constants.MaxSearchShowResults),
		zap.String("query", searchQuery),
	)

	productResults := make([]models.SearchResultProduct, 0, len(products))
	for i := range products {
		if strings.HasSuffix(products[i].ThumbnailPath, constants.EmptyImageFilename) {
			continue
		}
		productResults = append(productResults, models.ToSearchResultProduct(s.encoder, s.GetCDNURL, products[i]))
	}

	for _, product := range productResults {
		if err := compsearch.SearchResultProductCard(product).Render(ctx, w); err != nil {
			logs.LogCtx(ctx).Error(
				logtag,
				zap.Error(err),
			)
			return
		}
	}

	if err := compsearch.SearchMore(searchQuery).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.Error(err),
		)
		return
	}
}

func (s *Server) checkoutsHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Checkouts Handler]"
	ctx := r.Context()

	if err := r.ParseForm(); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	switch s.paymentGateway.GatewayEnum() {
	case payments.PAYMENT_GATEWAY_PAYMONGO:
		// if err := s.paymentGateway.CheckoutPaymentHandler(w, r); err != nil {
		// 	logs.LogCtx(ctx).Error("[PayMongo] Checkouts handler", zap.Error(err))
		// 	http.Error(w, err.Error(), http.StatusInternalServerError)
		// 	return
		// }
	default:
		err := errs.ErrServerUnimplementedGateway
		logs.LogCtx(ctx).Error(
			err.Error(),
			zap.String("gateway", s.paymentGateway.GatewayEnum().String()),
		)
		http.Error(w, err.Error(), http.StatusNotImplemented)
		return
	}
}

func (s *Server) metricsEventHandler(w http.ResponseWriter, r *http.Request) {
	var q forms.MetricsEventQuery
	if err := httputil.BindQuery(r, &q); err != nil {
		http.Error(w, "missing event", http.StatusBadRequest)
		return
	}
	event := q.Event
	if !metrics.IsAllowedClientEvent(event) {
		http.Error(w, "unknown event", http.StatusBadRequest)
		return
	}

	value := metrics.SanitizeClientEventValue(event, q.Value)

	logs.Log().Info(
		"Got client event",
		zap.String("event", event),
		zap.String("value", value),
	)

	metrics.ClientEvent.ClientEventHit(event, value)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) maintenancePageHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Maintenance Page Handler]"
	ctx := r.Context()

	if err := components.MaintenancePage().Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("path", r.URL.Path),
			zap.String("method", r.Method),
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (s *Server) notPageHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Not Page Handler]"
	ctx := r.Context()

	w.WriteHeader(http.StatusNotFound)
	if err := components.NotPage().Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("path", r.URL.Path),
			zap.String("method", r.Method),
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (s *Server) termsHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Terms Handler]"
	ctx := r.Context()
	if err := components.TermsPage().Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.String("path", r.URL.Path), zap.Error(err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (s *Server) privacyHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Privacy Handler]"
	ctx := r.Context()
	if err := components.PrivacyPage().Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.String("path", r.URL.Path), zap.Error(err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (s *Server) returnPolicyHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Return Policy Handler]"
	ctx := r.Context()
	cfg := conf.Conf()
	if err := components.ReturnPolicyPage(
		cfg.Settings.EMail,
		cfg.Settings.URLFacebook,
		constants.ViberURIPrefix+cfg.Settings.MobileNo,
	).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.String("path", r.URL.Path), zap.Error(err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (s *Server) techHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Tech Handler]"
	ctx := r.Context()
	if err := components.TechPage().Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.String("path", r.URL.Path), zap.Error(err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
