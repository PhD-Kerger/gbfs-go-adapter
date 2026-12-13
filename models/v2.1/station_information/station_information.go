package station_information

import (
	station_information_v20 "github.com/phd-kerger/gbfs-go-adapter/models/v2.0/station_information"
)

// List of all stations, their capacities and locations. REQUIRED of systems utilizing docks.
type StationInformation struct {
	station_information_v20.StationInformation
	// Array that contains one object per station as defined below.
	Data Data `json:"data"`
}

// Array that contains one object per station as defined below.
type Data struct {
	Stations []Station `json:"stations"`
}

type Station struct {
	station_information_v20.Station
	// Are valet services provided at this station?
	// true - Valet services are provided at this station.
	// false - Valet services are not provided at this station.
	// If this field is empty, it is assumed that valet services are not provided at this station.
	// This field’s boolean SHOULD be set to true during the hours which valet service is provided at the station.
	// Valet service is defined as providing unlimited capacity at a station. (added in v2.1-RC)
	IsValetStation *bool `json:"is_valet_station,omitempty"`
	// Is this station a location with or without smart dock technology?
	// true - The station is a location without smart docking infrastructure. the station may be defined by a point (lat/lon) and/or station_area (below).
	// false - The station consists of smart docking infrastructure (docks).
	// This field SHOULD be published by mobility systems that have station locations without standard, internet connected
	// physical docking infrastructure. These may be racks or geofenced areas designated for rental and/or return of vehicles.
	// Locations that fit within this description SHOULD have the is_virtual_station boolean set to true. (added in v2.1-RC)
	IsVirtualStation *bool `json:"is_virtual_station,omitempty"`
	// A GeoJSON MultiPolygon that describes the area of a virtual station. If station_area is supplied, then the record describes a virtual station.
	// If lat/lon and station_area are both defined, the lat/lon is the significant coordinate of the station (for example,
	// parking facility or valet drop-off and pick up point). The station_area takes precedence over any ride_allowed rules in overlapping geofencing_zones.
	StationArea *StationArea `json:"station_area,omitempty"`
	// An object used to describe the parking capacity of virtual stations (defined using the is_virtual_station field),
	// where each key is a vehicle_type_id as described in vehicle_types.json, and the value is a number representing
	// the total number of vehicles of this type that can park within the virtual station. If the virtual station is
	// defined by station_area, this is the number that can park within the station area. If lat/lon is defined,
	// this is the number that can park at those coordinates. (added in v2.1-RC).
	VehicleCapacity map[string]int64 `json:"vehicle_capacity,omitempty"`
	// "An object where each key is a vehicle_type_id and the value is a number representing the total docking points installed at this station for each vehicle type (added in v2.1-RC).",
	VehicleTypesCapacity map[string]int64 `json:"vehicle_types_capacity,omitempty"`
}

type StationArea struct {
	Coordinates [][][][]float64 `json:"coordinates"`
	Type        Type            `json:"type"`
}

type Type string

const (
	MultiPolygon Type = "MultiPolygon"
)
