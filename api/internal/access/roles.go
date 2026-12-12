// Package access decides who may do what. The six roles and the permission matrix are fixed in code (spec 01);
// the API checks them on every request, so hiding a menu item is never the only protection.
package access

import "slices"

type Role string

const (
	Owner        Role = "owner"
	Manager      Role = "manager"
	FrontDesk    Role = "front_desk"
	Revenue      Role = "revenue"
	Housekeeping Role = "housekeeping"
	Kitchen      Role = "kitchen"
)

var AllRoles = []Role{Owner, Manager, FrontDesk, Revenue, Housekeeping, Kitchen}

type Permission string

const (
	ReservationsView    Permission = "reservations.view"
	ReservationsEdit    Permission = "reservations.edit"
	CheckIn             Permission = "checkin"
	GuestContactView    Permission = "guests.contact.view"
	GuestsManage        Permission = "guests.manage"
	PaymentsTake        Permission = "payments.take"
	RefundsRequest      Permission = "refunds.request"
	RefundsApprove      Permission = "refunds.approve"
	RatesApprove        Permission = "rates.approve"
	RatesEdit           Permission = "rates.edit"
	ChannelsManage      Permission = "channels.manage"
	HousekeepingView    Permission = "housekeeping.view"
	HousekeepingUpdate  Permission = "housekeeping.update"
	StopSelling         Permission = "housekeeping.stop_selling"
	IssuesReport        Permission = "issues.report"
	LostFoundEdit       Permission = "lostfound.edit"
	ExtrasManage        Permission = "extras.manage"
	ReportsView         Permission = "reports.view"
	ReportsRevenueView  Permission = "reports.revenue.view"
	UsersManage         Permission = "users.manage"
	OwnersManage        Permission = "owners.manage"
	PaymentsConfigure   Permission = "payments.configure"
	BrandingConfigure   Permission = "branding.configure"
	SalesChannelsManage Permission = "saleschannels.manage"
	AuditView           Permission = "audit.view"
	ProfitManage        Permission = "profit.manage"
	DutyClock           Permission = "duty.clock"
	DutyManage          Permission = "duty.manage"
	TeamView            Permission = "team.view"
	TeamAssign          Permission = "team.assign"
	ScheduleManage      Permission = "schedule.manage"

	// Meals and kitchen. The kitchen never gets a permission that reaches guests or selling prices.
	KitchenView  Permission = "kitchen.view"
	KitchenClose Permission = "kitchen.close"
	DishesView   Permission = "dishes.view"
	DishesEdit   Permission = "dishes.edit"
	BuyingUse    Permission = "buying.use"
	OrdersView   Permission = "orders.view"
	OrdersEdit   Permission = "orders.edit"
	MealsSetup   Permission = "meals.setup"
	BudgetView   Permission = "budget.view"
	BudgetEdit   Permission = "budget.edit"
	FoodApprove  Permission = "food.approve"
	RoomsEdit    Permission = "rooms.edit"
)

// matrix lists, for each permission, the roles that have it. It is spec 01's table.
var matrix = map[Permission][]Role{
	ReservationsView:    {Owner, Manager, FrontDesk, Revenue},
	ReservationsEdit:    {Owner, Manager, FrontDesk},
	CheckIn:             {Owner, Manager, FrontDesk},
	GuestContactView:    {Owner, Manager, FrontDesk},
	GuestsManage:        {Owner, Manager},
	PaymentsTake:        {Owner, Manager, FrontDesk},
	RefundsRequest:      {Owner, Manager, FrontDesk},
	RefundsApprove:      {Owner, Manager},
	RatesApprove:        {Owner, Manager},
	RatesEdit:           {Owner, Manager, Revenue},
	ChannelsManage:      {Owner, Manager, Revenue},
	HousekeepingView:    {Owner, Manager, FrontDesk, Housekeeping},
	HousekeepingUpdate:  {Owner, Manager, Housekeeping},
	StopSelling:         {Owner, Manager, FrontDesk, Housekeeping},
	IssuesReport:        {Owner, Manager, FrontDesk, Housekeeping},
	LostFoundEdit:       {Owner, Manager, FrontDesk, Housekeeping},
	ExtrasManage:        {Owner, Manager},
	ReportsView:         {Owner, Manager},
	ReportsRevenueView:  {Owner, Manager, Revenue},
	UsersManage:         {Owner, Manager},
	OwnersManage:        {Owner},
	PaymentsConfigure:   {Owner},
	BrandingConfigure:   {Owner},
	SalesChannelsManage: {Owner, Manager},
	TeamView:            {Owner, Manager, FrontDesk},
	TeamAssign:          {Owner, Manager},
	AuditView:           {Owner, Manager},
	ProfitManage:        {Owner},
	DutyClock:           {Owner, Manager, FrontDesk, Revenue, Housekeeping, Kitchen},
	DutyManage:          {Owner, Manager},
	ScheduleManage:      {Owner, Manager},

	KitchenView:  {Owner, Manager, FrontDesk, Kitchen},
	KitchenClose: {Owner, Manager, Kitchen},
	DishesView:   {Owner, Manager, FrontDesk, Kitchen},
	DishesEdit:   {Owner, Manager, Kitchen},
	BuyingUse:    {Owner, Manager, Kitchen},
	OrdersView:   {Owner, Manager, FrontDesk},
	OrdersEdit:   {Owner, Manager, FrontDesk},
	MealsSetup:   {Owner, Manager},
	BudgetView:   {Owner, Manager},
	BudgetEdit:   {Owner},
	FoodApprove:  {Owner, Manager},
	RoomsEdit:    {Owner, Manager},
}

var AllPermissions = func() []Permission {
	out := make([]Permission, 0, len(matrix))
	for p := range matrix {
		out = append(out, p)
	}
	slices.Sort(out)
	return out
}()

// Can reports whether a role has a permission. An unknown role or permission can do nothing.
func Can(r Role, p Permission) bool { return slices.Contains(matrix[p], r) }

func validRole(s string) bool { return slices.Contains(AllRoles, Role(s)) }
