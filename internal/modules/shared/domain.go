package shared

type State struct {
	PaymentMethods []string
	Me             User
	Demo           bool
	Products       []SKU
	Members        []Member
	Orders         []Order
	Shifts         []Shift
	Users          []User
	Logs           []Log
}
