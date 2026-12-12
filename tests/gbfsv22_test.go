package tests

import (
	"encoding/json"
	"testing"

	freebikestatus "github.com/phd-kerger/gbfs-go-adapter/models/v2.2/free_bike_status"
	gbfs "github.com/phd-kerger/gbfs-go-adapter/models/v2.2/gbfs"
	gbfsversions "github.com/phd-kerger/gbfs-go-adapter/models/v2.2/gbfs_versions"
	geofencingzones "github.com/phd-kerger/gbfs-go-adapter/models/v2.2/geofencing_zones"
	stationinformation "github.com/phd-kerger/gbfs-go-adapter/models/v2.2/station_information"
	stationstatus "github.com/phd-kerger/gbfs-go-adapter/models/v2.2/station_status"
	systemalerts "github.com/phd-kerger/gbfs-go-adapter/models/v2.2/system_alerts"
	systemcalendar "github.com/phd-kerger/gbfs-go-adapter/models/v2.2/system_calendar"
	systemhours "github.com/phd-kerger/gbfs-go-adapter/models/v2.2/system_hours"
	systeminformation "github.com/phd-kerger/gbfs-go-adapter/models/v2.2/system_information"
	systempricingplans "github.com/phd-kerger/gbfs-go-adapter/models/v2.2/system_pricing_plans"
	systemregions "github.com/phd-kerger/gbfs-go-adapter/models/v2.2/system_regions"
	vehicle_types "github.com/phd-kerger/gbfs-go-adapter/models/v2.2/vehicle_types"
)

func TestGbfs22(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.2/gbfs.json", TestFixturesV22+"gbfs.json")
	var gbfsData gbfs.Gbfs
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestGbfsVersions22(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.2/gbfs_versions.json", TestFixturesV22+"gbfs_versions.json")
	var gbfsData gbfsversions.GbfsVersions
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestGeofencingZones22(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.2/geofencing_zones.json", TestFixturesV22+"geofencing_zones.json")
	var gbfsData geofencingzones.GeofencingZones
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestStationInformationPhysical22(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.2/station_information.json", TestFixturesV22+"station_information_physical_station.json")
	var gbfsData stationinformation.StationInformation
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestStationInformationVirtual22(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.2/station_information.json", TestFixturesV22+"station_information_virtual_station.json")
	var gbfsData stationinformation.StationInformation
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestStationStatus22(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.2/station_status.json", TestFixturesV22+"station_status.json")
	var gbfsData stationstatus.StationStatus
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestSystemAlerts22(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.2/system_alerts.json", TestFixturesV22+"system_alerts.json")
	var gbfsData systemalerts.SystemAlerts
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestSystemInformation22(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.2/system_information.json", TestFixturesV22+"system_information.json")
	var gbfsData systeminformation.SystemInformation
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestSystemPricingPlanA22(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.2/system_pricing_plans.json", TestFixturesV22+"system_pricing_plans_a.json")
	var gbfsData systempricingplans.SystemPricingPlans
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestSystemPricingPlanB22(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.2/system_pricing_plans.json", TestFixturesV22+"system_pricing_plans_b.json")
	var gbfsData systempricingplans.SystemPricingPlans
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestSystemRegions22(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.2/system_regions.json", TestFixturesV22+"system_regions.json")
	var gbfsData systemregions.SystemRegions
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestSystemCalendar22(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.2/system_calendar.json", TestFixturesV22+"system_calendar.json")
	var gbfsData systemcalendar.SystemCalendar
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestSystemOperatingHours22(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.2/system_hours.json", TestFixturesV22+"system_hours.json")
	var gbfsData systemhours.SystemHours
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestFreeBikeStatus22(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.2/free_bike_status.json", TestFixturesV22+"free_bike_status.json")
	var gbfsData freebikestatus.FreeBikeStatus
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestVehicleTypes22(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.2/vehicle_types.json", TestFixturesV22+"vehicle_types.json")
	var gbfsData vehicle_types.VehicleTypes
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}
