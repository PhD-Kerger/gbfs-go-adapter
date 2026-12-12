package station_information

import (
	"github.com/phd-kerger/gbfs-go-adapter/common"
	station_information_v22 "github.com/phd-kerger/gbfs-go-adapter/models/v2.2/station_information"
)

// List of all stations, their capacities and locations. REQUIRED of systems utilizing docks.
type StationInformation struct {
	station_information_v22.StationInformation
	// Array that contains one object per station as defined below.
	Data Data `json:"data"`
}

// Array that contains one object per station as defined below.
type Data struct {
	Stations []Station `json:"stations"`
}

type Station struct {
	station_information_v22.Station
	// Contact phone of the station. Added in v2.3.
	ContactPhone *common.PhoneNumber `json:"contact_phone,omitempty"`
	// Does the station support charging of electric vehicles? (added in v2.3-RC)
	IsChargingStation *bool `json:"is_charging_station,omitempty"`
	// Are parking hoops present at this station? Added in v2.3.
	ParkingHoop *bool `json:"parking_hoop,omitempty"`
	// Type of parking station. Added in v2.3.
	ParkingType *common.ParkingType `json:"parking_type,omitempty"`
}

type StationArea = station_information_v22.StationArea
type Type = station_information_v22.Type

const (
	MultiPolygon = station_information_v22.MultiPolygon
)
