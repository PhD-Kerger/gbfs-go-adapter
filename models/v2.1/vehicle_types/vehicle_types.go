package vehicle_types

import (
	"github.com/phd-kerger/gbfs-go-adapter/common"
	"github.com/phd-kerger/gbfs-go-adapter/models/v2.1/header"
)

// Describes the types of vehicles that System operator has available for rent (added in
// v2.1-RC).
type VehicleTypes struct {
	header.HeaderStruct
	// Response data in the form of name:value pairs.
	Data Data `json:"data"`
}

// Response data in the form of name:value pairs.
type Data struct {
	// Array that contains one object per vehicle type in the system as defined below.
	VehicleTypes []VehicleType `json:"vehicle_types"`
}

type VehicleType struct {
	// The vehicle's general form factor.
	FormFactor common.FormFactor `json:"form_factor"`
	// The furthest distance in meters that the vehicle can travel without recharging or
	// refueling when it has the maximum amount of energy potential.
	MaxRangeMeters *float64 `json:"max_range_meters,omitempty"`
	// The public name of this vehicle type. An array with one object per supported language
	// with the following keys:
	Name *string `json:"name,omitempty"`
	// The primary propulsion type of the vehicle.
	PropulsionType common.PropulsionType `json:"propulsion_type"`
	// Unique identifier of a vehicle type.
	VehicleTypeID string `json:"vehicle_type_id"`
}
