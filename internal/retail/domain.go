package retail

import "time"

type User struct {
	ID              int
	Name            string `gorm:"uniqueIndex"`
	Hash            string `json:"-"`
	Admin, Disabled bool
}
type Session struct {
	Token   string `gorm:"primaryKey"`
	UserID  int
	Expires time.Time
}
type SKU struct {
	ID                int
	Name              string `gorm:"uniqueIndex:variant"`
	Spec              string `gorm:"uniqueIndex:variant"`
	Code              string `gorm:"uniqueIndex"`
	Category          string
	Price, Stock, Pic int
	Hidden            bool
}
type Member struct {
	ID    int
	Name  string
	Phone string `gorm:"uniqueIndex"`
}
type Shift struct {
	ID                         int
	Staff                      string
	Start                      time.Time
	End                        *time.Time
	Opening, Cash, Net, Actual int
}
type Line struct {
	ID, Qty, Price, Pic int
	Name, Spec, Code    string
}
type Order struct {
	ID                                       int
	Ticket                                   string `gorm:"uniqueIndex"`
	At                                       time.Time
	Staff, Method, Note                      string
	ShiftID, MemberID, Discount, Total, Paid int
	Lines                                    []Line `gorm:"serializer:json"`
	Refund                                   *time.Time
	By, Reason                               string
}
type Log struct {
	ID                    int
	At                    time.Time
	Staff, Action, Detail string
}
type State struct {
	Me       User
	Demo     bool
	Products []SKU
	Members  []Member
	Orders   []Order
	Shifts   []Shift
	Users    []User
	Logs     []Log
}
type Request struct {
	ID, Opening, Actual, Delta, MemberID, Discount, Paid, Total int
	Name, Phone, Password, Method, Ticket, Note                 string
	Admin                                                       bool
	Items                                                       []Line
	Product                                                     SKU
}

type Movement struct {
	ID                  int
	SKU                 int `gorm:"index"`
	Code, Staff, Reason string
	Delta, Balance      int
	At                  time.Time
}
