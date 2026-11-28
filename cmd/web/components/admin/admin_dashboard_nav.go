package components

import (
	"cchoice/cmd/web/components/svg"
	"cchoice/cmd/web/models"
	"cchoice/internal/enums"
)

const dashIcon = "text-primary"

func SuperuserNavSections() []models.StaffNavSection {
	return []models.StaffNavSection{
		{
			Title: "People",
			Cards: []models.StaffCard{
				{Link: "/admin/profile", Title: "Profile", Icon: svg.User(dashIcon)},
				{Link: "/admin/superuser/attendance", Title: "Attendance", Icon: svg.Clock(dashIcon)},
				{Link: "/admin/time-off", Title: "Leave Management", Icon: svg.Check(dashIcon)},
				{Link: "/admin/holidays", Title: "Holidays", Icon: svg.Calendar(dashIcon)},
				{Link: "/admin/superuser/staffs", Title: "Employees", Icon: svg.People(dashIcon)},
				{Link: "/admin/superuser/staffs/create", Title: "Add Employee", Icon: svg.UserPlus(dashIcon)},
			},
		},
		{
			Title: "Sales",
			Cards: []models.StaffCard{
				{Link: "/admin/orders", Title: "Manage Orders", Icon: svg.Cart("", dashIcon)},
				{Link: "/admin/quotations", Title: "Manage Quotations", Icon: svg.ClipboardDocument(dashIcon)},
				{Link: "/admin/invoices", Title: "Invoices", Icon: svg.Receipt(dashIcon)},
				{Link: "/admin/superuser/customers", Title: "Customers", Icon: svg.Group(dashIcon)},
				{Link: "/admin/cpoints/generate", Title: "Generate C-Points", Icon: svg.Lightning(dashIcon)},
			},
		},
		{
			Title: "Catalog",
			Cards: []models.StaffCard{
				{Link: "/admin/superuser/products", Title: "Manage Products", Icon: svg.MenuLines(dashIcon)},
				{Link: "/admin/superuser/products/create", Title: "Create Product", Icon: svg.PlusIcon(dashIcon)},
				{Link: "/admin/product-inventories", Title: "Manage Product Inventories", Icon: svg.ArchiveBox(dashIcon)},
				{Link: "/admin/brands", Title: "Manage Brands", Icon: svg.Building(dashIcon)},
				{Link: "/admin/categories", Title: "Manage Categories", Icon: svg.Shop(dashIcon)},
				{Link: "/admin/promos", Title: "Manage Promos", Icon: svg.Tag(dashIcon)},
			},
		},
		{
			Title: "Marketing",
			Cards: []models.StaffCard{
				{Link: "/admin/tracked-links", Title: "Tracked Links", Icon: svg.Link(dashIcon)},
				{Link: "/admin/themes", Title: "Manage Themes", Icon: svg.Gear(dashIcon)},
				{Link: "/admin/memos", Title: "Manage Memos", Icon: svg.Envelope(dashIcon)},
			},
		},
		{
			Title: "System",
			Cards: []models.StaffCard{
				{Link: "/admin/exports", Title: "Exports", Icon: svg.ArrowDownTray(dashIcon)},
				{Link: "/admin/imports", Title: "Imports", Icon: svg.ArrowUpTray(dashIcon)},
				{Link: "/admin/superuser/logs", Title: "Staff Logs", Icon: svg.Search("", dashIcon)},
				{Link: "/admin/superuser/envs", Title: "Envs", Icon: svg.CommandLine(dashIcon)},
			},
		},
	}
}

func StaffNavSections(roles []enums.StaffRole) []models.StaffNavSection {
	selfServe := []models.StaffCard{
		{Link: "/admin/staff/attendance", Title: "Attendance", Icon: svg.Clock(dashIcon)},
		{Link: "/admin/staff/time-off", Title: "Leave", Icon: svg.Calendar(dashIcon)},
		{Link: "/admin/profile", Title: "Profile", Icon: svg.User(dashIcon)},
	}
	roleCards := filterStaffCardsByRole(roles)
	return []models.StaffNavSection{
		{Title: "Your work", Cards: selfServe},
		{Title: "Assigned tools", Cards: roleCards},
	}
}