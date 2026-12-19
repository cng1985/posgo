package app

import (
	"fmt"
	"github.com/cng1985/posgo/internal/modules/shared"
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
	x.Method = "银行卡"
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

func TestPagination(t *testing.T) {
	r, u, _ := fixture(t)
	var page struct {
		Code        int
		Msg         string
		Data        []map[string]any
		Total, Page int
		Size        int `json:"page_size"`
	}
	for _, n := range []int{1, 50} {
		if e := r.call(u, "products/search", map[string]any{"page": n, "size": 1, "keyword": "苹果"}, &page); e != nil {
			t.Fatal(e)
		}
		if page.Code != 200 || page.Msg != "success" || page.Page != n || page.Size != 1 || page.Total != 2 || page.Data == nil {
			t.Fatal(page)
		}
		if n == 1 && (len(page.Data) != 1 || page.Data[0]["id"] != "1" || page.Data[0]["price"] != "8.90" || page.Data[0]["hidden"] != nil) {
			t.Fatal(page)
		}
		if n == 50 && len(page.Data) != 0 {
			t.Fatal(page)
		}
	}
	if e := r.call(u, "products/search", map[string]int{"size": 101}, &page); e == nil {
		t.Fatal("oversized page")
	}
}
func TestAuditAtomicity(t *testing.T) {
	r, u, x := fixture(t)
	if e := r.DB.Exec("CREATE TRIGGER reject_log BEFORE INSERT ON logs WHEN NEW.result='success' BEGIN SELECT RAISE(ABORT,'sensitive-db-detail'); END").Error; e != nil {
		t.Fatal(e)
	}
	if _, e := r.write(u, "sale", x); e == nil || strings.Contains(e.Error(), "sensitive-db-detail") {
		t.Fatal(e)
	}
	s, e := r.state(u)
	if e != nil || s.Products[0].Stock != 20 || len(s.Orders) != 0 || s.Shifts[0].Cash != 0 {
		t.Fatal("audit rollback failure", e)
	}
	if e := r.DB.Exec("DROP TRIGGER reject_log").Error; e != nil {
		t.Fatal(e)
	}
	if _, e := r.write(u, "sale", x); e != nil {
		t.Fatal(e)
	}
	if _, e := r.write(u, "stock", Request{ID: 1, Delta: 1, Note: "private"}); e == nil {
		t.Fatal("stock allowed")
	}
	var logs []shared.Log
	if e = r.DB.Order("id").Find(&logs).Error; e != nil || len(logs) != 3 {
		t.Fatal(e, len(logs))
	}
	for i, l := range logs {
		if l.RequestID == "" || l.ActorID != u.ID || l.Result != []string{"rollback", "success", "denied"}[i] || strings.Contains(l.Detail, "private") {
			t.Fatal(l)
		}
	}
}

func TestStockAuditOutcomes(t *testing.T) {
	r, u, _ := fixture(t)
	var admin User
	if e := r.DB.Where("admin = ?", true).First(&admin).Error; e != nil {
		t.Fatal(e)
	}
	x := Request{ID: 1, Delta: 5, Note: "not-for-audit"}
	if _, e := r.write(u, "stock", x); e == nil {
		t.Fatal("clerk should be denied")
	}
	if _, e := r.write(admin, "stock", x); e != nil {
		t.Fatal(e)
	}
	x.Delta = -26
	if _, e := r.write(admin, "stock", x); e == nil {
		t.Fatal("negative stock")
	}
	var logs []shared.Log
	if e := r.DB.Order("id").Find(&logs).Error; e != nil || len(logs) != 3 {
		t.Fatal(e, len(logs))
	}
	for i, l := range logs {
		if l.Result != []string{"denied", "success", "rollback"}[i] || l.Permission != "inventory:adjust" || l.RequestID == "" || strings.Contains(l.Detail, x.Note) {
			t.Fatal(l)
		}
		var n int64
		if e := r.DB.Model(&shared.Log{}).Where("request_id = ?", l.RequestID).Count(&n).Error; e != nil || n != 1 {
			t.Fatal(n, e)
		}
	}
}
