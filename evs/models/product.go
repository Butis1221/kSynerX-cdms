package models

import (
	"time"

	"go.laravel.com/db"
)

type Category struct {
	CategoryCode string `json:"category_code"`
	CategoryName string `json:"category_name"`
}

type Unit struct {
	UnitCode                 string  `json:"unit_code"`
	UnitName                 string  `json:"unit_name"`
	Length                   float64 `json:"length"`
	Width                    float64 `json:"width"`
	Height                   float64 `json:"height"`
	Weight                   float64 `json:"weight"`
	IsStockConversionEnabled bool    `json:"is_stock_conversion_enabled"`
	CostPrice                int64   `json:"cost_price"`
	SellingPrice             int64   `json:"selling_price"`
}

type Product struct {
	ID int64 `json:"id"`

	SKU              *string `json:"sku"                db:"sku"`
	PartnerSKU       *string `json:"partner_sku"        db:"partner_sku"`
	ProductName      *string `json:"product_name"`
	AssetType        *string `json:"asset_type"`
	Color            *string `json:"color"`
	Size             *string `json:"size"`
	Description      *string `json:"description"`
	OutboundType     *string `json:"outbound_type"`
	PackingNote      *string `json:"packing_note"`
	AvatarURL        *string `json:"avatar_url"         db:"avatar_url"`
	ParentPartnerSKU *string `json:"parent_partner_sku" db:"parent_partner_sku"`
	HSCode           *string `json:"hs_code"            db:"hs_code"`
	CountryOfOrigin  *string `json:"country_of_origin"`
	RefCode          *string `json:"ref_code"`

	HasSerial        bool  `json:"has_serial"`
	HasExpiration    bool  `json:"has_expiration"`
	IsExpiryDate     bool  `json:"is_expiry_date"`
	IsAttribute      bool  `json:"is_attribute"`
	IsLotNumber      bool  `json:"is_lot_number"`
	IsTrackingSerial bool  `json:"is_tracking_serial"`
	IsPhysical       bool  `json:"is_physical"`
	IsDiscreet       bool  `json:"is_discreet"`
	IsActive         *bool `json:"is_active" db:"is_active,default"`

	NumDaysWarningExpDate      *int64 `json:"num_days_warning_exp_date"`
	NumDaysExportBeforeExpDate *int64 `json:"num_days_export_before_exp_date"`

	Units      db.JSON[[]Unit]     `json:"units" db:",default"`
	Categories db.JSON[[]Category] `json:"categories" db:",default"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
