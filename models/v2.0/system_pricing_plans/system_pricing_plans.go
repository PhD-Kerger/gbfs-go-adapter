package system_pricing_plans

import (
	"github.com/phd-kerger/gbfs-go-adapter/common"
	"github.com/phd-kerger/gbfs-go-adapter/models/v2.0/header"
)

// Describes the pricing schemes of the system.
type SystemPricingPlans struct {
	header.HeaderStruct
	// Array that contains one object per plan as defined below.
	Data Data `json:"data"`
}

// Array that contains one object per plan as defined below.
type Data struct {
	Plans []Plan `json:"plans"`
}

type Plan struct {
	// Currency used to pay the fare in ISO 4217 code.
	Currency string `json:"currency"`
	// Customer-readable description of the pricing plan.
	Description string `json:"description"`
	// Will additional tax be added to the base price?
	IsTaxable bool `json:"is_taxable"`
	// Name of this pricing plan.
	Name string `json:"name"`
	// Identifier of a pricing plan in the system.
	PlanID common.ID `json:"plan_id"`
	// Fare price. The specification states that it can either be a float OR a string. As this is not
	// compatible with the Go language, we use a float64 type here as thios is the only allowed type
	// starting from v3.0.
	Price float64 `json:"price"`
	// URL where the customer can learn more about this pricing plan.
	URL *common.URL `json:"url,omitempty"`
}
