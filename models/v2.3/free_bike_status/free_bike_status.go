package freebikestatus

import (
	"github.com/phd-kerger/gbfs-go-adapter/common"
	free_bike_status_v22 "github.com/phd-kerger/gbfs-go-adapter/models/v2.2/free_bike_status"
)

// Describes the vehicles that are available for rent (as of v2.3).
type FreeBikeStatus struct {
	free_bike_status_v22.FreeBikeStatus
	// Array that contains one object per bike as defined below.
	Data Data `json:"data"`
}

// Array that contains one object per bike as defined below.
type Data struct {
	Bikes []Bike `json:"bikes"`
}

type Bike struct {
	free_bike_status_v22.Bike
	// This value represents the current percentage, expressed from 0 to 1, of fuel or battery power remaining in the vehicle. Added in v2.3-RC.
	CurrentFuelPercent *float64 `json:"current_fuel_percent,omitempty"`
	// The station_id of the station this vehicle must be returned to (added in v2.3-RC).
	HomeStationID *common.ID `json:"home_station_id,omitempty"`
	// List of vehicle equipment provided by the operator in addition to the accessories already provided in the vehicle. Added in v2.3.
	VehicleEquipment []common.VehicleEquipment `json:"vehicle_equipment,omitempty"`
	// The date and time when any rental of the vehicle must be completed. Added in v2.3.
	AvailableUntil *common.DateTime `json:"available_until,omitempty"`
}
