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
		Link:  "/admin/superuser/products/create",
		Title: "Create Product",
		Icon:  svg.PlusIcon(dashIcon),
	}, AllowedRole: enums.STAFF_ROLE_CREATE_PRODUCT},
	{Card: models.StaffCard{
		Link:  "/admin/cpoints/generate",
		Title: "Generate C-Points",
		Icon:  svg.Lightning(dashIcon),
	}, AllowedRole: enums.STAFF_ROLE_CREATE_CPOINTS},
	{Card: models.StaffCard{
		Link:  "/admin/holidays",
		Title: "Holidays",
		Icon:  svg.Calendar(dashIcon),
	}, AllowedRole: enums.STAFF_ROLE_MANAGE_HOLIDAYS},
	{Card: models.StaffCard{
		Link:  "/admin/time-off",
		Title: "Leave Management",
		Icon:  svg.Check(dashIcon),
	}, AllowedRole: enums.STAFF_ROLE_MANAGE_TIME_OFF},
	{
		Card: models.StaffCard{
			Link:  "/admin/promos",
			Title: "Manage Promos",
			Icon:  svg.Tag(dashIcon),
		},
		AllowedRole: enums.STAFF_ROLE_MANAGE_PROMOS,
	},
	{Card: models.StaffCard{
		Link:  "/admin/tracked-links",
		Title: "Tracked Links",
		Icon:  svg.Link(dashIcon),
	}, AllowedRole: enums.STAFF_ROLE_MANAGE_TRACKED_LINKS},
	{Card: models.StaffCard{
		Link:  "/admin/themes",
		Title: "Manage Themes",
		Icon:  svg.Gear(dashIcon),
	}, AllowedRole: enums.STAFF_ROLE_MANAGE_THEMES},
	{
		Card: models.StaffCard{
			Link:  "/admin/memos",
			Title: "Manage Memos",
			Icon:  svg.Envelope(dashIcon),
		},
		AllowedRole: enums.STAFF_ROLE_MANAGE_MEMO,
	},
	{
		Card: models.StaffCard{
			Link:  "/admin/product-inventories",
			Title: "Manage Product Inventories",
			Icon:  svg.ArchiveBox(dashIcon),
		},
		AllowedRole: enums.STAFF_ROLE_MANAGE_PRODUCT_INVENTORIES,
	},
	{
		Card: models.StaffCard{Link: "/admin/products", Title: "Edit Products", Icon: svg.Document(dashIcon)},
		AllowedRole: enums.STAFF_ROLE_EDIT_PRODUCTS,
	},
	{
		Card: models.StaffCard{Link: "/admin/superuser/products", Title: "Manage Products", Icon: svg.MenuLines(dashIcon)},
		AllowedRole: enums.STAFF_ROLE_PUBLISH_PRODUCTS,
	},
	{
		Card: models.StaffCard{Link: "/admin/categories", Title: "Manage Categories", Icon: svg.Shop(dashIcon)},
		AllowedRole: enums.STAFF_ROLE_MANAGE_CATEGORIES,
	},
	{
		Card: models.StaffCard{Link: "/admin/orders", Title: "Manage Orders", Icon: svg.Cart("", dashIcon)},
		AllowedRole: enums.STAFF_ROLE_MANAGE_ORDERS,
	},
	{
		Card: models.StaffCard{Link: "/admin/quotations", Title: "Manage Quotations", Icon: svg.ClipboardDocument(dashIcon)},
		AllowedRole: enums.STAFF_ROLE_MANAGE_QUOTATIONS,
	},
	{
		Card: models.StaffCard{Link: "/admin/invoices", Title: "Invoices", Icon: svg.Receipt(dashIcon)},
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
		Card: models.StaffCard{Link: "/admin/imports", Title: "Imports", Icon: svg.ArrowUpTray(dashIcon)},
		AllowedRole: enums.STAFF_ROLE_EDIT_PRODUCTS,
	},
	{
		Card: models.StaffCard{Link: "/admin/exports", Title: "Exports", Icon: svg.ArrowDownTray(dashIcon)},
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