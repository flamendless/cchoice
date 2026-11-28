package components

import (
	"slices"

	"cchoice/cmd/web/components/svg"
	"cchoice/cmd/web/models"
	"cchoice/internal/enums"
)

var staffCardsWithRoles = []struct {
	Card         models.StaffCard
	AllowedRole  enums.StaffRole
	AllowedRoles []enums.StaffRole
}{
	{Card: models.StaffCard{
		Link:        "/admin/superuser/products/create",
		Title:       "Create Product",
		Icon:        svg.Plus(),
	}, AllowedRole: enums.STAFF_ROLE_CREATE_PRODUCT},
	{Card: models.StaffCard{
		Link:        "/admin/cpoints/generate",
		Title:       "Generate C-Points",
		Description: "Manual loyalty points for a customer",
		Icon:        svg.Lightning("text-primary"),
	}, AllowedRole: enums.STAFF_ROLE_CREATE_CPOINTS},
	{Card: models.StaffCard{
		Link:        "/admin/holidays",
		Title:       "Holidays",
		Description: "Philippines holiday calendar for payroll",
		Icon:        svg.Calendar("text-primary"),
	}, AllowedRole: enums.STAFF_ROLE_MANAGE_HOLIDAYS},
	{Card: models.StaffCard{
		Link:        "/admin/time-off",
		Title:       "Leave Management",
		Description: "Approve requests and adjust credits",
		Icon:        svg.Calendar("text-primary"),
	}, AllowedRole: enums.STAFF_ROLE_MANAGE_TIME_OFF},
	{
		Card: models.StaffCard{
			Link:        "/admin/promos",
			Title:       "Manage Promos",
			Description: "Homepage banners and sale windows",
			Icon:        svg.Lightning("text-primary"),
		},
		AllowedRole: enums.STAFF_ROLE_MANAGE_PROMOS,
	},
	{Card: models.StaffCard{
		Link:        "/admin/tracked-links",
		Title:       "Tracked Links",
		Description: "Campaign URLs with click metrics",
		Icon:        svg.Link("text-primary"),
	}, AllowedRole: enums.STAFF_ROLE_MANAGE_TRACKED_LINKS},
	{Card: models.StaffCard{
		Link:        "/admin/themes",
		Title:       "Manage Themes",
		Description: "Seasonal shop colors and assets",
		Icon:        svg.Gear("text-primary"),
	}, AllowedRole: enums.STAFF_ROLE_MANAGE_THEMES},
	{
		Card: models.StaffCard{
			Link:        "/admin/memos",
			Title:       "Manage Memos",
			Description: "Staff notices with read receipts",
			Icon:        svg.Document("text-primary"),
		},
		AllowedRole: enums.STAFF_ROLE_MANAGE_MEMO,
	},
	{
		Card: models.StaffCard{
			Link:        "/admin/product-inventories",
			Title:       "Manage Product Inventories",
			Description: "On-hand stock by SKU",
			Icon:        svg.MenuLines("text-primary"),
		},
		AllowedRole: enums.STAFF_ROLE_MANAGE_PRODUCT_INVENTORIES,
	},
	{
		Card: models.StaffCard{Link: "/admin/products", Title: "Edit Products", Description: "Draft listings before publish", Icon: svg.MenuLines("text-primary")},
		AllowedRole: enums.STAFF_ROLE_EDIT_PRODUCTS,
	},
	{
		Card: models.StaffCard{Link: "/admin/superuser/products", Title: "Manage Products", Description: "Publish workflow and live catalog", Icon: svg.MenuLines("text-primary")},
		AllowedRole: enums.STAFF_ROLE_PUBLISH_PRODUCTS,
	},
	{
		Card: models.StaffCard{Link: "/admin/categories", Title: "Manage Categories", Icon: svg.Building("text-primary")},
		AllowedRole: enums.STAFF_ROLE_MANAGE_CATEGORIES,
	},
	{
		Card: models.StaffCard{Link: "/admin/orders", Title: "Manage Orders", Description: "Status, payments, and fulfillment", Icon: svg.Cart("", "text-primary")},
		AllowedRole: enums.STAFF_ROLE_MANAGE_ORDERS,
	},
	{
		Card: models.StaffCard{Link: "/admin/quotations", Title: "Manage Quotations", Description: "Customer quote requests awaiting approval", Icon: svg.Document("text-primary")},
		AllowedRole: enums.STAFF_ROLE_MANAGE_QUOTATIONS,
	},
	{
		Card: models.StaffCard{Link: "/admin/invoices", Title: "Invoices", Description: "Billing documents and PDF export", Icon: svg.Document("text-primary")},
		AllowedRoles: []enums.StaffRole{
			enums.STAFF_ROLE_MANAGE_INVOICES,
			enums.STAFF_ROLE_CREATE_INVOICE,
			enums.STAFF_ROLE_MANAGE_DELIVERY_RECEIPTS,
			enums.STAFF_ROLE_CREATE_DELIVERY_RECEIPT,
			enums.STAFF_ROLE_MANAGE_COLLECTION_RECEIPTS,
			enums.STAFF_ROLE_CREATE_COLLECTION_RECEIPT,
		},
	},
	{
		Card: models.StaffCard{Link: "/admin/imports", Title: "Imports", Description: "Bulk product updates from spreadsheet", Icon: svg.Document("text-primary")},
		AllowedRole: enums.STAFF_ROLE_EDIT_PRODUCTS,
	},
	{
		Card: models.StaffCard{Link: "/admin/exports", Title: "Exports", Description: "Download attendance, orders, and catalog data", Icon: svg.Document("text-primary")},
		AllowedRole: enums.STAFF_ROLE_EXPORTS,
	},
}

func filterStaffCardsByRole(roles []enums.StaffRole) []models.StaffCard {
	result := make([]models.StaffCard, 0, len(staffCardsWithRoles))
	for _, card := range staffCardsWithRoles {
		if len(card.AllowedRoles) > 0 {
			for _, allowed := range card.AllowedRoles {
				if slices.Contains(roles, allowed) {
					result = append(result, card.Card)
					break
				}
			}
			continue
		}
		if slices.Contains(roles, card.AllowedRole) {
			result = append(result, card.Card)
		}
	}
	return result
}