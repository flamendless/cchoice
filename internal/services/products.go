package services

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"cchoice/cmd/web/models"
	"cchoice/internal/constants"
	"cchoice/internal/database"
	"cchoice/internal/database/queries"
	"cchoice/internal/encode"
	"cchoice/internal/enums"
	"cchoice/internal/errs"
	"cchoice/internal/logs"
	"cchoice/internal/seo"
	"cchoice/internal/utils"

	"go.uber.org/zap"
)

type ProductService struct {
	dbRO             database.IService
	dbRW             database.IService
	encoder          encode.IEncode
	getCDNURL        models.CDNURLFunc
	productInventory *ProductInventoryService
	staffLog         *StaffLogsService
}

func NewProductService(
	encoder encode.IEncode,
	dbRO database.IService,
	dbRW database.IService,
	cdnURLFunc models.CDNURLFunc,
	productInventory *ProductInventoryService,
	staffLog *StaffLogsService,
) *ProductService {
	if productInventory == nil {
		panic("ProductInventoryService is required")
	}
	if staffLog == nil {
		panic("StaffLogsService is required")
	}
	return &ProductService{
		dbRO:             dbRO,
		dbRW:             dbRW,
		encoder:          encoder,
		getCDNURL:        cdnURLFunc,
		productInventory: productInventory,
		staffLog:         staffLog,
	}
}

func (s *ProductService) logProductAction(ctx context.Context, staffID, action, result string) {
	if err := s.staffLog.CreateLog(ctx, staffID, action, constants.ModuleProducts, result, nil); err != nil {
		logs.Log().Warn("[ProductService] staff log", zap.Error(err))
	}
}

func (s *ProductService) Create(
	ctx context.Context,
	staffID string,
	input CreateProductInput,
) (*queries.TblProduct, error) {
	result := "success"
	defer func() {
		s.logProductAction(ctx, staffID, constants.ActionCreate, result)
	}()

	staffDBID := s.encoder.Decode(staffID)
	if staffDBID == encode.INVALID {
		result = errs.ErrDecode.Error()
		return nil, errs.ErrDecode
	}

	brandID := s.encoder.Decode(input.BrandID)
	if brandID == encode.INVALID {
		result = errs.ErrDecode.Error()
		return nil, errs.ErrDecode
	}

	brand, err := s.dbRO.GetQueries().GetBrandsByID(ctx, brandID)
	if err != nil {
		result = err.Error()
		return nil, err
	}

	categoryRow, err := s.dbRO.GetQueries().GetProductCategoryByCategoryAndSubcategory(ctx, queries.GetProductCategoryByCategoryAndSubcategoryParams{
		Category:    sql.NullString{String: input.Category, Valid: true},
		Subcategory: sql.NullString{String: input.Subcategory, Valid: true},
	})
	if err != nil {
		result = err.Error()
		return nil, err
	}

	weightVal, weightErr := strconv.ParseFloat(input.Specs.Weight, 64)
	weightUnit := strings.TrimSpace(input.Specs.WeightUnit)
	specs, err := s.dbRW.GetQueries().CreateProductSpecs(ctx, queries.CreateProductSpecsParams{
		Colours:       sql.NullString{String: input.Specs.Colours, Valid: true},
		Sizes:         sql.NullString{String: input.Specs.Sizes, Valid: true},
		Segmentation:  sql.NullString{String: input.Specs.Segmentation, Valid: true},
		PartNumber:    sql.NullString{String: input.Specs.PartNumber, Valid: true},
		Power:         sql.NullString{String: input.Specs.Power, Valid: true},
		Capacity:      sql.NullString{String: input.Specs.Capacity, Valid: true},
		ScopeOfSupply: sql.NullString{String: input.Specs.ScopeOfSupply, Valid: true},
		Weight:        sql.NullFloat64{Float64: weightVal, Valid: weightErr == nil},
		WeightUnit:    sql.NullString{String: weightUnit, Valid: weightUnit != ""},
	})
	if err != nil {
		result = err.Error()
		return nil, err
	}

	product, err := s.dbRW.GetQueries().CreateProducts(ctx, queries.CreateProductsParams{
		Serial:                      input.Serial,
		Name:                        input.Name,
		Description:                 sql.NullString{String: input.Description, Valid: true},
		BrandID:                     brandID,
		Status:                      enums.PRODUCT_STATUS_DRAFT.String(),
		ProductSpecsID:              sql.NullInt64{Int64: specs.ID, Valid: true},
		UnitPriceWithoutVat:         input.UnitPriceWithoutVat * 100,
		UnitPriceWithVat:            input.UnitPriceWithVat * 100,
		UnitPriceWithoutVatCurrency: constants.PHP,
		UnitPriceWithVatCurrency:    constants.PHP,
		Slug: sql.NullString{
			Valid: true,
			String: utils.ProductSlug(
				brand.Name,
				categoryRow.Category.String,
				categoryRow.Subcategory.String,
				input.Serial,
				input.Specs.Power,
			),
		},
	})
	if err != nil {
		result = err.Error()
		return nil, err
	}

	if _, err = s.dbRW.GetQueries().CreateProductsCategories(ctx, queries.CreateProductsCategoriesParams{
		ProductID:  product.ID,
		CategoryID: categoryRow.ID,
	}); err != nil {
		result = err.Error()
		return nil, err
	}

	if _, err := s.productInventory.Create(
		ctx,
		staffID,
		s.encoder.Encode(product.ID),
		input.Stocks,
		input.StocksIn,
	); err != nil {
		result = err.Error()
		return nil, err
	}

	if input.SalePriceWithVat > 0 {
		if err := s.syncProductSale(
			ctx,
			product.ID,
			input.UnitPriceWithVat,
			input.SalePriceWithoutVat,
			input.SalePriceWithVat,
			input.SaleStartDate,
			input.SaleEndDate,
		); err != nil {
			result = err.Error()
			return nil, err
		}
	}

	if input.ImagePath != "" {
		//TODO: images are not yet available by this time. This should be in the thumbnail job/service
		cdnURL := s.getCDNURL(input.ImagePath)
		cdnURLThumbnail := s.getCDNURL(constants.ToPath1280(input.ImagePath))
		if _, err = s.dbRW.GetQueries().CreateProductImage(ctx, queries.CreateProductImageParams{
			ProductID:       product.ID,
			Path:            input.ImagePath,
			Thumbnail:       sql.NullString{String: input.ImagePath, Valid: true},
			CdnUrl:          sql.NullString{String: cdnURL, Valid: cdnURL != ""},
			CdnUrlThumbnail: sql.NullString{String: cdnURLThumbnail, Valid: cdnURLThumbnail != ""},
		}); err != nil {
			result = err.Error()
			return nil, err
		}
	}

	if err := s.SyncExternalPlatformLinks(ctx, product.ID, input.ExternalLinks); err != nil {
		result = err.Error()
		return nil, err
	}

	result = fmt.Sprintf("success. ID '%s'", s.encoder.Encode(product.ID))
	return &product, nil
}

func (s *ProductService) ValidateSerial(ctx context.Context, serial string) (bool, error) {
	_, err := s.dbRO.GetQueries().ValidateUniqueSerial(ctx, serial)
	if err != nil {
		return true, nil
	}
	return false, nil
}

func (s *ProductService) GetBySerial(ctx context.Context, serial string) (queries.GetProductsBySerialRow, error) {
	return s.dbRO.GetQueries().GetProductsBySerial(ctx, serial)
}

func (s *ProductService) ResolveBrandIDByName(ctx context.Context, brandName string) (string, error) {
	brandName = strings.TrimSpace(brandName)
	if brandName == "" {
		return "", errs.ErrProductBrandRequired
	}

	brandID, err := s.dbRO.GetQueries().GetBrandsIDByName(ctx, brandName)
	if err != nil {
		return "", err
	}

	return s.encoder.Encode(brandID), nil
}

func (s *ProductService) EncodeID(id int64) string {
	return s.encoder.Encode(id)
}

func (s *ProductService) UpdateStatus(ctx context.Context, staffID string, productID string, status enums.ProductStatus) error {
	result := "success"
	defer func() {
		s.logProductAction(ctx, staffID, constants.ActionUpdateStatus, result)
	}()

	decodedProductID := s.encoder.Decode(productID)
	if decodedProductID == encode.INVALID {
		result = errs.ErrDecode.Error()
		return errs.ErrDecode
	}

	if err := s.dbRW.GetQueries().UpdateProductsStatus(ctx, queries.UpdateProductsStatusParams{
		Status: status.String(),
		ID:     decodedProductID,
	}); err != nil {
		result = err.Error()
		return err
	}

	result = fmt.Sprintf("success. ID '%s'", productID)
	return nil
}

func (s *ProductService) Delete(ctx context.Context, staffID string, productID string) error {
	result := "success"
	defer func() {
		s.logProductAction(ctx, staffID, constants.ActionDelete, result)
	}()

	decodedProductID := s.encoder.Decode(productID)
	if decodedProductID == encode.INVALID {
		result = errs.ErrDecode.Error()
		return errs.ErrDecode
	}

	if err := s.dbRW.GetQueries().SoftDeleteProduct(ctx, decodedProductID); err != nil {
		result = err.Error()
		return err
	}

	result = fmt.Sprintf("success. ID '%s'", productID)
	return nil
}

func (s *ProductService) GetForListingAdmin(
	ctx context.Context,
	searchSerial string,
	searchBrand string,
	status enums.ProductStatus,
) ([]models.AdminProductListItem, error) {
	products, err := s.dbRO.GetQueries().AdminGetProductsForListing(ctx, s.listingAdminFilterParams(searchSerial, searchBrand, status))
	if err != nil {
		return nil, err
	}

	return s.mapAdminProductListItems(products), nil
}

func (s *ProductService) GetForListingAdminPaginated(
	ctx context.Context,
	searchSerial string,
	searchBrand string,
	status enums.ProductStatus,
	page, perPage int,
) ([]models.AdminProductListItem, int64, int, error) {
	filterParams := s.listingAdminFilterParams(searchSerial, searchBrand, status)

	totalCount, err := s.dbRO.GetQueries().AdminCountProductsForListing(ctx, queries.AdminCountProductsForListingParams(filterParams))
	if err != nil {
		return nil, 0, 0, err
	}

	page = models.ClampPage(page, totalCount, perPage)
	offset := int64((page - 1) * perPage)

	products, err := s.dbRO.GetQueries().AdminGetProductsForListingPaginated(ctx, queries.AdminGetProductsForListingPaginatedParams{
		SearchSerial: filterParams.SearchSerial,
		SearchBrand:  filterParams.SearchBrand,
		Status:       filterParams.Status,
		Limit:        int64(perPage),
		Offset:       offset,
	})
	if err != nil {
		return nil, 0, 0, err
	}

	return s.mapAdminProductListItemsPaginated(products), totalCount, page, nil
}

func (s *ProductService) listingAdminFilterParams(
	searchSerial string,
	searchBrand string,
	status enums.ProductStatus,
) queries.AdminGetProductsForListingParams {
	return queries.AdminGetProductsForListingParams{
		SearchSerial: sql.NullString{String: searchSerial, Valid: searchSerial != ""},
		SearchBrand:  sql.NullString{String: searchBrand, Valid: searchBrand != ""},
		Status:       sql.NullString{String: status.String(), Valid: status != enums.PRODUCT_STATUS_UNDEFINED},
	}
}

func (s *ProductService) mapAdminProductListItems(products []queries.AdminGetProductsForListingRow) []models.AdminProductListItem {
	productList := make([]models.AdminProductListItem, 0, len(products))
	for _, p := range products {
		productList = append(productList, s.mapAdminProductListItem(
			p.ID, p.Name, p.Serial, p.Slug, p.Description, p.BrandName, p.Status,
			p.UnitPriceWithVat, p.UnitPriceWithVatCurrency, p.CreatedAt, p.UpdatedAt,
			p.ThumbnailPath, p.CdnUrl, p.CdnUrlThumbnail, p.Category, p.Subcategory,
			p.SalePriceWithVat, p.SalePriceWithVatCurrency,
			p.Colours, p.Sizes, p.Segmentation, p.PartNumber, p.Power, p.Capacity, p.ScopeOfSupply,
			p.Weight, p.WeightUnit,
		))
	}
	return productList
}

func (s *ProductService) mapAdminProductListItemsPaginated(products []queries.AdminGetProductsForListingPaginatedRow) []models.AdminProductListItem {
	productList := make([]models.AdminProductListItem, 0, len(products))
	for _, p := range products {
		productList = append(productList, s.mapAdminProductListItem(
			p.ID, p.Name, p.Serial, p.Slug, p.Description, p.BrandName, p.Status,
			p.UnitPriceWithVat, p.UnitPriceWithVatCurrency, p.CreatedAt, p.UpdatedAt,
			p.ThumbnailPath, p.CdnUrl, p.CdnUrlThumbnail, p.Category, p.Subcategory,
			p.SalePriceWithVat, p.SalePriceWithVatCurrency,
			p.Colours, p.Sizes, p.Segmentation, p.PartNumber, p.Power, p.Capacity, p.ScopeOfSupply,
			p.Weight, p.WeightUnit,
		))
	}
	return productList
}

func (s *ProductService) mapAdminProductListItem(
	id int64,
	name, serial string,
	slug, description sql.NullString,
	brandName, status string,
	unitPriceWithVat int64,
	unitPriceWithVatCurrency string,
	createdAt, updatedAt time.Time,
	thumbnailPath string,
	cdnUrl, cdnUrlThumbnail sql.NullString,
	category, subcategory string,
	salePriceWithVat sql.NullInt64,
	salePriceWithVatCurrency sql.NullString,
	colours, sizes, segmentation, partNumber, power, capacity, scopeOfSupply string,
	weight float64,
	weightUnit string,
) models.AdminProductListItem {
	price := utils.NewMoney(unitPriceWithVat, unitPriceWithVatCurrency)

	salePrice := ""
	if salePriceWithVat.Valid {
		currency := salePriceWithVatCurrency.String
		if currency == "" {
			currency = unitPriceWithVatCurrency
		}
		salePrice = utils.NewMoney(salePriceWithVat.Int64, currency).Display()
	}

	cdnURL := cdnUrl.String
	if cdnURL == "" {
		cdnURL = s.getCDNURL(thumbnailPath)
	}
	cdnURL1280 := cdnUrlThumbnail.String
	if cdnURL1280 == "" {
		cdnURL1280 = s.getCDNURL(constants.ToPath1280(thumbnailPath))
	}

	return models.AdminProductListItem{
		ID:            s.encoder.Encode(id),
		Name:          name,
		Serial:        serial,
		Slug:          slug.String,
		Description:   description.String,
		Brand:         brandName,
		Price:         price.Display(),
		SalePrice:     salePrice,
		Category:      category,
		Subcategory:   subcategory,
		Status:        enums.ParseProductStatusToEnum(status),
		ThumbnailPath: thumbnailPath,
		CDNURL:        cdnURL,
		CDNURL1280:    cdnURL1280,
		CreatedAt:     utils.FormatTimePH(createdAt),
		UpdatedAt:     utils.FormatTimePH(updatedAt),
		Colours:       colours,
		Sizes:         sizes,
		Segmentation:  segmentation,
		PartNumber:    partNumber,
		Power:         power,
		Capacity:      capacity,
		ScopeOfSupply: scopeOfSupply,
		Weight:        utils.ToWeightDisplay(weight, weightUnit),
		WeightUnit:    weightUnit,
	}
}

func (s *ProductService) GetForExportAdmin(
	ctx context.Context,
	brand string,
	status enums.ProductStatus,
	sortColumn enums.ProductExportSortColumn,
	sortDirection enums.ProductExportSortDirection,
) ([]ProductExportRow, error) {
	products, err := s.dbRO.GetQueries().AdminGetProductsForExport(ctx, queries.AdminGetProductsForExportParams{
		SearchBrand: sql.NullString{String: brand, Valid: brand != ""},
		Status:      sql.NullString{String: status.String(), Valid: status != enums.PRODUCT_STATUS_UNDEFINED},
	})
	if err != nil {
		return nil, err
	}

	productIDs := make([]int64, 0, len(products))
	for _, p := range products {
		productIDs = append(productIDs, p.ID)
	}

	linksByProduct := make(map[int64]map[string]string)
	if len(productIDs) > 0 {
		links, linksErr := s.dbRO.GetQueries().GetProductExternalPlatformLinksByProductIDs(ctx, productIDs)
		if linksErr != nil {
			return nil, linksErr
		}
		for _, link := range links {
			if linksByProduct[link.ProductID] == nil {
				linksByProduct[link.ProductID] = make(map[string]string)
			}
			linksByProduct[link.ProductID][link.Platform] = link.Url
		}
	}

	rows := make([]ProductExportRow, 0, len(products))
	for _, p := range products {
		imageURL := p.CdnUrl.String
		if imageURL == "" && p.ImagePath != "" {
			imageURL = s.getCDNURL(p.ImagePath)
		}
		if imageURL == "" {
			imageURL = p.ImagePath
		}

		thumbnailURL := p.CdnUrlThumbnail.String
		if thumbnailURL == "" && p.ThumbnailPath != "" {
			thumbnailURL = s.getCDNURL(constants.ToPath1280(p.ThumbnailPath))
		}
		if thumbnailURL == "" {
			thumbnailURL = p.ThumbnailPath
		}

		unitPrice := utils.NewMoney(p.UnitPriceWithVat, p.UnitPriceWithVatCurrency).Display()

		salePrice := ""
		if p.SalePriceWithVat.Valid {
			currency := p.SalePriceWithVatCurrency.String
			if currency == "" {
				currency = p.UnitPriceWithVatCurrency
			}
			salePrice = utils.NewMoney(p.SalePriceWithVat.Int64, currency).Display()
		}

		saleStartDate := ""
		if p.SaleStartsAt.Valid {
			saleStartDate = utils.FormatTimePH(p.SaleStartsAt.Time)
		}
		saleEndDate := ""
		if p.SaleEndsAt.Valid {
			saleEndDate = utils.FormatTimePH(p.SaleEndsAt.Time)
		}

		stocksIn := ""
		stocksQty := ""
		if p.StocksIn.Valid {
			stocksIn = p.StocksIn.String
		}
		if p.Stocks.Valid {
			stocksQty = strconv.FormatInt(p.Stocks.Int64, 10)
		}

		weightStr := ""
		if p.Weight != 0 {
			weightStr = strconv.FormatFloat(p.Weight, 'f', -1, 64)
		}

		platformLinks := linksByProduct[p.ID]
		var lazadaURL, tiktokURL, shopeeURL string
		if platformLinks != nil {
			lazadaURL = platformLinks[enums.EXTERNAL_PLATFORM_LAZADA.String()]
			tiktokURL = platformLinks[enums.EXTERNAL_PLATFORM_TIKTOK.String()]
			shopeeURL = platformLinks[enums.EXTERNAL_PLATFORM_SHOPEE.String()]
		}

		rows = append(rows, ProductExportRow{
			Brand:            p.BrandName,
			Serial:           p.Serial,
			Slug:             p.Slug.String,
			Status:           p.Status,
			Category:         p.Category,
			Subcategory:      p.Subcategory,
			Name:             p.Name,
			UnitPriceWithVat: unitPrice,
			SalePriceWithVat: salePrice,
			SaleStartDate:    saleStartDate,
			SaleEndDate:      saleEndDate,
			Description:      p.Description.String,
			Colours:          p.Colours,
			Sizes:            p.Sizes,
			Segmentation:     p.Segmentation,
			PartNumber:       p.PartNumber,
			Power:            p.Power,
			Capacity:         p.Capacity,
			Weight:           weightStr,
			WeightUnit:       p.WeightUnit,
			ScopeOfSupply:    p.ScopeOfSupply,
			StocksIn:         stocksIn,
			StocksQty:        stocksQty,
			ImageURL:         imageURL,
			ThumbnailURL:     thumbnailURL,
			CreatedAt:        utils.FormatTimePH(p.CreatedAt),
			UpdatedAt:        utils.FormatTimePH(p.UpdatedAt),
			LazadaURL:        lazadaURL,
			TiktokURL:        tiktokURL,
			ShopeeURL:        shopeeURL,
		})
	}

	sortProductExportRows(rows, sortColumn, sortDirection)

	return rows, nil
}

func (s *ProductService) CountForExportAdmin(
	ctx context.Context,
	brand string,
	status enums.ProductStatus,
) (int64, error) {
	count, err := s.dbRO.GetQueries().AdminCountProductsForExport(ctx, queries.AdminCountProductsForExportParams{
		SearchBrand: sql.NullString{String: brand, Valid: brand != ""},
		Status:      sql.NullString{String: status.String(), Valid: status != enums.PRODUCT_STATUS_UNDEFINED},
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (s *ProductService) GetByIDForEdit(ctx context.Context, productID string) (*ProductForEdit, error) {
	decodedProductID := s.encoder.Decode(productID)
	if decodedProductID == encode.INVALID {
		return nil, errs.ErrDecode
	}

	product, err := s.dbRO.GetQueries().GetProductsByID(ctx, decodedProductID)
	if err != nil {
		return nil, err
	}

	inventory, err := s.productInventory.GetByProductID(ctx, productID)
	if err != nil || inventory == nil {
		return nil, cmp.Or(err, errs.ErrDBNil)
	}

	var salePriceWithVat int64
	var saleStartDate, saleEndDate string
	if sale, saleErr := s.dbRO.GetQueries().GetActiveSaleByProductID(ctx, decodedProductID); saleErr == nil {
		salePriceWithVat = sale.SalePriceWithVat
		saleStartDate = sale.StartsAt.Format(constants.DateLayoutISO)
		saleEndDate = sale.EndsAt.Format(constants.DateLayoutISO)
	} else if saleErr != sql.ErrNoRows {
		return nil, saleErr
	}

	externalLinks, err := s.getExternalPlatformLinksForProduct(ctx, decodedProductID)
	if err != nil {
		return nil, err
	}

	return &ProductForEdit{
		ID:                          product.ID,
		Serial:                      product.Serial,
		Name:                        product.Name,
		Description:                 product.Description.String,
		BrandID:                     product.BrandID,
		BrandName:                   product.BrandName,
		Status:                      product.Status,
		Category:                    product.ProductCategory,
		Subcategory:                 product.ProductSubcategory,
		ProductSpecsID:              product.ProductSpecsID.Int64,
		UnitPriceWithoutVat:         product.UnitPriceWithoutVat,
		UnitPriceWithoutVatCurrency: product.UnitPriceWithoutVatCurrency,
		UnitPriceWithVat:            product.UnitPriceWithVat,
		UnitPriceWithVatCurrency:    product.UnitPriceWithVatCurrency,
		SalePriceWithVat:            salePriceWithVat,
		SaleStartDate:               saleStartDate,
		SaleEndDate:                 saleEndDate,
		Specs: ProductSpecsInput{
			Colours:       product.Colours.String,
			Sizes:         product.Sizes.String,
			Segmentation:  product.Segmentation.String,
			PartNumber:    product.PartNumber.String,
			Power:         product.Power.String,
			Capacity:      product.Capacity.String,
			ScopeOfSupply: product.ScopeOfSupply.String,
			Weight:        strconv.FormatFloat(product.Weight.Float64, 'f', -1, 64),
			WeightUnit:    product.WeightUnit.String,
		},
		StocksIn:      inventory.StocksIn,
		Stocks:        inventory.Stocks,
		ExternalLinks: externalLinks,
	}, nil
}

func (s *ProductService) Update(ctx context.Context, staffID string, input UpdateProductInput) error {
	result := "success"
	defer func() {
		s.logProductAction(ctx, staffID, constants.ActionUpdate, result)
	}()

	staffIDDB := s.encoder.Decode(staffID)
	if staffIDDB == encode.INVALID {
		result = errs.ErrDecode.Error()
		return errs.ErrDecode
	}

	productID := s.encoder.Decode(input.ProductID)
	if productID == encode.INVALID {
		result = errs.ErrDecode.Error()
		return errs.ErrDecode
	}

	brandID := s.encoder.Decode(input.BrandID)
	brand, err := s.dbRO.GetQueries().GetBrandsByID(ctx, brandID)
	if err != nil {
		result = err.Error()
		return err
	}

	categoryRow, err := s.dbRO.GetQueries().GetProductCategoryByCategoryAndSubcategory(ctx, queries.GetProductCategoryByCategoryAndSubcategoryParams{
		Category:    sql.NullString{String: input.Category, Valid: true},
		Subcategory: sql.NullString{String: input.Subcategory, Valid: true},
	})
	if err != nil {
		result = err.Error()
		return err
	}

	existingProduct, err := s.dbRO.GetQueries().GetProductsByID(ctx, productID)
	if err != nil {
		result = err.Error()
		return err
	}

	weightVal, weightErr := strconv.ParseFloat(input.Specs.Weight, 64)
	weightUnit := strings.TrimSpace(input.Specs.WeightUnit)
	if err := s.dbRW.GetQueries().UpdateProductSpecs(ctx, queries.UpdateProductSpecsParams{
		ID:            existingProduct.ProductSpecsID.Int64,
		Colours:       sql.NullString{String: input.Specs.Colours, Valid: true},
		Sizes:         sql.NullString{String: input.Specs.Sizes, Valid: true},
		Segmentation:  sql.NullString{String: input.Specs.Segmentation, Valid: true},
		PartNumber:    sql.NullString{String: input.Specs.PartNumber, Valid: true},
		Power:         sql.NullString{String: input.Specs.Power, Valid: true},
		Capacity:      sql.NullString{String: input.Specs.Capacity, Valid: true},
		ScopeOfSupply: sql.NullString{String: input.Specs.ScopeOfSupply, Valid: true},
		Weight:        sql.NullFloat64{Float64: weightVal, Valid: weightErr == nil},
		WeightUnit:    sql.NullString{String: weightUnit, Valid: weightUnit != ""},
	}); err != nil {
		result = err.Error()
		return err
	}

	if _, err := s.dbRW.GetQueries().UpdateProducts(ctx, queries.UpdateProductsParams{
		ID:                          productID,
		Name:                        input.Name,
		Description:                 sql.NullString{String: input.Description, Valid: true},
		BrandID:                     brandID,
		Status:                      input.Status,
		ProductSpecsID:              existingProduct.ProductSpecsID,
		UnitPriceWithoutVat:         input.UnitPriceWithoutVat * 100,
		UnitPriceWithVat:            input.UnitPriceWithVat * 100,
		UnitPriceWithoutVatCurrency: existingProduct.UnitPriceWithoutVatCurrency,
		UnitPriceWithVatCurrency:    existingProduct.UnitPriceWithVatCurrency,
		Slug: sql.NullString{
			Valid: true,
			String: utils.ProductSlug(
				brand.Name,
				categoryRow.Category.String,
				categoryRow.Subcategory.String,
				existingProduct.Serial,
				input.Specs.Power,
			),
		},
	}); err != nil {
		result = err.Error()
		return err
	}

	if err := s.productInventory.SetQty(ctx, staffID, input.ProductID, input.Stocks, input.StocksIn); err != nil {
		result = err.Error()
		return err
	}

	categoryChanged := existingProduct.ProductCategory != input.Category || existingProduct.ProductSubcategory != input.Subcategory
	if categoryChanged {
		if err := s.dbRW.GetQueries().DeleteProductsCategories(ctx, productID); err != nil {
			result = err.Error()
			return err
		}

		if _, err := s.dbRW.GetQueries().CreateProductsCategories(ctx, queries.CreateProductsCategoriesParams{
			ProductID:  productID,
			CategoryID: categoryRow.ID,
		}); err != nil {
			result = err.Error()
			return err
		}
	}

	if input.ImagePath != "" {
		cdnURL := s.getCDNURL(input.ImagePath)
		cdnURLThumbnail := s.getCDNURL(constants.ToPath1280(input.ImagePath))
		if !existingProduct.ProductImageID.Valid || existingProduct.ProductImageID.Int64 == 0 {
			if _, err = s.dbRW.GetQueries().CreateProductImage(ctx, queries.CreateProductImageParams{
				ProductID:       productID,
				Path:            input.ImagePath,
				Thumbnail:       sql.NullString{String: input.ImagePath, Valid: true},
				CdnUrl:          sql.NullString{String: cdnURL, Valid: cdnURL != ""},
				CdnUrlThumbnail: sql.NullString{String: cdnURLThumbnail, Valid: cdnURLThumbnail != ""},
			}); err != nil {
				result = err.Error()
				return err
			}
		} else {
			if err = s.dbRW.GetQueries().UpdateProductImage(ctx, queries.UpdateProductImageParams{
				ID:              existingProduct.ProductImageID.Int64,
				Path:            input.ImagePath,
				Thumbnail:       sql.NullString{String: input.ImagePath, Valid: true},
				CdnUrl:          sql.NullString{String: cdnURL, Valid: cdnURL != ""},
				CdnUrlThumbnail: sql.NullString{String: cdnURLThumbnail, Valid: cdnURLThumbnail != ""},
			}); err != nil {
				result = err.Error()
				return err
			}
		}
	}

	if err := s.syncProductSale(
		ctx,
		productID,
		input.UnitPriceWithVat,
		input.SalePriceWithoutVat,
		input.SalePriceWithVat,
		input.SaleStartDate,
		input.SaleEndDate,
	); err != nil {
		result = err.Error()
		return err
	}

	if err := s.SyncExternalPlatformLinks(ctx, productID, input.ExternalLinks); err != nil {
		result = err.Error()
		return err
	}

	result = fmt.Sprintf("success. ID '%s'", input.ProductID)
	return nil
}

func productSaleDiscountValue(unitPriceWithVatPesos, salePriceWithVatPesos int64) int64 {
	discountValue := unitPriceWithVatPesos*100 - salePriceWithVatPesos*100
	if discountValue < 0 {
		return 0
	}
	return discountValue
}

func (s *ProductService) syncProductSale(
	ctx context.Context,
	productID int64,
	unitPriceWithVat int64,
	salePriceWithoutVat int64,
	salePriceWithVat int64,
	saleStartDate string,
	saleEndDate string,
) error {
	existingSale, err := s.dbRO.GetQueries().GetActiveSaleByProductID(ctx, productID)
	hasActiveSale := err == nil
	if err != nil && err != sql.ErrNoRows {
		return err
	}

	if salePriceWithVat > 0 {
		startsAt, startErr := time.Parse(constants.DateLayoutISO, saleStartDate)
		if startErr != nil {
			return fmt.Errorf("invalid sale start date: %w", startErr)
		}
		endsAt, endErr := time.Parse(constants.DateLayoutISO, saleEndDate)
		if endErr != nil {
			return fmt.Errorf("invalid sale end date: %w", endErr)
		}

		discountValue := productSaleDiscountValue(unitPriceWithVat, salePriceWithVat)
		if hasActiveSale {
			return s.dbRW.GetQueries().UpdateProductSale(ctx, queries.UpdateProductSaleParams{
				SalePriceWithoutVat:         salePriceWithoutVat * 100,
				SalePriceWithVat:            salePriceWithVat * 100,
				SalePriceWithoutVatCurrency: constants.PHP,
				SalePriceWithVatCurrency:    constants.PHP,
				DiscountType:                "fixed",
				DiscountValue:               discountValue,
				StartsAt:                    startsAt,
				EndsAt:                      endsAt,
				ID:                          existingSale.ID,
			})
		}

		_, err := s.dbRW.GetQueries().CreateProductSale(ctx, queries.CreateProductSaleParams{
			ProductID:                   productID,
			SalePriceWithoutVat:         salePriceWithoutVat * 100,
			SalePriceWithVat:            salePriceWithVat * 100,
			SalePriceWithoutVatCurrency: constants.PHP,
			SalePriceWithVatCurrency:    constants.PHP,
			DiscountType:                "fixed",
			DiscountValue:               discountValue,
			StartsAt:                    startsAt,
			EndsAt:                      endsAt,
			IsActive:                    true,
		})
		return err
	}

	if hasActiveSale {
		return s.dbRW.GetQueries().DeactivateProductSalesByProductID(ctx, productID)
	}

	return nil
}

func (s *ProductService) resolveSEOImageURL(cdnURL, cdnURLThumbnail, imagePath, thumbnailPath string) string {
	if cdnURL != "" {
		return cdnURL
	}
	if cdnURLThumbnail != "" {
		return cdnURLThumbnail
	}
	if imagePath != "" {
		if url := s.getCDNURL(imagePath); url != "" {
			return url
		}
	}
	if thumbnailPath != "" {
		return s.getCDNURL(constants.ToPath1280(thumbnailPath))
	}
	return ""
}

func (s *ProductService) GetForPage(ctx context.Context, slug string) (*models.ProductPageData, error) {
	row, err := s.dbRO.GetQueries().GetProductPage(ctx, sql.NullString{Valid: slug != "", String: slug})
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}

	origPrice := utils.NewMoney(row.UnitPriceWithVat, row.UnitPriceWithVatCurrency)
	var salePrice int64
	var saleCurrency string
	if row.IsOnSale == 1 {
		if sp, ok := row.SalePriceWithVat.(int64); ok {
			salePrice = sp
		} else {
			salePrice = row.UnitPriceWithVat
		}
		if sc, ok := row.SalePriceWithVatCurrency.(string); ok {
			saleCurrency = sc
		} else {
			saleCurrency = row.UnitPriceWithVatCurrency
		}
	} else {
		salePrice = row.UnitPriceWithVat
		saleCurrency = row.UnitPriceWithVatCurrency
	}

	discountedPrice := utils.NewMoney(salePrice, saleCurrency)
	_, _, discountPercentage := utils.GetOrigAndDiscounted(
		row.IsOnSale,
		row.UnitPriceWithVat,
		row.UnitPriceWithVatCurrency,
		sql.NullInt64{Int64: salePrice, Valid: row.IsOnSale == 1},
		sql.NullString{String: saleCurrency, Valid: row.IsOnSale == 1},
	)

	cdnURL := row.CdnUrl
	if cdnURL == "" {
		cdnURL = s.getCDNURL(row.ThumbnailPath)
	}
	cdnURL1280 := row.CdnUrlThumbnail
	if cdnURL1280 == "" {
		cdnURL1280 = s.getCDNURL(constants.ToPath1280(row.ThumbnailPath))
	}

	colours := strings.Split(row.Colours, ",")
	sizes := strings.Split(row.Sizes, ",")

	specs := []models.ProductSpec{
		models.ProductSpec{Label: "Segmentation", Value: row.Segmentation},
		models.ProductSpec{Label: "Part Number", Value: row.PartNumber},
		models.ProductSpec{Label: "Power", Value: row.Power},
		models.ProductSpec{Label: "Capacity", Value: row.Capacity},
		models.ProductSpec{Label: "Scope of Supply", Value: row.ScopeOfSupply},
		models.ProductSpec{Label: "Weight", Value: utils.ToWeightDisplay(row.Weight, row.WeightUnit)},
	}

	priceAmount, priceCurrency := utils.SchemaPrice(salePrice, saleCurrency)
	productSlug := slug
	if row.Slug.Valid && row.Slug.String != "" {
		productSlug = row.Slug.String
	}
	meta := s.GenerateMeta(&row, productSlug, s.resolveSEOImageURL(cdnURL, cdnURL1280, row.ImagePath, row.ThumbnailPath), priceAmount, priceCurrency)

	externalLinks, err := s.buildProductExternalPlatformLinks(ctx, row.ID)
	if err != nil {
		return nil, err
	}

	return &models.ProductPageData{
		Meta:                       meta,
		Slug:                       productSlug,
		ProductID:                  s.encoder.Encode(row.ID),
		Serial:                     row.Serial,
		Name:                       row.Name,
		Description:                row.Description.String,
		BrandID:                    s.encoder.Encode(row.BrandID),
		BrandSlug:                  resolveProductBrandSlug(row.BrandSlug, row.BrandName),
		BrandName:                  row.BrandName,
		BrandThumbnail:             row.BrandThumbnailUrl.String,
		ProductCategory:            row.ProductCategory,
		ProductSubcategory:         row.ProductSubcategory,
		ImagePath:                  row.ImagePath,
		ThumbnailPath:              row.ThumbnailPath,
		CDNURL:                     cdnURL,
		CDNURL1280:                 cdnURL1280,
		UnitPriceWithoutVat:        row.UnitPriceWithoutVat,
		UnitPriceWithVat:           row.UnitPriceWithVat,
		UnitPriceWithoutVatDisplay: origPrice.Display(),
		PriceDisplay:               discountedPrice.Display(),
		OrigPriceDisplay:           origPrice.Display(),
		DiscountPercentage:         discountPercentage,
		IsOnSale:                   row.IsOnSale == 1,
		Colours:                    colours,
		Sizes:                      sizes,
		Specs:                      specs,
		ExternalLinks:              externalLinks,
	}, nil
}

func (s *ProductService) GenerateMeta(
	product *queries.GetProductPageRow,
	slug string,
	imageURL string,
	priceAmount string,
	priceCurrency string,
) models.ProductsMeta {
	meta := seo.GenerateProductMeta(
		seo.Product{
			BrandName:          product.BrandName,
			BrandSlug:          resolveProductBrandSlug(product.BrandSlug, product.BrandName),
			Name:               product.Name,
			Serial:             product.Serial,
			Description:        product.Description.String,
			ProductCategory:    product.ProductCategory,
			ProductSubcategory: product.ProductSubcategory,
			Power:              product.Power,
			OnSale:             product.IsOnSale == 1,
		},
		utils.SiteURL("/product/"+slug),
		utils.SiteURL("/"),
		imageURL,
		priceAmount,
		priceCurrency,
	)

	return models.ProductsMeta{
		Title:          meta.Title,
		Content:        meta.Description,
		CanonicalURL:   meta.CanonicalURL,
		OGImage:        meta.OGImage,
		OGType:         meta.OGType,
		Robots:         meta.Robots,
		Keywords:       meta.Keywords,
		TwitterCard:    meta.TwitterCard,
		PriceAmount:    meta.PriceAmount,
		PriceCurrency:  meta.PriceCurrency,
		StructuredData: meta.StructuredData,
	}
}

func (s *ProductService) ListActiveProductSlugs(ctx context.Context) ([]queries.ListActiveProductSlugsRow, error) {
	return s.dbRO.GetQueries().ListActiveProductSlugs(ctx)
}

func (s *ProductService) ListForQuotations(ctx context.Context) ([]queries.ListProductsForQuotationsRow, error) {
	products, err := s.dbRO.GetQueries().ListProductsForQuotations(ctx) // TODO: paginations
	if err != nil {
		return nil, err
	}
	return products, nil
}

func (s *ProductService) GetAllCategoryNames(ctx context.Context) ([]string, error) {
	categories, err := s.dbRO.GetQueries().GetAllCategoryNames(ctx)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(categories))
	for _, c := range categories {
		if c.Valid {
			names = append(names, c.String)
		}
	}
	return names, nil
}

func (s *ProductService) GetAllSubcategoryNames(ctx context.Context) ([]string, error) {
	subcategories, err := s.dbRO.GetQueries().GetAllSubcategoryNames(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get all subcategory names: %w", err)
	}
	names := make([]string, 0, len(subcategories))
	for _, s := range subcategories {
		if s.Valid {
			names = append(names, s.String)
		}
	}
	return names, nil
}

func resolveProductBrandSlug(brandSlug sql.NullString, brandName string) string {
	if brandSlug.Valid && brandSlug.String != "" {
		return brandSlug.String
	}
	return utils.BrandSlug(brandName)
}

func (s *ProductService) ID() string {
	return "Product"
}

func (s *ProductService) Log() {
	logs.Log().Info("[ProductService] Loaded")
}

var _ IService = (*ProductService)(nil)
