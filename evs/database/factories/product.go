package factories

import (
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var Product = factory.New(func(fake *factory.Faker) models.Product {
	name := fake.Pick("Áo thun", "Quần jean", "Bình giữ nhiệt", "Tai nghe", "Sữa rửa mặt", "Balo")
	color := fake.Pick("Đỏ", "Xanh", "Đen", "Trắng", "Be")
	size := fake.Pick("S", "M", "L", "XL")
	price := int64(fake.Number(10, 500)) * 1000

	return models.Product{
		SKU:             new(skuCode("SKU", fake)),
		PartnerSKU:      new(skuCode("PSKU", fake)),
		ProductName:     new(fmt.Sprintf("%s %s size %s", name, color, size)),
		AssetType:       new(fake.Pick("goods", "material", "tool")),
		Color:           new(color),
		Size:            new(size),
		Description:     new(fake.Sentence()),
		OutboundType:    new("FIFO"),
		PackingNote:     new(fake.Pick("Bọc xốp", "Đóng hộp", "Không cần")),
		AvatarURL:       new(fake.URL()),
		HSCode:          new(fmt.Sprintf("%04d.%02d", fake.Number(1000, 9999), fake.Number(10, 99))),
		CountryOfOrigin: new(fake.Pick("VN", "CN", "JP", "KR", "TH")),
		RefCode:         new("REF-" + fake.UUID()[:8]),

		IsPhysical: true,

		Units: db.JSON[[]models.Unit]{V: []models.Unit{{
			UnitCode:     "PCS",
			UnitName:     "Cái",
			Length:       float64(fake.Number(5, 50)),
			Width:        float64(fake.Number(5, 50)),
			Height:       float64(fake.Number(2, 30)),
			Weight:       float64(fake.Number(100, 3000)) / 1000, // kg
			CostPrice:    price * 7 / 10,
			SellingPrice: price,
		}}},
		Categories: db.JSON[[]models.Category]{V: []models.Category{
			categories[fake.Number(0, len(categories)-1)],
		}},
	}
})

func skuCode(prefix string, fake *factory.Faker) string {
	return prefix + "-" + strings.ToUpper(strings.ReplaceAll(fake.UUID(), "-", "")[:12])
}

var categories = []models.Category{
	{CategoryCode: "FASHION", CategoryName: "Thời trang"},
	{CategoryCode: "HOME", CategoryName: "Nhà cửa"},
	{CategoryCode: "BEAUTY", CategoryName: "Làm đẹp"},
	{CategoryCode: "ELECTRONICS", CategoryName: "Điện tử"},
}

func Inactive(_ *factory.Faker, p *models.Product) {
	p.IsActive = new(false)
}

func Expirable(_ *factory.Faker, p *models.Product) {
	p.HasExpiration = true
	p.IsExpiryDate = true
	p.NumDaysWarningExpDate = new(int64(30))
	p.NumDaysExportBeforeExpDate = new(int64(15))
	p.OutboundType = new("FEFO")
}

func Serialized(_ *factory.Faker, p *models.Product) {
	p.HasSerial = true
	p.IsTrackingSerial = true
}

func LotTracked(_ *factory.Faker, p *models.Product) {
	p.IsLotNumber = true
}

func Discreet(_ *factory.Faker, p *models.Product) {
	p.IsDiscreet = true
	p.PackingNote = new("Đóng gói kín")
}

func NonPhysical(_ *factory.Faker, p *models.Product) {
	p.IsPhysical = false
	p.AssetType = new("service")
	p.PackingNote = nil
	for i := range p.Units.V {
		p.Units.V[i].Length = 0
		p.Units.V[i].Width = 0
		p.Units.V[i].Height = 0
		p.Units.V[i].Weight = 0
	}
}

func Boxed(_ *factory.Faker, p *models.Product) {
	if len(p.Units.V) == 0 {
		return
	}
	pcs := p.Units.V[0]
	p.Units.V = append(p.Units.V, models.Unit{
		UnitCode:                 "BOX",
		UnitName:                 "Hộp (12 cái)",
		Length:                   pcs.Length * 3,
		Width:                    pcs.Width * 2,
		Height:                   pcs.Height * 2,
		Weight:                   pcs.Weight * 12,
		IsStockConversionEnabled: true,
		CostPrice:                pcs.CostPrice * 12,
		SellingPrice:             pcs.SellingPrice * 11,
	})
}

func VariantOf(parentPartnerSKU string) func(*factory.Faker, *models.Product) {
	return func(_ *factory.Faker, p *models.Product) {
		p.IsAttribute = true
		p.ParentPartnerSKU = new(parentPartnerSKU)
	}
}
