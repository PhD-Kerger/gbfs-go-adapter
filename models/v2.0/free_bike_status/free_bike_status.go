package freebikestatus

import (
	"github.com/phd-kerger/gbfs-go-adapter/common"
	"github.com/phd-kerger/gbfs-go-adapter/models/v2.0/header"
)

// Describes the vehicles that are not at a station and are available for rent.
type FreeBikeStatus struct {
	header.HeaderStruct
	// Array that contains one object per bike as defined below.
	Data Data `json:"data"`
}

// Array that contains one object per bike as defined below.
type Data struct {
	Bikes []Bike `json:"bikes"`
}

type Bike struct {
	// Rotating (as of v2.0) identifier of a vehicle.
	BikeID common.ID `json:"bike_id"`
	// The latitude of the vehicle.
	Lat *common.Latitude `json:"lat,omitempty"`
	// The longitude of the vehicle.
	Lon *common.Longitude `json:"lon,omitempty"`
	// Is the vehicle currently reserved?
	IsReserved bool `json:"is_reserved"`
	// Is the vehicle currently disabled (broken)?
	IsDisabled bool `json:"is_disabled"`
	// Contains rental uris for Android, iOS, and web in the android, ios, and web fields (added in v1.1).
	RentalUris *common.RentalUris `json:"rental_uris,omitempty"`
}
