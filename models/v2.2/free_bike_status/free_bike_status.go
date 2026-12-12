package freebikestatus

import (
	"github.com/phd-kerger/gbfs-go-adapter/common"
	free_bike_status_v21 "github.com/phd-kerger/gbfs-go-adapter/models/v2.1/free_bike_status"
)

// Describes the vehicles that are available for rent (as of v2.1-RC2).
type FreeBikeStatus struct {
	free_bike_status_v21.FreeBikeStatus
	// Array that contains one object per bike as defined below.
	Data Data `json:"data"`
}

// Array that contains one object per bike as defined below.
type Data struct {
	Bikes []Bike `json:"bikes"`
}

type Bike struct {
	free_bike_status_v21.Bike
	// The plan_id of the pricing plan this vehicle is eligible for (added in v2.2).
	PricingPlanID *common.ID `json:"pricing_plan_id,omitempty"`
}
