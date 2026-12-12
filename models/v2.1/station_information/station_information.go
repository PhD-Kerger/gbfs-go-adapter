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
	// Are valet services provided at this station? (added in v2.1-RC)
	IsValetStation *bool `json:"is_valet_station,omitempty"`
	// Is this station a location with or without smart dock technology? (added in v2.1-RC)
	IsVirtualStation *bool `json:"is_virtual_station,omitempty"`
	// A GeoJSON MultiPolygon that describes the area of a virtual station (added in v2.1-RC).
	StationArea *StationArea `json:"station_area,omitempty"`
	// An object used to describe the parking capacity of virtual stations (added in v2.1-RC).
	VehicleCapacity map[string]int64 `json:"vehicle_capacity,omitempty"`
	// An object where each key is a vehicle_type_id and the value is a number representing the total docking points installed at this station for each vehicle type (added in v2.1-RC).
	VehicleTypeCapacity map[string]int64 `json:"vehicle_type_capacity,omitempty"`
}

type StationArea struct {
	Coordinates [][][][]float64 `json:"coordinates"`
	Type        Type            `json:"type"`
}

type Type string

const (
	MultiPolygon Type = "MultiPolygon"
)
