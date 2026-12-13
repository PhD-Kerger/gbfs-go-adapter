package stationstatus

import (
	"github.com/phd-kerger/gbfs-go-adapter/common"
	station_status_v20 "github.com/phd-kerger/gbfs-go-adapter/models/v2.0/station_status"
)

// Describes the capacity and rental availability of the station.
type StationStatus struct {
	station_status_v20.StationStatus
	// Array that contains one object per station as defined below.
	Data Data `json:"data"`
}

// Array that contains one object per station as defined below.
type Data struct {
	Stations []Station `json:"stations"`
}

type Station struct {
	station_status_v20.Station
	// Object displaying available docks by vehicle type (added in v2.1-RC).
	VehicleDocksAvailable []VehicleDocksAvailable `json:"vehicle_docks_available,omitempty"`
	// Array of objects displaying the total number of each vehicle type at the station (added
	// in v2.1-RC).
	VehicleTypesAvailable []VehicleTypesAvailable `json:"vehicle_types_available,omitempty"`
}

type VehicleDocksAvailable struct {
	// REQUIRED if vehicle_docks_available is defined. An array of strings where each string represents a vehicle_type_id
	// that is able to use a particular type of dock at the station. (added in v2.1)
	Count uint64 `json:"count"`
	// REQUIRED if vehicle_docks_available is defined. The total number of available docks at the station,
	// that can accept vehicles of the corresponding vehicle_type_id, in the vehicle_type_ids array. (added in v2.1)
	VehicleTypeIDS []string `json:"vehicle_type_ids"`
}

// REQUIRED if the vehicle_types.json file has been defined. This field's value is an array of objects.
// Each of these objects is used to model the total number of each defined vehicle type available at a station.
// The total number of vehicles from each of these objects SHOULD add up to match the value specified in the num_bikes_available field.
type VehicleTypesAvailable struct {
	// A number representing the total amount of this vehicle type at the station
	// (added in v2.1-RC).
	Count uint64 `json:"count"`
	// REQUIRED if the vehicle_types_available is defined. The vehicle_type_id of each vehicle type at the station
	// as described in vehicle_types.json. (added in v2.1-RC).
	VehicleTypeID common.ID `json:"vehicle_type_id"`
}