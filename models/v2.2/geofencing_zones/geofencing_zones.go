package geofencing_zones

import (
	geofencing_zones_v21 "github.com/phd-kerger/gbfs-go-adapter/models/v2.1/geofencing_zones"
)

// Describes geofencing zones and their associated rules and attributes (added in v2.1-RC).
type GeofencingZones struct {
	geofencing_zones_v21.GeofencingZones
}
