package components

import (
	"cchoice/cmd/web/components/svg"
	"cchoice/cmd/web/models"
	"cchoice/internal/enums"
)

func SuperuserNavSections() []models.StaffNavSection {
	return []models.StaffNavSection{
		{
			Title: "People",
			Cards: []models.StaffCard{
				{Link: "/admin/profile", Title: "Profile"},
				{Link: "/admin/superuser/attendance", Title: "Attendance", Description: "Clock-in records and corrections"},
				{Link: "/admin/time-off", Title: "Leave Management", Description: "Approve requests and adjust credits"},
				{Link: "/admin/holidays", Title: "Holidays", Description: "Philippines holiday calendar for payroll"},
				{Link: "/admin/superuser/staffs", Title: "Employees"},
				{Link: "/admin/superuser/staffs/create", Title: "Add Employee", Description: "Accounts, roles, and permissions"},
			},
		},
		{
			Title: "Sales",
			Cards: []models.StaffCard{
				{Link: "/admin/orders", Title: "Manage Orders", Description: "Status, payments, and fulfillment"},
				{Link: "/admin/quotations", Title: "Manage Quotations", Description: "Customer quote requests awaiting approval"},
				{Link: "/admin/invoices", Title: "Invoices", Description: "Billing documents and PDF export"},
				{Link: "/admin/superuser/customers", Title: "Customers"},
				{Link: "/admin/cpoints/generate", Title: "Generate C-Points", Description: "Manual loyalty points for a customer"},
			},
		},
		{
			Title: "Catalog",
			Cards: []models.StaffCard{
				{Link: "/admin/superuser/products", Title: "Manage Products", Description: "Drafts, pricing, and publishing"},
				{Link: "/admin/superuser/products/create", Title: "Create Product"},
				{Link: "/admin/product-inventories", Title: "Manage Product Inventories", Description: "On-hand stock by SKU"},
				{Link: "/admin/brands", Title: "Manage Brands"},
				{Link: "/admin/categories", Title: "Manage Categories"},
				{Link: "/admin/promos", Title: "Manage Promos", Description: "Homepage banners and sale windows"},
			},
		},
		{
			Title: "Marketing",
			Cards: []models.StaffCard{
				{Link: "/admin/tracked-links", Title: "Tracked Links", Description: "Campaign URLs with click metrics"},
				{Link: "/admin/themes", Title: "Manage Themes", Description: "Seasonal shop colors and assets"},
				{Link: "/admin/memos", Title: "Manage Memos", Description: "Staff notices with read receipts"},
			},
		},
		{
			Title: "System",
			Cards: []models.StaffCard{
				{Link: "/admin/exports", Title: "Exports", Description: "Download attendance, orders, and catalog data"},
				{Link: "/admin/imports", Title: "Imports", Description: "Bulk product updates from spreadsheet"},
				{Link: "/admin/superuser/logs", Title: "Staff Logs", Description: "Audit trail of admin actions"},
				{Link: "/admin/superuser/envs", Title: "Envs", Description: "Runtime configuration (read-only)"},
			},
		},
	}
}

func StaffNavSections(roles []enums.StaffRole) []models.StaffNavSection {
	selfServe := []models.StaffCard{
		{Link: "/admin/staff/attendance", Title: "Attendance"},
		{Link: "/admin/staff/time-off", Title: "Leave", Description: "Request sick leave, vacation, or absence"},
		{Link: "/admin/profile", Title: "Profile"},
	}
	extra := filterStaffCardsByRole(roles)
	roleCards := make([]models.StaffCard, 0, len(extra))
	for _, c := range extra {
		c.Icon = svg.Document("")
		roleCards = append(roleCards, c)
	}
	return []models.StaffNavSection{
		{Title: "Your work", Cards: selfServe},
		{Title: "Assigned tools", Cards: roleCards},
	}
}