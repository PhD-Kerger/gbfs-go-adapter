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
	// Does the station support charging of electric vehicles?
	// true - Electric vehicle charging is available at this station.
	// false - Electric vehicle charging is not available at this station. (added in v2.3-RC)
	IsChargingStation *bool `json:"is_charging_station,omitempty"`
	// Are parking hoops present at this station?
	// true - Parking hoops are present at this station.
	// false - Parking hoops are not present at this station.
	// Parking hoops are lockable devices that are used to secure a parking space to prevent parking of unauthorized vehicles. Added in v2.3
	ParkingHoop *bool `json:"parking_hoop,omitempty"`
	// Type of parking station. Current valid values are:
	//    parking_lot (Off-street parking lot)
	//    street_parking (Curbside parking)
	//    underground_parking (Parking that is below street level, station may be non-communicating)
	//    sidewalk_parking (Park vehicle on sidewalk, out of the pedestrian right of way)
	//    other (Added in v2.3)
	ParkingType *common.ParkingType `json:"parking_type,omitempty"`
}

type StationArea = station_information_v22.StationArea
type Type = station_information_v22.Type

const (
	MultiPolygon = station_information_v22.MultiPolygon
)
