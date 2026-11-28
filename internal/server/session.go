package server

import (
	"cchoice/internal/errs"
	"cchoice/internal/logs"
	"context"
	"database/sql"
	"encoding/gob"
	"encoding/json"
	"slices"
	"strconv"
	"time"

	"cchoice/cmd/web/models"
	"cchoice/internal/services"
	"cchoice/internal/types"

	"github.com/alexedwards/scs/v2"
)

const (
	skCheckoutLineProductIDs = "checkout_line_ids"
	skShippingQuotation      = "shipping_quotation"
	skShippingRequest        = "shipping_request"
	skCheckedItems           = "checked_items"
	skLocationLat            = "location_lat"
	skLocationLng            = "location_lng"
	skHomePageFilters        = "home_page_filters"
	skProductImportPreview   = "product_import_preview"
)

func init() {
	gob.Register(models.HomePageFilters{})
	gob.Register(&services.ProductImportSessionData{})
}

func ApplyLoginSession(
	ctx context.Context,
	sm *scs.SessionManager,
	rememberMe bool,
	lifetime, rememberLifetime time.Duration,
) {
	if rememberMe {
		sm.RememberMe(ctx, true)
		sm.SetDeadline(ctx, time.Now().Add(rememberLifetime))
		return
	}
	sm.RememberMe(ctx, false)
	sm.SetDeadline(ctx, time.Now().Add(lifetime))
}

func AddToCheckoutLineProductIDs(
	ctx context.Context,
	sm *scs.SessionManager,
	productID string,
	qty int64,
) ([]string, error) {
	if !sm.Exists(ctx, skCheckoutLineProductIDs) {
		sm.Put(ctx, skCheckoutLineProductIDs, []string{})
	}

	checkoutLineProductIDs, ok := sm.Get(ctx, skCheckoutLineProductIDs).([]string)
	if !ok {
		return nil, errs.ErrSessionCheckoutLineProductIDs
	}

	for range qty {
		checkoutLineProductIDs = append(checkoutLineProductIDs, productID)
		sm.Put(ctx, skCheckoutLineProductIDs, checkoutLineProductIDs)
	}

	return checkoutLineProductIDs, nil
}

func CountUniqueCartProducts(ctx context.Context, sm *scs.SessionManager) int {
	if productIDs, ok := sm.Get(ctx, skCheckoutLineProductIDs).([]string); ok {
		set := make(map[string]struct{}, len(productIDs))
		for _, productID := range productIDs {
			set[productID] = struct{}{}
		}
		return len(set)
	}
	return 0
}

func CountCartLineUnits(ctx context.Context, sm *scs.SessionManager) int {
	if productIDs, ok := sm.Get(ctx, skCheckoutLineProductIDs).([]string); ok {
		return len(productIDs)
	}
	return 0
}

func RemoveOneCheckoutLineProductID(
	ctx context.Context,
	sm *scs.SessionManager,
	productID string,
) error {
	if !sm.Exists(ctx, skCheckoutLineProductIDs) {
		return nil
	}

	checkoutLineProductIDs, ok := sm.Get(ctx, skCheckoutLineProductIDs).([]string)
	if !ok {
		return errs.ErrSessionCheckoutLineProductIDs
	}

	for i, id := range checkoutLineProductIDs {
		if id == productID {
			checkoutLineProductIDs = slices.Delete(checkoutLineProductIDs, i, i+1)
			sm.Put(ctx, skCheckoutLineProductIDs, checkoutLineProductIDs)
			return nil
		}
	}

	return nil
}

func AdjustCheckoutLineProductQty(
	ctx context.Context,
	sm *scs.SessionManager,
	productID string,
	delta int,
) error {
	if delta == 0 {
		return nil
	}
	if delta > 0 {
		_, err := AddToCheckoutLineProductIDs(ctx, sm, productID, int64(delta))
		return err
	}
	for range -delta {
		if err := RemoveOneCheckoutLineProductID(ctx, sm, productID); err != nil {
			return err
		}
	}
	return nil
}

func RemoveFromCheckoutLineProductIDs(
	ctx context.Context,
	sm *scs.SessionManager,
	productID string,
) ([]string, error) {
	if !sm.Exists(ctx, skCheckoutLineProductIDs) {
		logs.Log().Warn("Attempted to remove an item from cart line but cart lines do not exist in session")
		return nil, nil
	}

	checkoutLineProductIDs, ok := sm.Get(ctx, skCheckoutLineProductIDs).([]string)
	if !ok {
		return nil, errs.ErrSessionCheckoutLineProductIDs
	}

	checkoutLineProductIDs = slices.DeleteFunc(checkoutLineProductIDs, func(s string) bool {
		return s == productID
	})

	sm.Put(ctx, skCheckoutLineProductIDs, checkoutLineProductIDs)

	return checkoutLineProductIDs, nil
}

func GetCheckedItems(ctx context.Context, sm *scs.SessionManager) []string {
	if !sm.Exists(ctx, skCheckedItems) {
		return []string{}
	}

	checkedItems, ok := sm.Get(ctx, skCheckedItems).([]string)
	if !ok {
		return []string{}
	}

	return checkedItems
}

func SetCheckedItems(ctx context.Context, sm *scs.SessionManager, checkedItems []string) {
	sm.Put(ctx, skCheckedItems, checkedItems)
}

func ToggleCheckedItem(ctx context.Context, sm *scs.SessionManager, itemID string) []string {
	checkedItems := GetCheckedItems(ctx, sm)

	for i, id := range checkedItems {
		if id == itemID {
			checkedItems = slices.Delete(checkedItems, i, i+1)
			sm.Put(ctx, skCheckedItems, checkedItems)
			return checkedItems
		}
	}

	checkedItems = append(checkedItems, itemID)
	sm.Put(ctx, skCheckedItems, checkedItems)
	return checkedItems
}

func GetLocation(ctx context.Context, sm *scs.SessionManager) sql.NullString {
	latVal := sm.Get(ctx, skLocationLat)
	lngVal := sm.Get(ctx, skLocationLng)
	if latVal == nil || lngVal == nil {
		return sql.NullString{}
	}
	lat, ok1 := latVal.(float64)
	lng, ok2 := lngVal.(float64)
	if !ok1 || !ok2 {
		return sql.NullString{}
	}
	b, _ := json.Marshal(types.Location{Lat: lat, Lng: lng})
	return sql.NullString{String: string(b), Valid: true}
}

func SetLocation(
	ctx context.Context,
	sm *scs.SessionManager,
	lat, lng string,
) {
	if nLat, errLat := strconv.ParseFloat(lat, 64); errLat == nil {
		if nLng, errLng := strconv.ParseFloat(lng, 64); errLng == nil {
			sm.Put(ctx, skLocationLat, nLat)
			sm.Put(ctx, skLocationLng, nLng)
		}
	}
}

func GetHomePageFilters(ctx context.Context, sm *scs.SessionManager) models.HomePageFilters {
	if !sm.Exists(ctx, skHomePageFilters) {
		return models.HomePageFilters{}
	}

	filters, ok := sm.Get(ctx, skHomePageFilters).(models.HomePageFilters)
	if !ok {
		return models.HomePageFilters{}
	}

	return filters
}

func SetHomePageFilters(ctx context.Context, sm *scs.SessionManager, filters models.HomePageFilters) {
	sm.Put(ctx, skHomePageFilters, filters)
}
