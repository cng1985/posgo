package app

import (
	"fmt"
	"github.com/cng1985/posgo/internal/modules/promotion"
	"github.com/cng1985/posgo/internal/modules/shared"
	"github.com/cng1985/posgo/internal/platform/config"
	"github.com/cng1985/posgo/internal/platform/database"
	"github.com/cng1985/posgo/internal/platform/response"
	"github.com/cng1985/posgo/migrations"
	"os"
	"testing"
)

func TestNetworkDatabase(t *testing.T) {
	if os.Getenv("POSGO_DISPOSABLE_DB") != "1" {
		t.Skip("requires dedicated empty container")
	}
	driver := os.Getenv("POSGO_TEST_DRIVER")
	c := &config.Config{Demo: true}
	c.Database.Driver = driver
	c.Database.DSN = os.Getenv("POSGO_TEST_DSN")
	if c.Database.DSN == "" {
		t.Fatal("test DSN required")
	}
	db, e := database.Open(c.Database)
	if e != nil {
		t.Fatal(e)
	}
	pool, _ := db.DB()
	defer pool.Close()
	tables, err := db.Migrator().GetTables()
	if err != nil || len(tables) != 0 {
		t.Fatal("refusing nonempty database", err)
	}
	r, e := harness(c, "", true)
	if e != nil {
		t.Fatal(e)
	}
	sql, _ := r.DB.DB()
	defer sql.Close()
	if e = migrations.Apply(r.DB); e != nil {
		t.Fatal(e)
	}
	var u User
	if e = r.DB.Where("name = ?", "小林").First(&u).Error; e != nil {
		t.Fatal(e)
	}
	ch := make(chan error, 25)
	for i := range 25 {
		go func() {
			_, err := r.write(u, "sale", Request{Ticket: fmt.Sprintf("sale-%06d", i), Method: "现金", Paid: 1000, Total: 890, Items: []Line{{ID: 1, Qty: 1, Price: 890}}})
			ch <- err
		}()
	}
	n := 0
	var last error
	for range 25 {
		if e := <-ch; e == nil {
			n++
		} else {
			last = e
		}
	}
	s, e := r.state(u)
	if e != nil || n != 20 || len(s.Orders) != 20 || s.Products[0].Stock != 0 {
		t.Fatal(n, e, last)
	}
	if _, e = r.write(u, "refund", Request{ID: s.Orders[0].ID, Note: "验收"}); e != nil {
		t.Fatal(e)
	}
	var p shared.SKU
	if err = r.DB.First(&p, 1).Error; err != nil || p.Stock != 1 {
		t.Fatal("refund inventory", err)
	}
	var out response.Response[int]
	a := campaign("voucher", promotion.Tier{Min: 500, Value: 100})
	if e = r.call(adminUser(t, r), "promotions/save", a, &out); e != nil {
		t.Fatal(e)
	}
	q, sale := quoted(t, r, u, promotion.QuoteRequest{Method: "现金", Items: []Line{{ID: 1, Qty: 1, Price: 890}}}, "promo-network")
	if q.Result.Issued != 100 {
		t.Fatal(q)
	}
	if e = r.call(u, "sale", sale, &out); e != nil {
		t.Fatal(e)
	}
	if _, e = r.write(u, "refund", Request{ID: out.Data, Note: "撤回赠券"}); e != nil {
		t.Fatal(e)
	}
	p.ID = 0
	if r.DB.Create(&p).Error == nil {
		t.Fatal("missing unique constraint")
	}
}
