package shared

import (
	"crypto/rand"
	"fmt"
	fault "github.com/cng1985/posgo/internal/platform/errors"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"strings"
	"time"
)

func Seed(db *gorm.DB, password string, demo bool) error {
	return db.Transaction(func(t *gorm.DB) error {
		var n int64
		if err := t.Model(&User{}).Count(&n).Error; err != nil || n > 0 {
			return err
		}
		if demo {
			password = rand.Text()
		}
		if err := CreateUser(t, "admin", password, true); err != nil {
			return err
		}
		if !demo {
			return nil
		}
		if err := CreateUser(t, "小林", password, false); err != nil {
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
		return t.Create(&Shift{Staff: "小林", Start: time.Now().UTC()}).Error
	})
}
func CreateUser(t *gorm.DB, name, pass string, admin bool) error {
	if name == "" || len(pass) < 8 || len(pass) > 72 {
		return fault.Invalid("请输入用户名及 8 至 72 字节密码")
	}
	h, e := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if e != nil {
		return e
	}
	return t.Create(&User{Name: name, Hash: string(h), Admin: admin}).Error
}
