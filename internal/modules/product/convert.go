package product

import (
	"fmt"
	"strconv"
)

func toResponse(s SKU, admin bool) ProductResponse {
	p := ProductResponse{ID: int64(s.ID), Name: s.Name, Spec: s.Spec, Code: s.Code, Category: s.Category, Price: fmt.Sprintf("%d.%02d", s.Price/100, s.Price%100), Stock: strconv.Itoa(s.Stock), Pic: s.Pic}
	if admin {
		p.Hidden = &s.Hidden
	}
	return p
}
func (p ProductInput) entity() SKU {
	return SKU{ID: int(p.ID), Name: p.Name, Spec: p.Spec, Category: p.Category, Code: p.Code, Price: p.Price, Stock: p.Stock, Pic: p.Pic, Hidden: p.Hidden}
}
