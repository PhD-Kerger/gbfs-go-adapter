package stationstatus

import (
	station_status_v22 "github.com/phd-kerger/gbfs-go-adapter/models/v2.2/station_status"
)

// Describes the capacity and rental availability of the station.
type StationStatus struct {
	station_status_v22.StationStatus
}
