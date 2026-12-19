package app

import (
	"github.com/cng1985/posgo/internal/modules/shared"
	"github.com/cng1985/posgo/internal/platform/response"
	"testing"
)

func TestCustomerProfile(t *testing.T) {
	r, u, _ := fixture(t)
	id, err := r.write(u, "member", Request{Name: "小雨", Phone: "13800000001"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = r.write(u, "member", Request{Name: "同号", Phone: "13800000001"}); err == nil {
		t.Fatal("duplicate phone")
	}
	if err = r.DB.Model(&shared.Member{}).Where("id = ?", id).Update("points", 42).Error; err != nil {
		t.Fatal(err)
	}
	var out response.Response[int]
	x := map[string]any{"ID": id, "Version": 0, "Name": " 小雨 ", "Phone": "13800000002", "Points": 900, "Birthday": "2039-02-29", "Remark": "周末自取"}
	if r.call(u, "member/update", x, &out) == nil {
		t.Fatal("invalid birthday")
	}
	x["Birthday"] = "2000-02-29"
	if err = r.call(u, "member/update", x, &out); err != nil {
		t.Fatal(err)
	}
	x["Name"] = "旧记录"
	if r.call(adminUser(t, r), "member/update", x, &out) == nil {
		t.Fatal("stale edit")
	}
	s, err := r.state(u)
	if err != nil || len(s.Members) != 1 {
		t.Fatal(err)
	}
	m := s.Members[0]
	if m.ID != id || m.Name != "小雨" || m.Version != 1 || m.Phone != "13800000002" || m.Points != 42 || m.Birthday != "2000-02-29" || m.Remark != "周末自取" {
		t.Fatal(m)
	}
}
