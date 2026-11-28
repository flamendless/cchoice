package server

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"

	compcart "cchoice/cmd/web/components/cart"
	compcommon "cchoice/cmd/web/components/common"
	comppayment "cchoice/cmd/web/components/payment"
	"cchoice/cmd/web/models"
	"cchoice/internal/cart"
	"cchoice/internal/constants"
	"cchoice/internal/database/queries"
	"cchoice/internal/encode"
	"cchoice/internal/enums"
	"cchoice/internal/errs"
	"cchoice/internal/httputil"
	"cchoice/internal/images"
	"cchoice/internal/logs"
	"cchoice/internal/metrics"
	"cchoice/internal/orders"
	"cchoice/internal/payments"
	"cchoice/internal/server/forms"
	"cchoice/internal/shipping"
	"cchoice/internal/storage"
	"cchoice/internal/utils"

	"github.com/Rhymond/go-money"
	"github.com/a-h/templ"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

func AddCartsHandlers(s *Server, r chi.Router) {
	r.Get("/cart", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, utils.URL("/carts"), http.StatusMovedPermanently)
	})
	r.Get("/carts", s.cartsPageHandler)
	r.Get("/carts/summary", s.getCartSummaryHandler)
	r.Get("/carts/lines", s.cartLinesHandler)
	r.Get("/carts/lines/count", s.getCartLinesCountHandler)
	r.Post("/carts/lines", s.addProductToCartHandler)
	r.Delete("/carts/lines/{checkoutline_id}", s.removeProductFromCartHandler)
	r.Patch("/carts/lines/{checkoutline_id}", s.updateCartLinesQtyHandler)
	r.Patch("/carts/lines/{checkoutline_id}/toggle", s.toggleCartLineCheckboxHandler)
	r.Get("/carts/payment-methods", s.cartsPaymentMethodsHandler)
	r.Post("/carts/finalize", s.cartsFinalizeHandler)
}

type cartSummaryData struct {
	Subtotal          string
	TotalDiscount     string
	ShowTotalDiscount bool
	TotalWeight       string
	DeliveryFee       string
	DeliveryFeeHint   bool
	Total             string
	DeliveryETA       string
	DeliveryETAHint   bool
}

func (s *Server) getCartShippingPrefill(ctx context.Context) models.CartShippingPrefill {
	customerIDStr := s.sessionManager.GetString(ctx, SessionCustomerID)
	if customerIDStr == "" {
		return models.CartShippingPrefill{}
	}

	if s.encoder.Decode(customerIDStr) == encode.INVALID {
		return models.CartShippingPrefill{}
	}

	prefill, err := s.services.customer.GetCartShippingPrefill(ctx, customerIDStr)
	if err != nil {
		logs.LogCtx(ctx).Warn(
			"[Cart Shipping Prefill]",
			zap.String("customer_id", customerIDStr),
			zap.Error(err),
		)
		return models.CartShippingPrefill{}
	}

	return prefill
}

func (s *Server) getSessionCustomerID(ctx context.Context) sql.NullInt64 {
	customerIDStr := s.sessionManager.GetString(ctx, SessionCustomerID)
	if customerIDStr == "" {
		return sql.NullInt64{}
	}

	decodedID := s.encoder.Decode(customerIDStr)
	if decodedID == encode.INVALID {
		return sql.NullInt64{}
	}

	return sql.NullInt64{Int64: decodedID, Valid: true}
}

func (s *Server) calculateCartSummary(ctx context.Context) (cartSummaryData, error) {
	token := s.sessionManager.Token(ctx)
	checkedItems := GetCheckedItems(ctx, s.sessionManager)

	var checkoutLines []queries.GetCheckoutLinesByCheckoutIDRow
	var err error

	if len(checkedItems) > 0 {
		checkoutLines, err = cart.GetCheckedCheckoutLines(ctx, s.dbRO, token, checkedItems, s.encoder)
	} else {
		checkoutLines = []queries.GetCheckoutLinesByCheckoutIDRow{}
	}

	if err != nil {
		return cartSummaryData{}, err
	}

	var subtotal = utils.NewMoney(0, constants.PHP)
	deliveryFee := utils.NewMoney(0, constants.PHP)
	totalDiscounts := utils.NewMoney(0, constants.PHP)

	if quotation, ok := s.sessionManager.Get(ctx, skShippingQuotation).(*shipping.ShippingQuotation); ok && quotation != nil {
		deliveryFee = utils.NewMoney(int64(quotation.Fee*100), quotation.Currency)
	}

	for _, checkoutLine := range checkoutLines {
		origPrice, discountedPrice, _ := utils.GetOrigAndDiscounted(
			checkoutLine.IsOnSale,
			checkoutLine.UnitPriceWithVat,
			checkoutLine.UnitPriceWithVatCurrency,
			checkoutLine.SalePriceWithVat,
			checkoutLine.SalePriceWithVatCurrency,
		)

		if diff, err := origPrice.Subtract(discountedPrice); err == nil && diff.IsPositive() {
			if lineDiscount, err := diff.Multiply(checkoutLine.Quantity); err == nil {
				if newDiscount, err := totalDiscounts.Add(lineDiscount); err == nil {
					totalDiscounts = newDiscount
				}
			}
		}

		sub := discountedPrice.Multiply(checkoutLine.Quantity)
		newSubtotal, err := subtotal.Add(sub)
		if err != nil {
			continue
		}
		subtotal = newSubtotal
	}

	total, _ := subtotal.Add(deliveryFee)
	totalWeightKg, _ := utils.CalculateTotalWeightFromCheckoutLines(checkoutLines)

	deliveryETA := ""
	deliveryETAHint := true
	if shippingReq, ok := s.sessionManager.Get(ctx, skShippingRequest).(*shipping.ShippingRequest); ok && shippingReq != nil {
		province := shippingReq.DeliveryLocation.OriginalAddress.State
		deliveryETA = s.shippingService.GetDeliveryETA(ctx, province)
		if deliveryETA != "" {
			deliveryETAHint = false
		}
	}

	deliveryFeeHint := !s.sessionManager.Exists(ctx, skShippingQuotation)
	deliveryFeeDisplay := deliveryFee.Display()
	if deliveryFeeHint && deliveryFee.IsZero() {
		deliveryFeeDisplay = "Calculated after address"
	}
	etaDisplay := deliveryETA
	if deliveryETAHint {
		etaDisplay = "Calculated after address"
	}

	return cartSummaryData{
		Subtotal:          subtotal.Display(),
		TotalDiscount:     "- " + totalDiscounts.Display(),
		ShowTotalDiscount: totalDiscounts.IsPositive(),
		TotalWeight:       totalWeightKg + " kg",
		DeliveryFee:       deliveryFeeDisplay,
		DeliveryFeeHint:   deliveryFeeHint,
		Total:             total.Display(),
		DeliveryETA:       etaDisplay,
		DeliveryETAHint:   deliveryETAHint,
	}, nil
}

func (s *Server) generateCartSummaryComponent(ctx context.Context) templ.Component {
	summaryData, err := s.calculateCartSummary(ctx)
	if err != nil {
		return compcart.CartSummaryContentEmpty()
	}

	return compcart.CartSummaryContent(
		summaryData.Subtotal,
		summaryData.TotalDiscount,
		summaryData.ShowTotalDiscount,
		summaryData.TotalWeight,
		summaryData.DeliveryFee,
		summaryData.DeliveryFeeHint,
		summaryData.Total,
		summaryData.DeliveryETA,
		summaryData.DeliveryETAHint,
	)
}

func (s *Server) cartsPageHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Cart Page Handler]"
	ctx := r.Context()

	checkoutlineProductIDs, ok := s.sessionManager.Get(ctx, skCheckoutLineProductIDs).([]string)
	if len(checkoutlineProductIDs) == 0 {
		if err := compcart.CartPage(compcart.CartPageBodyEmpty()).Render(ctx, w); err != nil {
			logs.LogCtx(ctx).Error(
				logtag,
				zap.Error(err),
			)
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	token := s.sessionManager.Token(ctx)
	if !ok {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("token", token),
			zap.Error(errs.ErrSessionCheckoutLineProductIDs),
		)
		if err := compcart.CartPage(compcart.CartPageBodyEmpty()).Render(ctx, w); err != nil {
			logs.LogCtx(ctx).Error(
				logtag,
				zap.Error(err),
			)
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	checkoutID, err := cart.CreateCart(
		ctx,
		s.dbRW.GetQueries(),
		s.encoder,
		token,
		checkoutlineProductIDs,
	)
	if err != nil || checkoutID == encode.INVALID {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("token", token),
			zap.Error(err),
		)
		if err := compcart.CartPage(compcart.CartPageBodyEmpty()).Render(ctx, w); err != nil {
			logs.LogCtx(ctx).Error(
				logtag,
				zap.Error(err),
			)
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	showCPointsBanner := s.sessionManager.GetString(ctx, SessionCustomerID) == ""
	summaryContent := s.generateCartSummaryComponent(ctx)
	shippingPrefill := s.getCartShippingPrefill(ctx)
	if err := compcart.CartPage(compcart.CartPageBody(summaryContent, showCPointsBanner, shippingPrefill)).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (s *Server) cartLinesHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Cart Lines Handler]"
	ctx := r.Context()
	token := s.sessionManager.Token(ctx)

	checkoutLines, err := cart.GetCheckoutLines(ctx, s.dbRO, token)
	if err != nil {
		logs.LogCtx(ctx).Warn(
			logtag,
			zap.String("token", token),
			zap.Error(err),
			zap.Error(errs.ErrCartMissingCheckoutLines),
		)
		if err := compcart.CartPage(compcart.CartPageBodyEmpty()).Render(ctx, w); err != nil {
			logs.LogCtx(ctx).Error(
				logtag,
				zap.Error(err),
			)
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	if !s.sessionManager.Exists(ctx, skCheckedItems) {
		var checkedItems []string
		for _, checkoutLine := range checkoutLines {
			checkedItems = append(checkedItems, s.encoder.Encode(checkoutLine.ID))
		}
		SetCheckedItems(ctx, s.sessionManager, checkedItems)
	}
	checkedItems := GetCheckedItems(ctx, s.sessionManager)

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(10)

	type checkoutLineWithImage struct {
		imgData string
		line    queries.GetCheckoutLinesByCheckoutIDRow
		index   int
	}

	var mu sync.Mutex
	lineResults := make([]checkoutLineWithImage, 0, len(checkoutLines))

	for i := range checkoutLines {
		g.Go(func() error {
			var imgData string
			cl := checkoutLines[i]
			if cl.CdnUrlThumbnail.Valid {
				imgData = cl.CdnUrlThumbnail.String
			} else if !strings.HasSuffix(cl.ThumbnailPath, constants.EmptyImageFilename) {
				if imgDataB64, err := images.GetImageDataB64(s.cache, s.productImageFS, cl.ThumbnailPath, enums.IMAGE_FORMAT_WEBP); err == nil {
					imgData = imgDataB64
				} else {
					logs.LogCtx(gctx).Error(
						logtag,
						zap.Error(err),
					)
				}
			}

			mu.Lock()
			lineResults = append(lineResults, checkoutLineWithImage{
				line:    cl,
				imgData: imgData,
				index:   i,
			})
			mu.Unlock()
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	slices.SortFunc(lineResults, func(a, b checkoutLineWithImage) int {
		return a.index - b.index
	})

	for _, result := range lineResults {
		checkoutLine := result.line

		origPrice, discountedPrice, discountPercentage := utils.GetOrigAndDiscounted(
			checkoutLine.IsOnSale,
			checkoutLine.UnitPriceWithVat,
			checkoutLine.UnitPriceWithVatCurrency,
			checkoutLine.SalePriceWithVat,
			checkoutLine.SalePriceWithVatCurrency,
		)

		encodedID := s.encoder.Encode(checkoutLine.ID)
		isChecked := slices.Contains(checkedItems, encodedID)

		cdnURL := checkoutLine.CdnUrl.String
		if cdnURL == "" {
			cdnURL = s.GetCDNURL(checkoutLine.ThumbnailPath)
		}
		cdnURL1280 := checkoutLine.CdnUrlThumbnail.String
		if cdnURL1280 == "" {
			cdnURL1280 = s.GetCDNURL(constants.ToPath1280(checkoutLine.ThumbnailPath))
		}

		cl := models.CheckoutLine{
			ID:                 encodedID,
			CheckoutID:         s.encoder.Encode(checkoutLine.CheckoutID),
			ProductID:          s.encoder.Encode(checkoutLine.ProductID),
			Name:               checkoutLine.Name,
			BrandName:          checkoutLine.BrandName,
			Quantity:           checkoutLine.Quantity,
			ThumbnailPath:      checkoutLine.ThumbnailPath,
			CDNURL:             cdnURL,
			CDNURL1280:         cdnURL1280,
			OrigPrice:          *origPrice,
			Price:              *discountedPrice,
			Total:              *discountedPrice.Multiply(checkoutLine.Quantity),
			Checked:            isChecked,
			DiscountPercentage: discountPercentage,
		}

		if weightKg, err := utils.ConvertWeightToKg(checkoutLine.Weight, checkoutLine.WeightUnit); err == nil {
			cl.WeightKg = weightKg
			cl.WeightDisplay = fmt.Sprintf("%.2f kg", weightKg)
		}

		if err := compcart.CartCheckoutLineItem(cl).Render(ctx, w); err != nil {
			logs.LogCtx(ctx).Error(
				logtag,
				zap.Error(err),
			)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			continue
		}
	}
}

func (s *Server) addProductToCartHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Add Product To Cart Handler]"
	ctx := r.Context()
	token := s.sessionManager.Token(ctx)

	var f forms.CartAddProductForm
	if err := httputil.BindForm(r, &f); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err), zap.Error(errs.ErrInvalidParams))
		http.Error(w, errs.ErrInvalidParams.Error(), http.StatusBadRequest)
		return
	}
	productID, err := httputil.RequireEncodedID(s.encoder, f.ProductID)
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, errs.ErrInvalidParams.Error(), http.StatusBadRequest)
		return
	}

	var qty int64 = 1
	if f.Quantity != 0 {
		qty = f.Quantity
	}

	dbProductID := s.encoder.Decode(productID)
	if _, err := s.dbRO.GetQueries().CheckProductExistsByID(ctx, dbProductID); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("token", token),
			zap.String("product id", productID),
			zap.Int64("qty", qty),
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if _, err := AddToCheckoutLineProductIDs(ctx, s.sessionManager, productID, qty); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("token", token),
			zap.String("product id", productID),
			zap.Int64("qty", qty),
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	logs.LogCtx(ctx).Info(
		logtag,
		zap.String("token", token),
		zap.String("product id", productID),
		zap.Int64("qty", qty),
	)
	w.WriteHeader(http.StatusOK)
}

func (s *Server) removeProductFromCartHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Remove Product From Cart Handler]"
	ctx := r.Context()
	token := s.sessionManager.Token(ctx)

	var p forms.CartCheckoutLinePath
	if err := httputil.BindPath(r, &p); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, errs.ErrInvalidParams.Error(), http.StatusBadRequest)
		return
	}
	checkoutLineID, err := httputil.RequireEncodedID(s.encoder, p.CheckoutLineID)
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, errs.ErrInvalidParams.Error(), http.StatusBadRequest)
		return
	}
	dbCheckoutLineID := s.encoder.Decode(checkoutLineID)

	checkoutLine, err := s.dbRO.GetQueries().GetCheckoutLineByID(ctx, dbCheckoutLineID)
	if err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("token", token),
			zap.String("checkoutline id", checkoutLineID),
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if _, err := RemoveFromCheckoutLineProductIDs(
		ctx,
		s.sessionManager,
		s.encoder.Encode(checkoutLine.ProductID),
	); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("token", token),
			zap.String("checkoutline id", checkoutLineID),
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := s.dbRW.GetQueries().DeleteCheckoutLineByID(ctx, dbCheckoutLineID); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("token", token),
			zap.String("checkoutline id", checkoutLineID),
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	remaining, err := s.dbRO.GetQueries().CountCheckoutLineByCheckoutID(ctx, checkoutLine.CheckoutID)
	if err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("token", token),
			zap.String("checkoutline id", checkoutLineID),
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if remaining == 0 {
		w.Header().Set("HX-Redirect", utils.URL("/carts"))
	}
	w.WriteHeader(http.StatusOK)
}

func (s *Server) getCartSummaryHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Get Cart Summary Handler]"
	ctx := r.Context()

	var q forms.CartSummaryQuery
	if err := httputil.BindQuery(r, &q); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err), zap.Error(errs.ErrInvalidParams))
		http.Error(w, errs.ErrInvalidParams.Error(), http.StatusBadRequest)
		return
	}
	switch q.Data {
	case "summary_total":
		summaryData, err := s.calculateCartSummary(ctx)
		if err != nil {
			token := s.sessionManager.Token(ctx)
			logs.LogCtx(ctx).Warn(
				logtag,
				zap.String("token", token),
				zap.Error(err),
				zap.Error(errs.ErrCartMissingCheckoutLines),
			)
			if _, err := w.Write([]byte("0 Items")); err != nil {
				logs.LogCtx(ctx).Error(
					logtag,
					zap.Error(err),
				)
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}

		var renderErrs error
		renderErrs = errors.Join(renderErrs, compcart.CartSummaryRow("Subtotal", summaryData.Subtotal, "text-gray-500").Render(ctx, w))
		if summaryData.ShowTotalDiscount {
			renderErrs = errors.Join(renderErrs, compcart.CartSummaryRow("Total Discount", summaryData.TotalDiscount, "text-red-500").Render(ctx, w))
		}
		renderErrs = errors.Join(renderErrs, compcart.CartSummaryRow("Total Weight", summaryData.TotalWeight, "text-gray-500").Render(ctx, w))
		deliveryFeeClass := "text-gray-500"
		if summaryData.DeliveryFeeHint {
			deliveryFeeClass = "text-gray-600 text-sm italic"
		}
		renderErrs = errors.Join(renderErrs, compcart.CartSummaryRowWithID("delivery-fee-row", "Delivery Fee", summaryData.DeliveryFee, deliveryFeeClass).Render(ctx, w))
		etaClass := "text-gray-500"
		if summaryData.DeliveryETAHint {
			etaClass = "text-gray-600 text-sm italic"
		}
		renderErrs = errors.Join(renderErrs, compcart.CartSummaryRowWithID("delivery-eta-row", "Estimated Delivery Time", summaryData.DeliveryETA, etaClass).Render(ctx, w))
		renderErrs = errors.Join(renderErrs, compcommon.HR().Render(ctx, w))
		renderErrs = errors.Join(renderErrs, compcart.CartSummaryRow("Total", summaryData.Total).Render(ctx, w))

		if renderErrs != nil {
			logs.LogCtx(ctx).Error(
				logtag,
				zap.Error(renderErrs),
			)
			http.Error(w, renderErrs.Error(), http.StatusInternalServerError)
		}
	default:
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("data", q.Data),
			zap.Error(errs.ErrInvalidParams),
		)
		http.Error(w, errs.ErrInvalidParams.Error(), http.StatusBadRequest)
	}
}

func (s *Server) getCartLinesCountHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Get Cart Lines Count Handler]"
	ctx := r.Context()

	count := CountUniqueCartProducts(ctx, s.sessionManager)
	if _, err := w.Write(fmt.Appendf(nil, "%d", count)); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) updateCartLinesQtyHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Update Cart Lines Qty Handler]"
	ctx := r.Context()

	var p forms.CartCheckoutLinePath
	if err := httputil.BindPath(r, &p); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, errs.ErrInvalidParams.Error(), http.StatusBadRequest)
		return
	}
	checkoutLineID, err := httputil.RequireEncodedID(s.encoder, p.CheckoutLineID)
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, errs.ErrInvalidParams.Error(), http.StatusBadRequest)
		return
	}
	dbCheckoutLineID := s.encoder.Decode(checkoutLineID)

	qty := 0
	var q forms.CartUpdateQtyQuery
	if err := httputil.BindQuery(r, &q); err == nil && q.Dec == "1" {
		qty = -1
	} else if err == nil && q.Inc == "1" {
		qty = 1
	}

	if qty == 0 {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("checkoutline id", checkoutLineID),
			zap.Error(errs.ErrInvalidParams),
		)
		http.Error(w, errs.ErrInvalidParams.Error(), http.StatusBadRequest)
		return
	}

	checkoutLine, err := s.dbRO.GetQueries().GetCheckoutLineByID(ctx, dbCheckoutLineID)
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	newQty, err := s.dbRW.GetQueries().UpdateCheckoutLineQtyByID(
		ctx,
		queries.UpdateCheckoutLineQtyByIDParams{
			ID:       dbCheckoutLineID,
			Quantity: int64(qty),
		},
	)
	if err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	productID := s.encoder.Encode(checkoutLine.ProductID)
	if err := AdjustCheckoutLineProductQty(ctx, s.sessionManager, productID, qty); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	lineTotalDisplay := ""
	if lines, err := cart.GetCheckoutLines(ctx, s.dbRO, s.sessionManager.Token(ctx)); err == nil {
		for _, line := range lines {
			if line.ID != dbCheckoutLineID {
				continue
			}
			_, discountedPrice, _ := utils.GetOrigAndDiscounted(
				line.IsOnSale,
				line.UnitPriceWithVat,
				line.UnitPriceWithVatCurrency,
				line.SalePriceWithVat,
				line.SalePriceWithVatCurrency,
			)
			if total, err := discountedPrice.Multiply(newQty); err == nil {
				lineTotalDisplay = total.Display()
			}
			break
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := compcart.CartLineQtySwap(checkoutLineID, newQty, lineTotalDisplay).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (s *Server) toggleCartLineCheckboxHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Toggle Cart Line Checkbox Handler]"
	ctx := r.Context()

	var p forms.CartCheckoutLinePath
	if err := httputil.BindPath(r, &p); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, errs.ErrInvalidParams.Error(), http.StatusBadRequest)
		return
	}
	checkoutLineID, err := httputil.RequireEncodedID(s.encoder, p.CheckoutLineID)
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, errs.ErrInvalidParams.Error(), http.StatusBadRequest)
		return
	}
	token := s.sessionManager.Token(ctx)
	checkedItems := ToggleCheckedItem(ctx, s.sessionManager, checkoutLineID)

	logs.LogCtx(ctx).Info(
		logtag,
		zap.String("token", token),
		zap.String("checkoutline id", checkoutLineID),
		zap.Strings("checked items", checkedItems),
	)

	w.WriteHeader(http.StatusOK)
}

func (s *Server) cartsFinalizeHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Cart Finalize Handler]"
	ctx := r.Context()

	checkoutResult := metrics.CheckoutResultFailure
	defer func() {
		metrics.Cart.CheckoutAttempt(checkoutResult)
	}()

	var cartCheckout cart.CartCheckout
	if err := utils.FormToStruct(r, &cartCheckout); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	token := s.sessionManager.Token(ctx)
	if err := cart.KeepItemsInCheckoutLines(ctx, s.dbRW, token, cartCheckout.ToDBCheckoutIDs(s.encoder)); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("token", token),
			zap.Any("form", cartCheckout),
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	checkoutLines, err := cart.GetCheckoutLines(ctx, s.dbRO, token)
	if err != nil || len(checkoutLines) == 0 {
		logs.LogCtx(ctx).Warn(
			logtag,
			zap.String("token", token),
			zap.Error(err),
			zap.Error(errs.ErrCartMissingCheckoutLines),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	checkoutID, err := s.dbRO.GetQueries().GetCheckoutIDBySessionID(ctx, token)
	if err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("token", token),
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	switch s.paymentGateway.GatewayEnum() {
	case payments.PAYMENT_GATEWAY_PAYMONGO:
		paymentMethods := []payments.PaymentMethod{
			payments.ParsePaymentMethodToEnum(cartCheckout.PaymentMethod),
		}
		billing := payments.Billing{
			Address: payments.Address{
				Line1:      cartCheckout.AddressLine1,
				Line2:      cartCheckout.AddressLine2,
				City:       cartCheckout.City,
				State:      cartCheckout.Province,
				PostalCode: cartCheckout.Postal,
				Country:    "PH",
			},
			Name:  cartCheckout.FullName,
			Email: cartCheckout.Email,
			Phone: cartCheckout.MobileNo,
		}

		lineItems := make([]payments.LineItem, 0, len(cartCheckout.CheckoutIDs))
		for _, checkoutLine := range checkoutLines {
			_, discountedPrice, _ := utils.GetOrigAndDiscounted(
				checkoutLine.IsOnSale,
				checkoutLine.UnitPriceWithVat,
				checkoutLine.UnitPriceWithVatCurrency,
				checkoutLine.SalePriceWithVat,
				checkoutLine.SalePriceWithVatCurrency,
			)

			lineItems = append(lineItems, payments.LineItem{
				Amount:      int32(discountedPrice.Amount()),
				Currency:    money.PHP,
				Description: checkoutLine.Description.String,
				Images:      []string{checkoutLine.CdnUrl.String},
				Name:        checkoutLine.Name,
				Quantity:    int32(checkoutLine.Quantity),
			})
		}

		var shippingQuotation *shipping.ShippingQuotation
		if quotation, ok := s.sessionManager.Get(ctx, skShippingQuotation).(*shipping.ShippingQuotation); ok && quotation != nil {
			shippingQuotation = quotation
		}

		var shippingCoordinates *shipping.Coordinates
		var deliveryETA string
		if shippingReq, ok := s.sessionManager.Get(ctx, skShippingRequest).(*shipping.ShippingRequest); ok && shippingReq != nil {
			shippingCoordinates = &shippingReq.DeliveryLocation.Coordinates
			deliveryETA = s.shippingService.GetDeliveryETA(ctx, shippingReq.DeliveryLocation.OriginalAddress.State)
		}

		if shippingQuotation != nil && shippingQuotation.Fee != 0 {
			lineItems = append(lineItems, payments.LineItem{
				Amount:      int32(shippingQuotation.Fee * 100),
				Currency:    money.PHP,
				Description: "Shipping Fee",
				// Images:      []string{}, //TODO: Shipping fee image
				Name:     "Shipping Fee",
				Quantity: 1,
			})
		}

		payload := s.paymentGateway.CreatePayload(billing, lineItems, paymentMethods)
		resCheckout, err := s.paymentGateway.CreateCheckoutPaymentSession(payload)
		logs.LogExternalAPICall(ctx, s.dbRW.GetQueries(), logs.ExternalAPILogParams{
			CheckoutID: &checkoutID,
			Service:    "payment",
			API:        s.paymentGateway.GatewayEnum(),
			Endpoint:   "/checkout_sessions",
			HTTPMethod: "POST",
			Payload:    payload,
			Response:   resCheckout,
			Error:      err,
		})
		if err != nil {
			logs.LogCtx(ctx).Error(
				logtag,
				zap.Any("payload", payload),
				zap.Error(err),
			)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		orderParams := orders.CreateOrderParams{
			CheckoutID:              checkoutID,
			Checkout:                cartCheckout,
			CheckoutLines:           checkoutLines,
			CheckoutSessionResponse: resCheckout,
			ShippingQuotation:       shippingQuotation,
			ShippingCoordinates:     shippingCoordinates,
			DeliveryETA:             deliveryETA,
			PaymentGateway:          s.paymentGateway,
			Geocoder:                s.geocoder,
			Cache:                   s.cache,
			SingleFlight:            &s.SF,
			Encoder:                 s.encoder,
			CustomerID:              s.getSessionCustomerID(ctx),
		}

		order, checkoutURL, err := orders.CreateOrderFromCheckout(ctx, s.dbRW, orderParams)
		if err != nil || order == nil {
			err = cmp.Or(err, errs.ErrCartNilOrder)
			logs.LogCtx(ctx).Error(logtag, zap.Error(err))
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		logs.LogCtx(ctx).Info(
			logtag,
			zap.String("token", token),
			zap.Int64("order_id", order.ID),
			zap.String("order_number", order.OrderNumber),
		)

		metrics.ClientEvent.ClientEventHit(metrics.EventCheckedPaymentMethod, cartCheckout.PaymentMethod)
		metrics.Orders.Created(cartCheckout.PaymentMethod)
		checkoutResult = metrics.CheckoutResultSuccess

		// Redirect to payment gateway
		w.Header().Set("HX-Redirect", checkoutURL)

	default:
		err := fmt.Errorf("%s. %w", logtag, errs.ErrServerUnimplementedGateway)
		logs.LogCtx(ctx).Error(
			err.Error(),
			zap.String("gateway", s.paymentGateway.GatewayEnum().String()),
		)
		http.Error(w, err.Error(), http.StatusNotImplemented)
		return
	}
}

func (s *Server) getPaymentImageURL(pm payments.PaymentMethod) string {
	imgPath := pm.GetImagePath()
	if imgPath == "" {
		return ""
	}
	if s.objectStorage != nil && s.objectStorage.ProviderEnum() == storage.STORAGE_PROVIDER_CLOUDFLARE_IMAGES {
		return s.objectStorage.GetPublicURL(imgPath)
	}
	return utils.URL("/assets/image?filename=payments/" + strings.TrimPrefix(imgPath, constants.PathPaymentImages))
}

func (s *Server) cartsPaymentMethodsHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Cart Payment Methods Handler]"
	ctx := r.Context()

	if s.paymentGateway == nil {
		http.Error(w, "Payment gateway is not initialized. Perhaps in DEV mode?", http.StatusInternalServerError)
		return
	}

	cod, err := s.dbRO.GetQueries().GetSettingsCOD(ctx)
	paymentMethods := []models.AvailablePaymentMethod{
		{
			Value:    payments.PAYMENT_METHOD_COD,
			Enabled:  (err == nil && cod),
			ImageURL: s.getPaymentImageURL(payments.PAYMENT_METHOD_COD),
		},
	}

	switch s.paymentGateway.GatewayEnum() {
	case payments.PAYMENT_GATEWAY_PAYMONGO:
		availablePaymongoMethods, err := s.paymentGateway.GetAvailablePaymentMethods()
		if err != nil {
			logs.LogCtx(ctx).Error(
				logtag,
				zap.String("gateway", s.paymentGateway.GatewayEnum().String()),
				zap.Error(err),
			)
			var dnsErr *net.DNSError
			if errors.As(err, &dnsErr) && dnsErr.Err == "no such host" {
				return
			}
			http.Error(w, "Issue with payment gateway", http.StatusInternalServerError)
			return
		}

		availablePaymentMethods := availablePaymongoMethods.ToPaymentMethods()
		paymongoMethods := s.paymentGateway.GatewayEnum().GetAllPaymentMethods()
		prioritizedPaymentMethods := s.paymentGateway.GatewayEnum().GetPrioritizedPaymentMethods()
		for _, pm := range paymongoMethods {
			enabled := slices.Contains(availablePaymentMethods, pm)
			if !enabled && !slices.Contains(prioritizedPaymentMethods, pm) {
				continue
			}
			paymentMethods = append(paymentMethods, models.AvailablePaymentMethod{
				Value:    pm,
				Enabled:  enabled,
				ImageURL: s.getPaymentImageURL(pm),
			})
		}

	default:
		err := errs.ErrServerUnimplementedGateway
		logs.LogCtx(ctx).Error(
			err.Error(),
			zap.String("gateway", s.paymentGateway.GatewayEnum().String()),
		)
		http.Error(w, err.Error(), http.StatusNotImplemented)
		return
	}

	// INFO: (Brandon) - Sort payment methods:
	// 1. Enabled methods first (alphabetically)
	// 2. Disabled methods (COD first, then alphabetically)
	slices.SortFunc(paymentMethods, func(a, b models.AvailablePaymentMethod) int {
		if a.Enabled != b.Enabled {
			if a.Enabled {
				return -1
			}
			return 1
		}

		if !a.Enabled && !b.Enabled {
			aCOD := a.Value == payments.PAYMENT_METHOD_COD
			bCOD := b.Value == payments.PAYMENT_METHOD_COD
			if aCOD != bCOD {
				if aCOD {
					return -1
				}
				return 1
			}
		}

		return strings.Compare(a.Value.String(), b.Value.String())
	})

	for _, pm := range paymentMethods {
		if err := comppayment.CartPaymentMethod(pm).Render(ctx, w); err != nil {
			logs.LogCtx(ctx).Error(
				logtag,
				zap.Error(err),
			)
		}
	}
}
