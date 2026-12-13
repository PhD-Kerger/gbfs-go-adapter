package tests

import (
	"encoding/json"
	"testing"

	freebikestatus "github.com/phd-kerger/gbfs-go-adapter/models/v2.1/free_bike_status"
	gbfs "github.com/phd-kerger/gbfs-go-adapter/models/v2.1/gbfs"
	gbfsversions "github.com/phd-kerger/gbfs-go-adapter/models/v2.1/gbfs_versions"
	geofencingzones "github.com/phd-kerger/gbfs-go-adapter/models/v2.1/geofencing_zones"
	stationinformation "github.com/phd-kerger/gbfs-go-adapter/models/v2.1/station_information"
	stationstatus "github.com/phd-kerger/gbfs-go-adapter/models/v2.1/station_status"
	systemalerts "github.com/phd-kerger/gbfs-go-adapter/models/v2.1/system_alerts"
	systemcalendar "github.com/phd-kerger/gbfs-go-adapter/models/v2.1/system_calendar"
	systemhours "github.com/phd-kerger/gbfs-go-adapter/models/v2.1/system_hours"
	systeminformation "github.com/phd-kerger/gbfs-go-adapter/models/v2.1/system_information"
	systempricingplans "github.com/phd-kerger/gbfs-go-adapter/models/v2.1/system_pricing_plans"
	systemregions "github.com/phd-kerger/gbfs-go-adapter/models/v2.1/system_regions"
	vehicle_types "github.com/phd-kerger/gbfs-go-adapter/models/v2.1/vehicle_types"
)

func TestGbfs21(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.1/gbfs.json", TestFixturesV21+"gbfs.json")
	var gbfsData gbfs.Gbfs
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestGbfsVersions21(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.1/gbfs_versions.json", TestFixturesV21+"gbfs_versions.json")
	var gbfsData gbfsversions.GbfsVersions
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestGeofencingZones21(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.1/geofencing_zones.json", TestFixturesV21+"geofencing_zones.json")
	var gbfsData geofencingzones.GeofencingZones
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestStationInformationPhysical21(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.1/station_information.json", TestFixturesV21+"station_information_physical_station.json")
	var gbfsData stationinformation.StationInformation
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestStationInformationVirtual21(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.1/station_information.json", TestFixturesV21+"station_information_virtual_station.json")
	var gbfsData stationinformation.StationInformation
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestStationStatus21(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.1/station_status.json", TestFixturesV21+"station_status.json")
	var gbfsData stationstatus.StationStatus
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestSystemAlerts21(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.1/system_alerts.json", TestFixturesV21+"system_alerts.json")
	var gbfsData systemalerts.SystemAlerts
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestSystemInformation21(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.1/system_information.json", TestFixturesV21+"system_information.json")
	var gbfsData systeminformation.SystemInformation
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestSystemPricingPlans21(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.1/system_pricing_plans.json", TestFixturesV21+"system_pricing_plans.json")
	var gbfsData systempricingplans.SystemPricingPlans
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestSystemRegions21(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.1/system_regions.json", TestFixturesV21+"system_regions.json")
	var gbfsData systemregions.SystemRegions
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestSystemCalendar21(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.1/system_calendar.json", TestFixturesV21+"system_calendar.json")
	var gbfsData systemcalendar.SystemCalendar
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestSystemOperatingHours21(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.1/system_hours.json", TestFixturesV21+"system_hours.json")
	var gbfsData systemhours.SystemHours
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestFreeBikeStatus21(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.1/free_bike_status.json", TestFixturesV21+"free_bike_status.json")
	var gbfsData freebikestatus.FreeBikeStatus
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestVehicleTypes21(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.1/vehicle_types.json", TestFixturesV21+"vehicle_types.json")
	var gbfsData vehicle_types.VehicleTypes
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}
