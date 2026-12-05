package products

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type ListQuery struct {
	PageIndex int `json:"PageIndex"`
	PageSize  int `json:"PageSize"`
}

type Category struct {
	Code string `json:"categoryCode"`
	Name string `json:"categoryName"`
}

type ListItem struct {
	ProductID     int32      `json:"productId"`
	SKU           *string    `json:"sku"`
	PartnerSKU    *string    `json:"partnerSKU"`
	ProductName   *string    `json:"productName"`
	AssetType     *string    `json:"assetType"`
	HasSerial     bool       `json:"hasSerial"`
	HasExpiration bool       `json:"hasExpiration"`
	Color         *string    `json:"color"`
	Size          *string    `json:"size"`
	Description   *string    `json:"description"`
	IsActive      bool       `json:"isActive"`
	Units         []string   `json:"units"`
	Categories    []Category `json:"categories"`
}

func Index(r *web.Request) *web.Response {
	q := ListQuery{PageSize: 10}
	if err := r.QueryInto(&q); err != nil {
		return web.Fail(err)
	}

	if q.PageIndex < 0 {
		q.PageIndex = 0
	}
	if q.PageSize <= 0 {
		q.PageSize = 10
	}
	if q.PageSize > 100 {
		q.PageSize = 100
	}

	products, err := model.Query[models.Product]().
		OrderBy("id").
		Offset(q.PageIndex * q.PageSize).
		Limit(q.PageSize).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	items := make([]ListItem, 0, len(products))
	for _, p := range products {
		items = append(items, toListItem(p))
	}
	return web.JSON(items)
}

func toListItem(p models.Product) ListItem {
	item := ListItem{
		ProductID:     int32(p.ID),
		SKU:           p.SKU,
		PartnerSKU:    p.PartnerSKU,
		ProductName:   p.ProductName,
		AssetType:     p.AssetType,
		HasSerial:     p.HasSerial,
		HasExpiration: p.HasExpiration,
		Color:         p.Color,
		Size:          p.Size,
		Description:   p.Description,
		IsActive:      p.IsActive == nil || *p.IsActive,
		Units:         make([]string, 0, len(p.Units.V)),
		Categories:    make([]Category, 0, len(p.Categories.V)),
	}

	for _, u := range p.Units.V {
		item.Units = append(item.Units, u.UnitCode)
	}
	for _, c := range p.Categories.V {
		item.Categories = append(item.Categories, Category{
			Code: c.CategoryCode,
			Name: c.CategoryName,
		})
	}
	return item
}
