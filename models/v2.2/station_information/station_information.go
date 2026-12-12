package station_information

import (
	station_information_v21 "github.com/phd-kerger/gbfs-go-adapter/models/v2.1/station_information"
)

// List of all stations, their capacities and locations. REQUIRED of systems utilizing docks.
type StationInformation struct {
	station_information_v21.StationInformation
}

type Data struct {
	station_information_v21.Data
}

type Station struct {
	station_information_v21.Station
}

type StationArea = station_information_v21.StationArea
type Type = station_information_v21.Type

const (
	MultiPolygon = station_information_v21.MultiPolygon
)
