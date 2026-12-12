package station_information

import (
	"github.com/phd-kerger/gbfs-go-adapter/common"
	"github.com/phd-kerger/gbfs-go-adapter/models/v2.0/header"
)

// List of all stations, their capacities and locations. REQUIRED of systems utilizing docks.
type StationInformation struct {
	header.HeaderStruct
	// Array that contains one object per station as defined below.
	Data Data `json:"data"`
}

// Array that contains one object per station as defined below.
type Data struct {
	Stations []Station `json:"stations"`
}

type Station struct {
	// Address (street number and name) where station is located. This MUST be a valid address,
	// not a free-form text description. Example: 1234 Main Street
	Address *string `json:"address,omitempty"`
	// Number of total docking points installed at this station, both available and unavailable.
	Capacity *int64 `json:"capacity,omitempty"`
	// Cross street or landmark where the station is located.
	CrossStreet *string `json:"cross_street,omitempty"`
	// The latitude of the station.
	Lat common.Latitude `json:"lat"`
	// The longitude fo the station.
	Lon common.Longitude `json:"lon"`
	// The public name of the station for display in maps, digital signage, and other text applications. Names SHOULD
	// reflect the station location through the use of a cross street or local landmark. Abbreviations
	// SHOULD NOT be used for names and other text (for example, "St." for "Street") unless a location is called by its
	// abbreviated name (for example, “JFK Airport”). See Text Fields and Naming.
	// Examples:
	//    Broadway and East 22nd Street
	//    Convention Center
	//    Central Park South
	Name string `json:"name"`
	// Postal code where station is located.
	PostCode *string `json:"post_code,omitempty"`
	// Identifier of the region where the station is located.
	RegionID *common.ID `json:"region_id,omitempty"`
	// Payment methods accepted at this station.
	RentalMethods []common.RentalMethod `json:"rental_methods,omitempty"`
	// Contains rental uris for Android, iOS, and web in the android, ios, and web fields (added
	// in v1.1).
	RentalUris *common.RentalUris `json:"rental_uris,omitempty"`
	// Short name or other type of identifier.
	ShortName *string `json:"short_name,omitempty"`
	// Identifier of a station.
	StationID common.ID `json:"station_id"`
}
