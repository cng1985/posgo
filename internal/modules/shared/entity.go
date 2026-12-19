package shared

import "time"

type User struct {
	ID              int
	Name            string `gorm:"size:128;uniqueIndex"`
	Hash            string `json:"-"`
	Admin, Disabled bool
}
type Session struct {
	Token   string `gorm:"size:128;primaryKey"`
	UserID  int
	Expires time.Time
}
type SKU struct {
	ID                int
	Name              string `gorm:"size:128;uniqueIndex:variant"`
	Spec              string `gorm:"size:128;uniqueIndex:variant"`
	Code              string `gorm:"size:128;uniqueIndex"`
	Category          string
	Price, Stock, Pic int
	Hidden            bool
}
type Member struct {
	ID    int
	Name  string
	Phone string `gorm:"size:128;uniqueIndex"`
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
	Ticket                                   string `gorm:"size:128;uniqueIndex"`
	At                                       time.Time
	Staff, Method, Note                      string
	ShiftID, MemberID, Discount, Total, Paid int
	Lines                                    []Line `gorm:"serializer:json"`
	Refund                                   *time.Time
	By, Reason                               string
}
type Log struct {
	ID                                 int
	At                                 time.Time
	Staff, Action, Detail              string
	RequestID                          string `gorm:"size:64;index"`
	Permission, Target, Result, Reason string
	ActorID                            int
}
type Movement struct {
	ID                  int
	SKU                 int `gorm:"index"`
	Code, Staff, Reason string
	Delta, Balance      int
	At                  time.Time
}
