package system_pricing_plans

import (
	system_pricing_plans_v20 "github.com/phd-kerger/gbfs-go-adapter/models/v2.0/system_pricing_plans"
)

// Describes the pricing schemes of the system.
type SystemPricingPlans struct {
	system_pricing_plans_v20.SystemPricingPlans
}

type Data struct {
	system_pricing_plans_v20.Data
}

type Plan struct {
	system_pricing_plans_v20.Plan
}
