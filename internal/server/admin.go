package server

import (
	"context"
	"database/sql"
	"net/http"

	compadmin "cchoice/cmd/web/components/admin"
	"cchoice/internal/conf"
	"cchoice/internal/constants"
	"cchoice/internal/database"
	"cchoice/internal/database/queries"
	"cchoice/internal/enums"
	"cchoice/internal/errs"
	"cchoice/internal/httputil"
	"cchoice/internal/logs"
	"cchoice/internal/metrics"
	"cchoice/internal/server/forms"
	"cchoice/internal/utils"

	"golang.org/x/crypto/bcrypt"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

const (
	SessionStaffID       = "staff_id"
	SessionStaffAccessID = "staff_access_id"
	maxStaffListSize     = 1000
)

func getOrCreateUserAgentID(ctx context.Context, db database.IService, userAgentStr string) sql.NullInt64 {
	if userAgentStr == "" {
		return sql.NullInt64{}
	}

	uaInfo := utils.ParseUserAgent(userAgentStr)
	if uaInfo.Browser == "" {
		return sql.NullInt64{}
	}

	id, err := db.GetQueries().UpsertUserAgent(ctx, queries.UpsertUserAgentParams{
		UserAgent:      userAgentStr,
		Browser:        uaInfo.Browser,
		BrowserVersion: uaInfo.BrowserVersion,
		Os:             uaInfo.OS,
		Device:         uaInfo.Device,
	})
	if err != nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: id, Valid: true}
}

func AddAdminHandlers(s *Server, r chi.Router) {
	r.Get("/admin", s.adminLoginPageHandler)
	r.Group(func(r chi.Router) {
		r.Use(s.rateLimiter.Middleware)
		r.Post("/admin/login", s.adminLoginHandler)
	})
	r.With(s.requireStaffAuth).Post("/admin/logout", s.adminLogoutHandler)
	r.With(s.requireStaffAuth).Get("/admin/staff", s.adminStaffHomeHandler)
	r.With(s.requireStaffAuth).Post("/admin/staff/memos/{id}/accept", s.adminStaffMemoAcceptHandler)
	r.With(s.requireStaffAuth).Get("/admin/staff/memos/{id}/reject", s.adminStaffMemoRejectModalHandler)
	r.With(s.requireStaffAuth).Post("/admin/staff/memos/{id}/reject", s.adminStaffMemoRejectHandler)
	r.With(s.requireStaffAuth).Get("/admin/profile", s.adminStaffProfileHandler)
	r.With(s.requireStaffAuth).Get("/admin/profile-header", s.adminStaffProfileHeaderHandler)
	r.With(s.requireStaffAuth).Get("/admin/profile/edit", s.adminProfileEditFormHandler)
	r.With(s.requireStaffAuth).Patch("/admin/profile", s.adminProfileUpdateHandler)
	r.With(s.requireStaffAuth).Post("/admin/change-password", s.adminChangePasswordHandler)
	r.With(s.requireStaffAuth).Get("/admin/staff/list", s.adminStaffListHandler)
	r.With(s.requireStaffAuth).Get("/admin/customers/list", s.adminCustomersListHandler)
	r.With(s.requireStaffAuth).Get("/admin/staff/attendance", s.adminStaffPageHandler)
	r.With(s.requireStaffAuth).Get("/admin/staff/attendance/table", s.adminStaffAttendanceTableHandler)
	r.With(s.requireStaffAuth).Get("/admin/staff/attendance/rows", s.adminStaffAttendanceRowsHandler)
	r.With(s.requireStaffAuth).Post("/admin/staff/time-in", s.adminStaffTimeInHandler)
	r.With(s.requireStaffAuth).Post("/admin/staff/time-out", s.adminStaffTimeOutHandler)
	r.With(s.requireStaffAuth).Post("/admin/staff/lunch-break-start", s.adminStaffLunchBreakInHandler)
	r.With(s.requireStaffAuth).Post("/admin/staff/lunch-break-end", s.adminStaffLunchBreakOutHandler)
	r.With(s.requireStaffAuth).Get("/admin/staff/time-off", s.adminStaffTimeOffPageHandler)
	r.With(s.requireStaffAuth).Post("/admin/staff/time-off", s.adminStaffTimeOffHandler)
	r.With(s.requireStaffAuth).Get("/admin/staff/time-off/table", s.adminStaffTimeOffTableHandler)
	r.With(s.requireStaffAuth).Get("/admin/staff/time-off/balance", s.adminStaffLeaveBalancePartialHandler)
	r.With(s.requireStaffAuth).Get("/admin/staff/time-off/hours-picker", s.adminStaffLeaveHoursPickerPartialHandler)
	r.With(s.requireStaffAuth).Get("/admin/staff/time-off/working-hours", s.adminStaffTimeOffWorkingHoursHandler)
	r.With(s.requireStaffAuth).Post("/admin/staff/attendance/location", s.adminStaffAttendanceLocationHandler)

	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_CREATE_PRODUCT)).Get("/admin/superuser/products/create", s.adminSuperuserProductsCreatePageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_CREATE_PRODUCT)).Post("/admin/superuser/products/create", s.adminSuperuserProductsCreatePostHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_CREATE_PRODUCT, enums.STAFF_ROLE_EDIT_PRODUCTS)).Get("/admin/superuser/products/subcategories", s.adminSuperuserProductsSubcategoriesHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_CREATE_PRODUCT)).Get("/admin/superuser/products/validate-serial", s.adminSuperuserProductsValidateSerialHandler)

	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_EDIT_PRODUCTS)).Get("/admin/products", s.adminStaffProductsListPageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_EDIT_PRODUCTS)).Get("/admin/products/table", s.adminStaffProductsListTableHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_EDIT_PRODUCTS)).Get("/admin/products/{id}/edit", s.adminStaffProductsEditPageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_EDIT_PRODUCTS)).Patch("/admin/products/{id}", s.adminStaffProductsUpdateHandler)

	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_CREATE_CPOINTS)).Get("/admin/cpoints/generate", s.adminCPointsGeneratePageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_CREATE_CPOINTS)).Post("/admin/cpoints/generate", s.adminCPointsGeneratePostHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_CREATE_CPOINTS)).Get("/admin/cpoints/code", s.adminCPointsCodePageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_CREATE_CPOINTS)).Get("/admin/cpoints/qr", s.adminCPointsQRHandler)

	r.With(s.requireSuperuserAuth).Get("/admin/superuser", s.adminSuperuserHomeHandler)
	r.With(s.requireSuperuserAuth).Get("/admin/superuser/envs", s.adminSuperuserEnvsHandler)
	r.With(s.requireSuperuserAuth).Get("/admin/superuser/attendance", s.adminSuperuserAttendancePageHandler)
	r.With(s.requireSuperuserAuth).Get("/admin/superuser/attendance/table", s.adminSuperuserAttendanceHandler)
	r.With(s.requireSuperuserAuth).Post("/admin/superuser/attendance/report", s.adminSuperuserAttendanceReportHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TIME_OFF)).Get("/admin/time-off", s.adminTimeOffManagePageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TIME_OFF)).Get("/admin/time-off/table", s.adminTimeOffManageTableHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TIME_OFF)).Get("/admin/time-off/staff-balance", s.adminTimeOffStaffBalanceHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TIME_OFF)).Post("/admin/time-off/credits", s.adminTimeOffGrantCreditsHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TIME_OFF)).Patch("/admin/time-off/{id}/approve", s.adminTimeOffApproveHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TIME_OFF)).Get("/admin/time-off/{id}/reject-modal", s.adminTimeOffRejectModalHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TIME_OFF)).Post("/admin/time-off/{id}/reject", s.adminTimeOffRejectHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TIME_OFF)).Patch("/admin/time-off/{id}/cancel", s.adminTimeOffCancelApprovalHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TIME_OFF)).Get("/admin/superuser/time-off", s.adminSuperuserTimeOffPageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TIME_OFF)).Get("/admin/superuser/time-off/table", s.adminSuperuserTimeOffTableHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TIME_OFF)).Post("/admin/superuser/time-off/credits", s.adminTimeOffGrantCreditsHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TIME_OFF)).Patch("/admin/superuser/time-off/{id}/approve", s.adminSuperuserTimeOffApproveHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TIME_OFF)).Get("/admin/superuser/time-off/{id}/reject-modal", s.adminSuperuserTimeOffRejectModalHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TIME_OFF)).Post("/admin/superuser/time-off/{id}/reject", s.adminSuperuserTimeOffRejectHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TIME_OFF)).Patch("/admin/superuser/time-off/{id}/cancel", s.adminSuperuserTimeOffCancelHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_PUBLISH_PRODUCTS)).Get("/admin/superuser/products", s.adminSuperuserProductsListPageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_PUBLISH_PRODUCTS)).Get("/admin/superuser/products/table", s.adminSuperuserProductsListTableHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_PUBLISH_PRODUCTS)).Patch("/admin/superuser/products/{id}/status", s.adminSuperuserProductsUpdateStatusHandler)
	r.With(s.requireSuperuserAuth).Delete("/admin/superuser/products/{id}", s.adminSuperuserProductsDeleteHandler)
	r.With(s.requireSuperuserAuth).Get("/admin/superuser/products/{id}/edit", s.adminSuperuserProductsEditPageHandler)
	r.With(s.requireSuperuserAuth).Patch("/admin/superuser/products/{id}", s.adminSuperuserProductsUpdateHandler)
	r.With(s.requireSuperuserAuth).Get("/admin/superuser/logs", s.adminSuperuserLogsPageHandler)
	r.With(s.requireSuperuserAuth).Get("/admin/superuser/logs/table", s.adminSuperuserLogsTableHandler)
	r.With(s.requireSuperuserAuth).Get("/admin/superuser/logs/actions", s.adminSuperuserLogsActionsHandler)

	r.With(s.requireSuperuserAuth).Get("/admin/superuser/customers", s.adminCustomersListPageHandler)
	r.With(s.requireSuperuserAuth).Get("/admin/superuser/customers/table", s.adminCustomersListTableHandler)
	r.With(s.requireSuperuserAuth).Get("/admin/superuser/staffs", s.adminSuperuserStaffsListPageHandler)
	r.With(s.requireSuperuserAuth).Get("/admin/superuser/staffs/create", s.adminSuperuserStaffsCreatePageHandler)
	r.With(s.requireSuperuserAuth).Post("/admin/superuser/staffs/create", s.adminSuperuserStaffsCreatePostHandler)
	r.With(s.requireSuperuserAuth).Get("/admin/superuser/staffs/table", s.adminSuperuserStaffsListTableHandler)
	r.With(s.requireSuperuserAuth).Get("/admin/superuser/staffs/{id}/edit", s.adminSuperuserStaffsEditPageHandler)
	r.With(s.requireSuperuserAuth).Patch("/admin/superuser/staffs/{id}", s.adminSuperuserStaffsUpdateHandler)
	r.With(s.requireSuperuserAuth).Get("/admin/superuser/staffs/roles", s.adminSuperuserStaffsRolesOptionsHandler)
	r.With(s.requireSuperuserAuth).Patch("/admin/superuser/staffs/{id}/role", s.adminSuperuserStaffsRoleHandler)

	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_HOLIDAYS)).Get("/admin/holidays", s.adminHolidaysListPageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_HOLIDAYS)).Get("/admin/holidays/table", s.adminHolidaysListTableHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_HOLIDAYS)).Get("/admin/holidays/{id}/edit", s.adminHolidaysEditPageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_HOLIDAYS)).Post("/admin/holidays", s.adminHolidaysCreateHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_HOLIDAYS)).Patch("/admin/holidays/{id}", s.adminHolidaysUpdateHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_HOLIDAYS)).Delete("/admin/holidays/{id}", s.adminHolidaysDeleteHandler)

	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_BRANDS)).Get("/admin/brands", s.adminBrandsListPageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_BRANDS)).Get("/admin/brands/table", s.adminBrandsListTableHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_BRANDS)).Get("/admin/brands/create", s.adminBrandsCreatePageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_BRANDS)).Get("/admin/brands/{id}/edit", s.adminBrandsEditPageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_BRANDS)).Post("/admin/brands", s.adminBrandsCreateHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_BRANDS)).Patch("/admin/brands/{id}", s.adminBrandsUpdateHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_BRANDS)).Patch("/admin/brands/{id}/status", s.adminBrandsUpdateStatusHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_BRANDS)).Delete("/admin/brands/{id}", s.adminBrandsDeleteHandler)

	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_CATEGORIES)).Get("/admin/categories", s.adminCategoriesListPageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_CATEGORIES)).Get("/admin/categories/table", s.adminCategoriesListTableHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_CATEGORIES)).Get("/admin/categories/subcategories", s.adminCategoriesSubcategoriesHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_CATEGORIES)).Get("/admin/categories/create", s.adminCategoriesCreatePageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_CATEGORIES)).Post("/admin/categories", s.adminCategoriesCreateHandler)

	r.With(s.requireSuperuserAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_PRODUCT_INVENTORIES)).Get("/admin/product-inventories", s.adminProductInventoriesPageHandler)
	r.With(s.requireSuperuserAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_PRODUCT_INVENTORIES)).Get("/admin/product-inventories/table", s.adminProductInventoriesTableHandler)
	r.With(s.requireSuperuserAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_PRODUCT_INVENTORIES)).Get("/admin/product-inventories/{id}/update", s.adminProductInventoryUpdateModalHandler)
	r.With(s.requireSuperuserAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_PRODUCT_INVENTORIES)).Patch("/admin/product-inventories/{id}/update", s.adminProductInventoryUpdateHandler)

	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_PROMOS)).Get("/admin/promos", s.adminPromosListPageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_PROMOS)).Get("/admin/promos/table", s.adminPromosListTableHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_PROMOS)).Get("/admin/promos/create", s.adminPromosCreatePageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_PROMOS)).Get("/admin/promos/{id}/edit", s.adminPromosEditPageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_PROMOS)).Post("/admin/promos", s.adminPromosCreateHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_PROMOS)).Patch("/admin/promos/{id}", s.adminPromosUpdateHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_PROMOS)).Delete("/admin/promos/{id}", s.adminPromosDeleteHandler)

	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_MEMO)).Get("/admin/memos", s.adminMemosListPageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_MEMO)).Get("/admin/memos/table", s.adminMemosListTableHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_MEMO)).Get("/admin/memos/{id}/staff", s.adminMemosStaffRowsHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_MEMO)).Get("/admin/memos/create", s.adminMemosCreatePageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_MEMO)).Get("/admin/memos/{id}/edit", s.adminMemosEditPageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_MEMO)).Post("/admin/memos", s.adminMemosCreateHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_MEMO)).Patch("/admin/memos/{id}", s.adminMemosUpdateHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_MEMO)).Delete("/admin/memos/{id}", s.adminMemosDeleteHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_MEMO)).Post("/admin/memos/{id}/send-emails", s.adminMemosSendEmailsHandler)

	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_EXPORTS)).Get("/admin/exports", s.adminExportsPageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_EXPORTS_PRODUCTS)).Get("/admin/exports/products/modal", s.adminExportsProductsModalHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_EXPORTS_PRODUCTS)).Get("/admin/exports/products/count", s.adminExportsProductsCountHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_EXPORTS_PRODUCTS)).Post("/admin/exports/products", s.adminExportsProductsHandler)

	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_EDIT_PRODUCTS)).Get("/admin/imports", s.adminImportsPageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_EDIT_PRODUCTS)).Get("/admin/imports/products/modal", s.adminImportsProductsModalHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_EDIT_PRODUCTS)).Post("/admin/imports/products/preview", s.adminImportsProductsPreviewHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_EDIT_PRODUCTS)).Post("/admin/imports/products/apply", s.adminImportsProductsApplyHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_THEMES)).Get("/admin/themes", s.adminThemesListPageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_THEMES)).Get("/admin/themes/table", s.adminThemesListTableHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_THEMES)).Get("/admin/themes/create", s.adminThemesCreatePageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_THEMES)).Post("/admin/themes", s.adminThemesCreateHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_THEMES)).Get("/admin/themes/{id}/edit", s.adminThemesEditPageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_THEMES)).Patch("/admin/themes/{id}", s.adminThemesUpdateHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_THEMES)).Delete("/admin/themes/{id}", s.adminThemesDeleteHandler)

	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TRACKED_LINKS)).Get("/admin/tracked-links", s.adminTrackedLinksListPageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TRACKED_LINKS)).Get("/admin/tracked-links/table", s.adminTrackedLinksListTableHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TRACKED_LINKS)).Get("/admin/tracked-links/create", s.adminTrackedLinksCreateModalHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TRACKED_LINKS)).Get("/admin/tracked-links/{id}/edit", s.adminTrackedLinksEditPageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TRACKED_LINKS)).Post("/admin/tracked-links", s.adminTrackedLinksCreateHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TRACKED_LINKS)).Patch("/admin/tracked-links/{id}", s.adminTrackedLinksUpdateHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TRACKED_LINKS)).Delete("/admin/tracked-links/{id}", s.adminTrackedLinksDeleteHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_TRACKED_LINKS)).Get("/admin/tracked-links/{id}/qr", s.handleTrackedLinkQR)

	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_ORDERS)).Get("/admin/orders", s.adminOrdersListPageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_ORDERS)).Get("/admin/orders/table", s.adminOrdersListTableHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_ORDERS)).Get("/admin/orders/{id}/details", s.adminOrdersDetailsHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_ORDERS)).Get("/admin/orders/{id}/manage", s.adminOrdersManageModalHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_ORDERS)).Get("/admin/orders/{id}/track", s.adminOrdersTrackModalHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_ORDERS)).Patch("/admin/orders/{id}/status", s.adminOrdersUpdateStatusHandler)

	r.With(s.requireStaffAuth, s.AllowRoles(
		enums.STAFF_ROLE_MANAGE_INVOICES,
		enums.STAFF_ROLE_CREATE_INVOICE,
		enums.STAFF_ROLE_MANAGE_DELIVERY_RECEIPTS,
		enums.STAFF_ROLE_CREATE_DELIVERY_RECEIPT,
		enums.STAFF_ROLE_MANAGE_COLLECTION_RECEIPTS,
		enums.STAFF_ROLE_CREATE_COLLECTION_RECEIPT,
	)).Get("/admin/invoices", s.adminInvoicesListPageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_INVOICES)).Get("/admin/invoices/config", s.adminInvoicesConfigModalHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_INVOICES)).Post("/admin/invoices/config", s.adminInvoicesConfigUpdateHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_INVOICES, enums.STAFF_ROLE_CREATE_INVOICE)).Get("/admin/invoices/table", s.adminInvoicesTableHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_INVOICES, enums.STAFF_ROLE_CREATE_INVOICE)).Get("/admin/invoices/generate", s.adminInvoicesGenerateModalHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_INVOICES, enums.STAFF_ROLE_CREATE_INVOICE)).Get("/admin/invoices/products/search", s.adminInvoicesProductsSearchHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(
		enums.STAFF_ROLE_MANAGE_INVOICES,
		enums.STAFF_ROLE_CREATE_INVOICE,
		enums.STAFF_ROLE_MANAGE_DELIVERY_RECEIPTS,
		enums.STAFF_ROLE_CREATE_DELIVERY_RECEIPT,
		enums.STAFF_ROLE_MANAGE_COLLECTION_RECEIPTS,
		enums.STAFF_ROLE_CREATE_COLLECTION_RECEIPT,
	)).Get("/admin/invoices/search", s.adminInvoicesSearchHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_INVOICES, enums.STAFF_ROLE_CREATE_INVOICE)).Post("/admin/invoices", s.adminInvoicesCreateHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_INVOICES, enums.STAFF_ROLE_CREATE_INVOICE)).Get("/admin/invoices/recipients/table", s.adminInvoicesRecipientsTableHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_INVOICES)).Get("/admin/invoices/recipients/create", s.adminInvoicesRecipientCreateModalHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_INVOICES)).Post("/admin/invoices/recipients", s.adminInvoicesRecipientCreateHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_INVOICES)).Get("/admin/invoices/recipients/{id}/edit", s.adminInvoicesRecipientEditModalHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_INVOICES)).Patch("/admin/invoices/recipients/{id}", s.adminInvoicesRecipientUpdateHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_INVOICES)).Delete("/admin/invoices/recipients/{id}", s.adminInvoicesRecipientDeleteHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_INVOICES, enums.STAFF_ROLE_CREATE_INVOICE)).Get("/admin/invoices/{id}/view", s.adminInvoicesViewHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_INVOICES, enums.STAFF_ROLE_CREATE_INVOICE)).Get("/admin/invoices/{id}/preview", s.adminInvoicesPreviewModalHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_INVOICES, enums.STAFF_ROLE_CREATE_INVOICE)).Get("/admin/invoices/{id}/pdf", s.adminInvoicesPDFHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_INVOICES, enums.STAFF_ROLE_CREATE_INVOICE)).Get("/admin/invoices/{id}/job-status", s.adminInvoicesJobStatusHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_INVOICES, enums.STAFF_ROLE_CREATE_INVOICE)).Post("/admin/invoices/{id}/email", s.adminInvoicesEmailHandler)

	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_DELIVERY_RECEIPTS, enums.STAFF_ROLE_CREATE_DELIVERY_RECEIPT)).Get("/admin/delivery-receipts/table", s.adminDeliveryReceiptsTableHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_DELIVERY_RECEIPTS, enums.STAFF_ROLE_CREATE_DELIVERY_RECEIPT)).Get("/admin/delivery-receipts/generate", s.adminDeliveryReceiptsGenerateModalHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_DELIVERY_RECEIPTS, enums.STAFF_ROLE_CREATE_DELIVERY_RECEIPT)).Post("/admin/delivery-receipts", s.adminDeliveryReceiptsCreateHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_DELIVERY_RECEIPTS, enums.STAFF_ROLE_CREATE_DELIVERY_RECEIPT)).Get("/admin/delivery-receipts/{id}/view", s.adminDeliveryReceiptsViewHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_DELIVERY_RECEIPTS, enums.STAFF_ROLE_CREATE_DELIVERY_RECEIPT)).Get("/admin/delivery-receipts/{id}/preview", s.adminDeliveryReceiptsPreviewModalHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_DELIVERY_RECEIPTS, enums.STAFF_ROLE_CREATE_DELIVERY_RECEIPT)).Get("/admin/delivery-receipts/{id}/pdf", s.adminDeliveryReceiptsPDFHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_DELIVERY_RECEIPTS, enums.STAFF_ROLE_CREATE_DELIVERY_RECEIPT)).Get("/admin/delivery-receipts/{id}/job-status", s.adminDeliveryReceiptsJobStatusHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_DELIVERY_RECEIPTS, enums.STAFF_ROLE_CREATE_DELIVERY_RECEIPT)).Post("/admin/delivery-receipts/{id}/email", s.adminDeliveryReceiptsEmailHandler)

	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_COLLECTION_RECEIPTS, enums.STAFF_ROLE_CREATE_COLLECTION_RECEIPT)).Get("/admin/collection-receipts/table", s.adminCollectionReceiptsTableHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_COLLECTION_RECEIPTS, enums.STAFF_ROLE_CREATE_COLLECTION_RECEIPT)).Get("/admin/collection-receipts/generate", s.adminCollectionReceiptsGenerateModalHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_COLLECTION_RECEIPTS, enums.STAFF_ROLE_CREATE_COLLECTION_RECEIPT)).Post("/admin/collection-receipts", s.adminCollectionReceiptsCreateHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_COLLECTION_RECEIPTS, enums.STAFF_ROLE_CREATE_COLLECTION_RECEIPT)).Get("/admin/collection-receipts/{id}/view", s.adminCollectionReceiptsViewHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_COLLECTION_RECEIPTS, enums.STAFF_ROLE_CREATE_COLLECTION_RECEIPT)).Get("/admin/collection-receipts/{id}/preview", s.adminCollectionReceiptsPreviewModalHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_COLLECTION_RECEIPTS, enums.STAFF_ROLE_CREATE_COLLECTION_RECEIPT)).Get("/admin/collection-receipts/{id}/pdf", s.adminCollectionReceiptsPDFHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_COLLECTION_RECEIPTS, enums.STAFF_ROLE_CREATE_COLLECTION_RECEIPT)).Get("/admin/collection-receipts/{id}/job-status", s.adminCollectionReceiptsJobStatusHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_COLLECTION_RECEIPTS, enums.STAFF_ROLE_CREATE_COLLECTION_RECEIPT)).Post("/admin/collection-receipts/{id}/email", s.adminCollectionReceiptsEmailHandler)

	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_QUOTATIONS)).Get("/admin/quotations", s.adminQuotationsListPageHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_QUOTATIONS)).Get("/admin/quotations/table", s.adminQuotationsListTableHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_QUOTATIONS)).Get("/admin/quotations/{id}/details", s.adminQuotationsDetailsHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_QUOTATIONS)).Get("/admin/quotations/{id}/approve", s.adminQuotationsApproveModalHandler)
	r.With(s.requireStaffAuth, s.AllowRoles(enums.STAFF_ROLE_MANAGE_QUOTATIONS)).Patch("/admin/quotations/{id}/approve", s.adminQuotationsApproveHandler)
}

func (s *Server) adminLoginPageHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Login Page Handler]"
	const page = "/admin"
	const superuserPage = "/admin/superuser"
	const staffPage = "/admin/staff"
	ctx := r.Context()

	staffIDStr := s.sessionManager.GetString(ctx, SessionStaffID)
	if staffIDStr != "" {
		staffID := s.encoder.Decode(staffIDStr)
		if staffID != 0 {
			staff, err := s.dbRO.GetQueries().GetStaffByID(ctx, staffID)
			if err == nil {
				if enums.ParseStaffStatusToEnum(staff.Status) == enums.STAFF_STATUS_RESIGNED {
					s.sessionManager.Remove(ctx, SessionStaffID)
					s.sessionManager.Remove(ctx, SessionStaffAccessID)
					redirectHX(w, r, utils.URLWithError(page, errs.ErrStaffResigned.Error()))
					return
				}
				switch enums.ParseStaffUserTypeToEnum(staff.UserType) {
				case enums.STAFF_USER_TYPE_SUPERUSER:
					redirectHX(w, r, utils.URL(superuserPage))
				case enums.STAFF_USER_TYPE_STAFF:
					redirectHX(w, r, utils.URL(staffPage))
				default:
					redirectHX(w, r, utils.URL(page))
				}
				return
			}
		}
	}

	if err := compadmin.AdminLoginPage().Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("path", r.URL.Path),
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) adminLoginHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Login Handler]"
	const page = "/admin"
	const superuserPage = "/admin/superuser"
	const staffPage = "/admin/staff"
	ctx := r.Context()

	var f forms.AdminLoginForm
	if err := httputil.BindPostForm(r, &f); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		redirectHX(w, r, utils.URLWithError(page, errs.ErrInvalidEmailOrPasswordFormat.Error()))
		return
	}
	email := f.Email
	password := f.Password

	if !constants.ReEmail.MatchString(email) {
		metrics.Auth.LoginAttempt(metrics.AuthUserTypeAdmin, metrics.AuthResultFailure)
		redirectHX(w, r, utils.URLWithError(page, errs.ErrInvalidEmailOrPasswordFormat.Error()))
		return
	}

	if !constants.RePassword.MatchString(password) {
		metrics.Auth.LoginAttempt(metrics.AuthUserTypeAdmin, metrics.AuthResultFailure)
		redirectHX(w, r, utils.URLWithError(page, errs.ErrInvalidEmailOrPasswordFormat.Error()))
		return
	}

	staff, err := s.dbRO.GetQueries().GetStaffByEmail(ctx, email)
	if err != nil {
		if err == sql.ErrNoRows {
			metrics.Auth.LoginAttempt(metrics.AuthUserTypeAdmin, metrics.AuthResultFailure)
			redirectHX(w, r, utils.URLWithError(page, errs.ErrInvalidEmailOrPassword.Error()))
			return
		}
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(staff.Password), []byte(password)); err != nil {
		metrics.Auth.LoginAttempt(metrics.AuthUserTypeAdmin, metrics.AuthResultFailure)
		redirectHX(w, r, utils.URLWithError(page, errs.ErrInvalidEmailOrPassword.Error()))
		return
	}

	if enums.ParseStaffStatusToEnum(staff.Status) == enums.STAFF_STATUS_RESIGNED {
		metrics.Auth.LoginAttempt(metrics.AuthUserTypeAdmin, metrics.AuthResultFailure)
		redirectHX(w, r, utils.URLWithError(page, errs.ErrStaffResigned.Error()))
		return
	}

	metrics.Auth.LoginAttempt(metrics.AuthUserTypeAdmin, metrics.AuthResultSuccess)

	sessionCfg := conf.Conf().Session
	ApplyLoginSession(ctx, s.sessionManager, f.RememberMe, sessionCfg.Lifetime, sessionCfg.RememberLifetime)
	staffIDStr := s.encoder.Encode(staff.ID)
	s.sessionManager.Put(ctx, SessionStaffID, staffIDStr)

	if err := s.services.staffLog.CreateLog(ctx, staffIDStr, constants.ActionLogin, constants.ModuleStaff, "success", nil); err != nil {
		logs.LogCtx(ctx).Warn(logtag, zap.Error(err))
	}

	useragentID := sql.NullInt64{}
	if ua := r.UserAgent(); ua != "" {
		useragentID = getOrCreateUserAgentID(context.Background(), s.dbRW, ua)
	}
	accessID, err := s.dbRW.GetQueries().CreateStaffAccess(context.Background(), queries.CreateStaffAccessParams{
		StaffID:     staff.ID,
		UseragentID: useragentID,
	})
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
	} else {
		s.sessionManager.Put(ctx, SessionStaffAccessID, accessID)
	}

	if f.LocationLat != "" && f.LocationLng != "" {
		SetLocation(ctx, s.sessionManager, f.LocationLat, f.LocationLng)
	}

	switch enums.ParseStaffUserTypeToEnum(staff.UserType) {
	case enums.STAFF_USER_TYPE_SUPERUSER:
		redirectHX(w, r, utils.URL(superuserPage))
	case enums.STAFF_USER_TYPE_STAFF:
		redirectHX(w, r, utils.URL(staffPage))
	default:
		logs.Log().Warn(logtag, zap.String("got unhandled", staff.UserType))
		redirectHX(w, r, utils.URL(page))
	}
}

func (s *Server) adminLogoutHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Logout Handler]"
	ctx := r.Context()

	staffID := s.sessionManager.GetString(ctx, SessionStaffID)
	accessID := s.sessionManager.GetInt64(ctx, SessionStaffAccessID)
	if accessID != 0 {
		_, err := s.dbRW.GetQueries().UpdateStaffAccessLogout(ctx, accessID)
		if err != nil {
			logs.LogCtx(ctx).Error(logtag, zap.Int64("staff_access_id", accessID), zap.Error(err))
		}
	}

	if staffID != "" {
		if err := s.services.staffLog.CreateLog(ctx, staffID, constants.ActionLogout, constants.ModuleStaff, "success", nil); err != nil {
			logs.LogCtx(ctx).Warn(logtag, zap.Error(err))
		}
	}

	if err := s.sessionManager.Destroy(ctx); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
	}

	redirectHXLogin(w, r)
}
