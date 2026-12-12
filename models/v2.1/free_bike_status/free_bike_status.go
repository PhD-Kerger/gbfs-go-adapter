package freebikestatus

import (
	"github.com/phd-kerger/gbfs-go-adapter/common"
	free_bike_status_v20 "github.com/phd-kerger/gbfs-go-adapter/models/v2.0/free_bike_status"
)

// Describes the vehicles that are available for rent (as of v2.1-RC2).
type FreeBikeStatus struct {
	free_bike_status_v20.FreeBikeStatus
	// Array that contains one object per bike as defined below.
	Data Data `json:"data"`
}

// Array that contains one object per bike as defined below.
type Data struct {
	Bikes []Bike `json:"bikes"`
}

type Bike struct {
	free_bike_status_v20.Bike
	// The vehicle_type_id of this vehicle (added in v2.1-RC).
	VehicleTypeID *common.ID `json:"vehicle_type_id,omitempty"`
	// The last time this vehicle reported its status to the operator's backend in POSIX time (added in v2.1-RC).
	LastReported *common.PosixTimestamp `json:"last_reported,omitempty"`
	// The furthest distance in meters that the vehicle can travel without recharging or refueling with the vehicle's current charge or fuel (added in v2.1-RC).
	CurrentRangeMeters *float64 `json:"current_range_meters,omitempty"`
	// Identifier referencing the station_id if the vehicle is currently at a station (added in v2.1-RC2).
	StationID *common.ID `json:"station_id,omitempty"`
}
