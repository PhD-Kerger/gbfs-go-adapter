package system_pricing_plans

import (
	"github.com/phd-kerger/gbfs-go-adapter/common"
	system_pricing_plans_v21 "github.com/phd-kerger/gbfs-go-adapter/models/v2.1/system_pricing_plans"
)

// Describes the pricing schemes of the system.
type SystemPricingPlans struct {
	system_pricing_plans_v21.SystemPricingPlans
	// Array that contains one object per plan as defined below.
	Data Data `json:"data"`
}

// Array that contains one object per plan as defined below.
type Data struct {
	Plans []Plan `json:"plans"`
}

type Plan struct {
	system_pricing_plans_v21.Plan
	// Array of segments when the price is a function of distance travelled, displayed in kilometers (added in v2.2).
	PerKMPricing []common.PerKMPricing `json:"per_km_pricing,omitempty"`
	// Array of segments when the price is a function of time travelled, displayed in minutes (added in v2.2).
	PerMinPricing []common.PerMinPricing `json:"per_min_pricing,omitempty"`
	// Is there currently an increase in price in response to increased demand in this pricing plan?
	// If this field is empty, it means there is no surge pricing in effect. (added in v2.2)
	// true - Surge pricing is in effect.
	// false - Surge pricing is not in effect.
	SurgePricing *bool `json:"surge_pricing,omitempty"`
}
