package app

import (
	"github.com/cng1985/posgo/internal/modules/shared"
	"os"
	"path/filepath"
	"testing"
)

func TestOfflineRestoreAndReplay(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "source.db")
	r, e := Open(path, "", true)
	if e != nil {
		t.Fatal(e)
	}
	var u User
	if e = r.DB.Where("name = ?", "小林").First(&u).Error; e != nil {
		t.Fatal(e)
	}
	x := Request{Ticket: "backup-test", Method: "现金", Paid: 1000, Total: 890, Items: []Line{{ID: 1, Price: 890, Qty: 1}}}
	id, e := r.write(u, "sale", x)
	if e != nil {
		t.Fatal(e)
	}
	if e = r.DB.Where("1=1").Delete(&shared.Session{}).Error; e != nil {
		t.Fatal(e)
	}
	db, _ := r.DB.DB()
	if e = db.Close(); e != nil {
		t.Fatal(e)
	}
	copy, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	restored := filepath.Join(dir, "restored.db")
	if e = os.WriteFile(restored, copy, 0600); e != nil {
		t.Fatal(e)
	}
	r, e = Open(restored, "", true)
	if e != nil {
		t.Fatal(e)
	}
	pool, _ := r.DB.DB()
	defer pool.Close()
	if got, e := r.write(u, "sale", x); e != nil || got != id {
		t.Fatal(got, e)
	}
	s, e := r.state(u)
	if e != nil || len(s.Orders) != 1 || s.Products[0].Stock != 19 {
		t.Fatal(e)
	}
}
