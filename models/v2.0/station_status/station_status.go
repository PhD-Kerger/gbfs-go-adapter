package stationstatus

import (
	"github.com/phd-kerger/gbfs-go-adapter/common"
	"github.com/phd-kerger/gbfs-go-adapter/models/v2.0/header"
)

// Describes the capacity and rental availability of the station
type StationStatus struct {
	header.HeaderStruct
	// Array that contains one object per station as defined below.
	Data Data `json:"data"`
}

// Array that contains one object per station as defined below.
type Data struct {
	Stations []Station `json:"stations"`
}

type Station struct {
	// Is the station currently on the street?
	// true - Station is installed on the street.
	// false - Station is not installed on the street.
	// Boolean SHOULD be set to true when equipment is present on the street. In seasonal systems where
	// equipment is removed during winter, boolean SHOULD be set to false during the off season.
	// May also be set to false to indicate planned (future) stations which have not yet been installed.
	IsInstalled bool `json:"is_installed"`
	// Is the station currently renting vehicles?
	// true - Station is renting vehicles. Even if the station is empty, if it would otherwise allow rentals, this value MUST be true.
	// false - Station is not renting vehicles.
	// If the station is temporarily taken out of service and not allowing rentals, this field MUST be set to false.
	// If a station becomes inaccessible to users due to road construction or other factors this field SHOULD be set to false.
	// Field SHOULD be set to false during hours or days when the system is not offering vehicles for rent.
	IsRenting bool `json:"is_renting"`
	// Is the station accepting vehicle returns?
	// true - Station is accepting vehicle returns. Even if the station is full, if it would otherwise allow vehicle returns, this value MUST be true.
	// false - Station is not accepting vehicle returns.
	// If the station is temporarily taken out of service and not allowing vehicle returns, this field MUST be set to false.
	// If a station becomes inaccessible to users due to road construction or other factors, this field SHOULD be set to false.
	IsReturning bool `json:"is_returning"`
	// The last time this station reported its status to the operator's backend in POSIX time.
	LastReported common.PosixTimestamp `json:"last_reported"`
	// REQUIRED except for stations that have unlimited docking capacity (for example, valet stations) (as of v2.0).
	// Number of functional docks physically at the station that are able to accept vehicles for return.
	// To know if the docks are accepting vehicle returns, see is_returning.
	// If is_returning = true, this is the number of docks that are currently available to accept vehicle returns.
	// If is_returning = false, this is the number of docks that would be available if the station were set to allow returns.
	NumDocksAvailable *uint64 `json:"num_docks_available,omitempty"`
	// Number of empty but disabled docks at the station.
	NumDocksDisabled *uint64 `json:"num_docks_disabled,omitempty"`
	// Number of functional vehicles physically at the station that may be offered for rental. To know if the vehicles are available for rental, see is_renting.
	// If is_renting = true, this is the number of vehicles that are currently available for rent.
	// If is_renting =false, this is the number of vehicles that would be available for rent if the station were set to allow rentals.
	NumBikesAvailable int64 `json:"num_bikes_available"`
	// Number of disabled vehicles of any type at the station. Vendors who do not want to publicize the number of
	// disabled vehicles or docks in their system can opt to omit station capacity (in station_information.json,
	// num_bikes_disabled, and num_docks_disabled (as of v2.0). If station capacity is published, then broken
	// docks/vehicles can be inferred (though not specifically whether the decreased capacity is a broken vehicle or dock).
	NumBikesDisabled *int64 `json:"num_bikes_disabled,omitempty"`
	// Identifier of a station.
	StationID common.ID `json:"station_id"`
}
