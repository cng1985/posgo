package retail

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
)

func fixture(t *testing.T) (*Repository, User, Request) {
	t.Helper()
	r, e := Open(":memory:", "", true)
	if e != nil {
		t.Fatal(e)
	}
	db, _ := r.DB.DB()
	t.Cleanup(func() { db.Close() })
	var u User
	if err := r.DB.Where("name = ?", "小林").First(&u).Error; err != nil {
		t.Fatal(err)
	}
	return r, u, Request{Ticket: "test-1234", Method: "现金", Paid: 1000, Total: 890, Items: []Line{{ID: 1, Qty: 1, Price: 890}}}
}
func TestSaleRefund(t *testing.T) {
	r, u, x := fixture(t)
	id, e := r.write(u, "sale", x)
	if e != nil {
		t.Fatal(e)
	}
	if got, e := r.write(u, "sale", x); e != nil || got != id {
		t.Fatal("retry", got, e)
	}
	x.Paid++
	if _, e = r.write(u, "sale", x); e == nil {
		t.Fatal("accepted changed retry")
	}
	s, e := r.state(u)
	if e != nil || len(s.Orders) != 1 || s.Products[0].Stock != 19 || s.Shifts[0].Cash != 890 {
		t.Fatal("incorrect sale", e)
	}
	refund := Request{ID: id, Note: "退货"}
	if _, e = r.write(u, "refund", refund); e != nil {
		t.Fatal(e)
	}
	if _, e = r.write(u, "refund", refund); e == nil {
		t.Fatal("duplicate refund")
	}
	s, e = r.state(u)
	if e != nil || s.Products[0].Stock != 20 || s.Shifts[0].Cash != 0 || s.Orders[0].Refund == nil {
		t.Fatal("incorrect refund", e)
	}
}
func TestRollback(t *testing.T) {
	r, u, x := fixture(t)
	x.Items = append(x.Items, Line{ID: 2, Price: 580, Qty: 100})
	if _, err := r.write(u, "sale", x); err == nil {
		t.Fatal("oversell")
	}
	x.Items = x.Items[:1]
	x.Total = 1
	if _, err := r.write(u, "sale", x); err == nil {
		t.Fatal("forged price")
	}
	s, e := r.state(u)
	if e != nil || s.Products[0].Stock != 20 || len(s.Orders) > 0 || s.Shifts[0].Cash != 0 {
		t.Fatal("partial sale")
	}
}
func TestConcurrentSales(t *testing.T) {
	r, u, x := fixture(t)
	results := make(chan error, 25)
	for i := range 25 {
		go func(a Request) { a.Ticket = fmt.Sprintf("order-%06d", i); _, e := r.write(u, "sale", a); results <- e }(x)
	}
	n := 0
	for range 25 {
		if <-results == nil {
			n++
		}
	}
	s, e := r.state(u)
	if e != nil || n != 20 || s.Products[0].Stock != 0 || len(s.Orders) != 20 || s.Shifts[0].Net != 17800 {
		t.Fatalf("sold %d orders, error %v", n, e)
	}
}
func TestMemberShift(t *testing.T) {
	r, u, x := fixture(t)
	id, e := r.write(u, "member", Request{Name: "test", Phone: "13800000000"})
	if e != nil {
		t.Fatal(e)
	}
	x.MemberID = id
	x.Total = 846
	x.Method = "微信"
	x.Paid = 846
	if _, e = r.write(u, "sale", x); e != nil {
		t.Fatal(e)
	}
	if _, e = r.write(u, "close", Request{ID: 1}); e != nil {
		t.Fatal(e)
	}
	if _, e = r.write(u, "refund", Request{ID: 1, Note: "退货"}); e == nil {
		t.Fatal("closed shift")
	}
	if _, e = r.write(u, "open", Request{Opening: 100}); e != nil {
		t.Fatal(e)
	}
	if _, e = r.write(u, "refund", Request{ID: 1, Note: "退货"}); e != nil {
		t.Fatal(e)
	}
	s, e := r.state(u)
	if e != nil || s.Shifts[0].Net != -846 || s.Shifts[0].Cash != 0 || s.Shifts[1].Net != 846 {
		t.Fatal("cross-shift refund")
	}
}
func TestAuthorization(t *testing.T) {
	r, u, _ := fixture(t)
	if _, err := r.write(u, "stock", Request{ID: 1, Delta: 1, Note: "禁止"}); err == nil {
		t.Fatal("unauthorized write")
	}
	router := r.Router()
	req := httptest.NewRequest("POST", "/api/admin/state", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != 401 {
		t.Fatal(w.Code)
	}
}

func TestInventoryHistory(t *testing.T) {
	r, u, x := fixture(t)
	var admin User
	if err := r.DB.Where("admin = ?", true).First(&admin).Error; err != nil {
		t.Fatal(err)
	}
	if _, e := r.write(admin, "stock", Request{ID: 1, Delta: 5, Note: "进货"}); e != nil {
		t.Fatal(e)
	}
	id, e := r.write(u, "sale", x)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = r.write(u, "refund", Request{ID: id, Note: "退货"}); e != nil {
		t.Fatal(e)
	}
	var m []Movement
	if e = r.DB.Order("id").Find(&m).Error; e != nil || len(m) != 3 || m[0].Balance != 25 || m[1].Balance != 24 || m[2].Balance != 25 {
		t.Fatalf("ledger %v %v", m, e)
	}
}

func TestLiveAuthentication(t *testing.T) {
	r, err := Open(":memory:", "test-only-pass", false)
	if err != nil {
		t.Fatal(err)
	}
	db, _ := r.DB.DB()
	defer db.Close()
	router := r.Router()
	call := func(op, body, cookie string, want int) string {
		t.Helper()
		req := httptest.NewRequest("POST", "/api/"+op, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Cookie", cookie)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s: got %d, expected %d", op, w.Code, want)
		}
		return strings.Split(w.Header().Get("Set-Cookie"), ";")[0]
	}
	call("demo", "{}", "", 401)
	call("admin/login", `{"Name":"admin","Password":"wrong"}`, "", 401)
	admin := call("admin/login", `{"Name":"admin","Password":"test-only-pass"}`, "", 200)
	call("admin/user", `{"Name":"staff","Password":"test-only-clerk"}`, admin, 200)
	clerk := call("login", `{"Name":"staff","Password":"test-only-clerk"}`, "", 200)
	call("admin/login", `{"Name":"staff","Password":"test-only-clerk"}`, "", 403)
	call("admin/state", "{}", strings.Replace(clerk, "posgo=", "posgoAdmin=", 1), 403)
	call("state", "{}", clerk, 200)
	call("admin/toggle", `{"ID":2}`, admin, 200)
	call("state", "{}", clerk, 401)
	call("admin/logout", "{}", admin, 200)
	call("admin/state", "{}", admin, 401)
}
