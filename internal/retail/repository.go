package retail

import (
	"errors"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
	"regexp"
	"slices"
	"strings"
	"time"
)

type Repository struct {
	DB   *gorm.DB
	Demo bool
}

func Open(path, password string, demo bool) (*Repository, error) {
	db, e := gorm.Open(sqlite.Open(path), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent), TranslateError: true})
	if e != nil {
		return nil, e
	}
	sql, e := db.DB()
	if e != nil {
		return nil, e
	}
	sql.SetMaxOpenConns(1)
	if e = db.AutoMigrate(&User{}, &Session{}, &SKU{}, &Member{}, &Order{}, &Shift{}, &Log{}, &Movement{}); e != nil {
		return nil, e
	}
	r := &Repository{db, demo}
	e = db.Transaction(func(t *gorm.DB) error {
		var n int64
		if err := t.Model(&User{}).Count(&n).Error; err != nil || n > 0 {
			return err
		}
		if demo {
			password = "demo-shop"
		}
		if err := createUser(t, "admin", password, true); err != nil {
			return err
		}
		if !demo {
			return nil
		}
		if err := createUser(t, "小林", password, false); err != nil {
			return err
		}
		names := strings.Fields("红富士苹果 进口香蕉 牧场纯牛奶 黄油牛角包 奶油草莓 巨峰葡萄 赣南脐橙 可口可乐 鲜奶吐司 原味酸奶 天然矿泉水 原味薯片 牛油果 鲜鸡蛋 黑巧克力 鲜榨橙汁 红富士苹果 牧场纯牛奶")
		specs := strings.Fields("500g 500g 1L 80g 250g 500g 500g 330ml 400g 200g 550ml 70g 1个 6枚 80g 300ml 1kg 250ml")
		cats := strings.Fields("新鲜水果 新鲜水果 乳品冷藏 烘焙面包 新鲜水果 新鲜水果 新鲜水果 酒水饮料 烘焙面包 乳品冷藏 酒水饮料 休闲零食 新鲜水果 粮油生鲜 休闲零食 酒水饮料 新鲜水果 乳品冷藏")
		for i, p := range []int{890, 580, 1290, 690, 1990, 1580, 780, 350, 1680, 690, 200, 790, 980, 1290, 1450, 990, 1580, 390} {
			s := SKU{Name: names[i], Spec: specs[i], Category: cats[i], Code: fmt.Sprint(6900000000001 + i), Price: p, Pic: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 1, 3}[i], Stock: 20 + i*3}
			if err := t.Create(&s).Error; err != nil {
				return err
			}
		}
		return t.Create(&Shift{Staff: "小林", Start: time.Now()}).Error
	})
	return r, e
}
func createUser(t *gorm.DB, name, pass string, admin bool) error {
	if name == "" || len(pass) < 8 || len(pass) > 72 {
		return errors.New("请输入用户名及 8 至 72 字节密码")
	}
	h, e := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if e != nil {
		return e
	}
	return t.Create(&User{Name: name, Hash: string(h), Admin: admin}).Error
}
func (r *Repository) state(u User) (State, error) {
	s := State{Me: u, Demo: r.Demo}
	e := r.DB.Transaction(func(t *gorm.DB) error {
		q := t.Order("id desc")
		p := t.Order("id")
		if !u.Admin {
			q = q.Where("staff = ?", u.Name)
			p = p.Where("hidden = ?", false)
		}
		for _, err := range []error{p.Find(&s.Products).Error, t.Order("id desc").Find(&s.Members).Error, q.Session(&gorm.Session{}).Find(&s.Orders).Error, q.Session(&gorm.Session{}).Find(&s.Shifts).Error} {
			if err != nil {
				return err
			}
		}
		if u.Admin {
			if err := t.Find(&s.Users).Error; err != nil {
				return err
			}
			return t.Order("id desc").Limit(500).Find(&s.Logs).Error
		}
		return nil
	})
	return s, e
}
func audit(t *gorm.DB, u User, action, detail string) error {
	return t.Create(&Log{Staff: u.Name, Action: action, Detail: detail, At: time.Now()}).Error
}
func (r *Repository) write(u User, op string, x Request) (id int, e error) {
	e = r.DB.Transaction(func(t *gorm.DB) error {
		var shift Shift
		if slices.Contains([]string{"open", "close", "sale", "refund"}, op) {
			err := t.Where("staff = ? AND end IS NULL", u.Name).First(&shift).Error
			if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			if op != "open" && shift.ID == 0 {
				return errors.New("请先开班")
			}
		}
		switch op {
		case "member":
			if x.Name == "" || !regexp.MustCompile(`^1[0-9]{10}$`).MatchString(x.Phone) {
				return errors.New("请填写姓名和正确的手机号")
			}
			m := Member{Name: x.Name, Phone: x.Phone}
			if err := t.Create(&m).Error; err != nil {
				return err
			}
			id = m.ID
			return audit(t, u, "新增会员", fmt.Sprint(id))
		case "open":
			if shift.ID != 0 || !money(x.Opening) {
				return errors.New("已开班或备用金错误")
			}
			if err := t.Create(&Shift{Staff: u.Name, Start: time.Now(), Opening: x.Opening}).Error; err != nil {
				return err
			}
			return audit(t, u, "开班", fmt.Sprint(x.Opening))
		case "close":
			if shift.ID != x.ID || !money(x.Actual) || x.Total != shift.Cash+shift.Opening {
				return errors.New("交班数据已变化或金额错误，请刷新")
			}
			now := time.Now()
			shift.End = &now
			shift.Actual = x.Actual
			if err := t.Save(&shift).Error; err != nil {
				return err
			}
			return audit(t, u, "交班", fmt.Sprint(shift.ID))
		case "sale", "refund":
			return settle(t, u, &shift, op, x, &id)
		}
		if !u.Admin {
			return errors.New("仅管理员可操作")
		}
		switch op {
		case "user":
			if err := createUser(t, x.Name, x.Password, x.Admin); err != nil {
				return err
			}
			return audit(t, u, "新增员工", x.Name)
		case "toggle":
			var a User
			if x.ID <= 0 || x.ID == u.ID || t.First(&a, x.ID).Error != nil {
				return errors.New("不能操作此账号")
			}
			if err := t.Model(&a).Update("disabled", !a.Disabled).Error; err != nil {
				return err
			}
			if err := t.Where("user_id = ?", a.ID).Delete(&Session{}).Error; err != nil {
				return err
			}
			return audit(t, u, "切换账号状态", a.Name)
		case "product":
			p := x.Product
			if strings.TrimSpace(p.Name) == "" || strings.TrimSpace(p.Spec) == "" || strings.TrimSpace(p.Code) == "" || strings.TrimSpace(p.Category) == "" || p.Price < 1 || !money(p.Price) || p.Stock < 0 || p.Stock > 10000000 || p.Pic < 0 || p.Pic > 16 {
				return errors.New("商品信息不完整或数值无效")
			}
			creating := p.ID == 0
			if !creating {
				var old SKU
				if t.First(&old, p.ID).Error != nil {
					return errors.New("商品不存在")
				}
				p.Stock = old.Stock
			}
			if err := t.Save(&p).Error; err != nil {
				return err
			}
			if creating {
				if err := movement(t, u, p, p.Stock, "期初入库"); err != nil {
					return err
				}
			}
			return audit(t, u, "商品维护", fmt.Sprintf("%s %s %s 价格%d分 库存%d 下架%t", p.Code, p.Name, p.Spec, p.Price, p.Stock, p.Hidden))
		case "stock":
			var p SKU
			if x.Delta == 0 || x.Delta > 10000000 || x.Delta < -10000000 || x.Note == "" || t.First(&p, x.ID).Error != nil || p.Stock+x.Delta < 0 {
				return errors.New("请检查库存数量及调整原因")
			}
			if err := t.Model(&p).Update("stock", p.Stock+x.Delta).Error; err != nil {
				return err
			}
			if err := movement(t, u, p, x.Delta, x.Note); err != nil {
				return err
			}
			return audit(t, u, "库存调整", fmt.Sprintf("%s %s %+d → %d %s", p.Name, p.Code, x.Delta, p.Stock, x.Note))
		}
		return errors.New("操作不存在")
	})
	return
}
func money(n int) bool { return n >= 0 && n <= 100000000 }
func settle(t *gorm.DB, u User, s *Shift, op string, x Request, id *int) error {
	var o Order
	action := "销售"
	if op == "refund" {
		if x.Note == "" || t.First(&o, x.ID).Error != nil || o.Refund != nil || (!u.Admin && o.Staff != u.Name) {
			return errors.New("请检查订单权限、状态及退款原因")
		}
		for _, l := range o.Lines {
			if err := t.Model(&SKU{}).Where("id = ?", l.ID).Update("stock", gorm.Expr("stock + ?", l.Qty)).Error; err != nil {
				return err
			}
		}
		now := time.Now()
		o.Refund = &now
		o.By = u.Name
		o.Reason = x.Note
		if err := t.Save(&o).Error; err != nil {
			return err
		}
		action = "退款"
	} else {
		if len(x.Ticket) < 8 || len(x.Ticket) > 80 || len(x.Items) < 1 || len(x.Items) > 500 || !slices.Contains([]string{"现金", "微信", "支付宝", "银行卡"}, x.Method) {
			return errors.New("无效订单")
		}
		if err := t.Where("ticket = ?", x.Ticket).First(&o).Error; err == nil {
			if o.Staff != u.Name || !sameSale(o, x) || o.Refund != nil {
				return errors.New("此单已入账且内容或状态已变，请查看订单记录")
			}
			*id = o.ID
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if x.MemberID != 0 && t.First(&Member{}, x.MemberID).Error != nil {
			return errors.New("会员不存在")
		}
		o = Order{Ticket: x.Ticket, At: time.Now(), Staff: u.Name, Method: x.Method, Note: x.Note, ShiftID: s.ID, MemberID: x.MemberID, Paid: x.Paid, Discount: x.Discount}
		seen := map[int]bool{}
		for _, l := range x.Items {
			if seen[l.ID] {
				return errors.New("请合并相同 SKU")
			}
			seen[l.ID] = true
			var p SKU
			if l.Qty < 1 || l.Qty > 9999 || t.Clauses(clause.Locking{Strength: "UPDATE"}).First(&p, l.ID).Error != nil || p.Hidden || p.Stock < l.Qty || p.Price != l.Price {
				return errors.New("商品已变更或库存不足，请刷新并重新选购")
			}
			if err := t.Model(&p).Update("stock", p.Stock-l.Qty).Error; err != nil {
				return err
			}
			o.Total += p.Price * l.Qty
			o.Lines = append(o.Lines, Line{p.ID, l.Qty, p.Price, p.Pic, p.Name, p.Spec, p.Code})
		}
		if x.MemberID != 0 {
			o.Total = (o.Total*95 + 50) / 100
		}
		o.Total -= x.Discount
		if !money(x.Discount) || o.Total < 1 || x.Total != o.Total || !money(x.Paid) || x.Paid < o.Total || (o.Method != "现金" && o.Paid != o.Total) {
			return errors.New("收款或优惠金额有误")
		}
		if err := t.Create(&o).Error; err != nil {
			return err
		}
	}
	for _, l := range o.Lines {
		delta := -l.Qty
		if o.Refund != nil {
			delta = l.Qty
		}
		var p SKU
		if err := t.First(&p, l.ID).Error; err != nil {
			return err
		}
		if err := movement(t, u, p, delta, fmt.Sprintf("%s #%d", action, o.ID)); err != nil {
			return err
		}
	}
	*id = o.ID
	amount := o.Total
	if o.Refund != nil {
		amount = -amount
	}
	s.Net += amount
	if o.Method == "现金" {
		s.Cash += amount
	}
	if err := t.Save(s).Error; err != nil {
		return err
	}
	return audit(t, u, action, fmt.Sprintf("#%d %s %+d分", o.ID, o.Method, amount))
}

// Only an identical retry may reuse a checkout receipt.
func sameSale(o Order, x Request) bool {
	if o.MemberID != x.MemberID || o.Method != x.Method || o.Paid != x.Paid || o.Discount != x.Discount || o.Total != x.Total || o.Note != x.Note || len(o.Lines) != len(x.Items) {
		return false
	}
	for i, l := range o.Lines {
		other := x.Items[i]
		if l.ID != other.ID || l.Qty != other.Qty || l.Price != other.Price {
			return false
		}
	}
	return true
}

func movement(t *gorm.DB, u User, p SKU, delta int, reason string) error {
	return t.Create(&Movement{SKU: p.ID, Code: p.Code, Staff: u.Name, Delta: delta, Balance: p.Stock, Reason: reason, At: time.Now()}).Error
}
