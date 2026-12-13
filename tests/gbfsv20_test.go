package tests

import (
	"encoding/json"
	"testing"

	freebikestatus "github.com/phd-kerger/gbfs-go-adapter/models/v2.0/free_bike_status"
	gbfs "github.com/phd-kerger/gbfs-go-adapter/models/v2.0/gbfs"
	gbfsversions "github.com/phd-kerger/gbfs-go-adapter/models/v2.0/gbfs_versions"
	stationinformation "github.com/phd-kerger/gbfs-go-adapter/models/v2.0/station_information"
	stationstatus "github.com/phd-kerger/gbfs-go-adapter/models/v2.0/station_status"
	systemalerts "github.com/phd-kerger/gbfs-go-adapter/models/v2.0/system_alerts"
	systemcalendar "github.com/phd-kerger/gbfs-go-adapter/models/v2.0/system_calendar"
	systemhours "github.com/phd-kerger/gbfs-go-adapter/models/v2.0/system_hours"
	systeminformation "github.com/phd-kerger/gbfs-go-adapter/models/v2.0/system_information"
	systempricingplans "github.com/phd-kerger/gbfs-go-adapter/models/v2.0/system_pricing_plans"
	systemregions "github.com/phd-kerger/gbfs-go-adapter/models/v2.0/system_regions"
)

func TestGbfs20(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.0/gbfs.json", TestFixturesV20+"gbfs.json")
	var gbfsData gbfs.Gbfs
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestGbfsVersions20(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.0/gbfs_versions.json", TestFixturesV20+"gbfs_versions.json")
	var gbfsData gbfsversions.GbfsVersions
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestStationInformation20(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.0/station_information.json", TestFixturesV20+"station_information.json")
	var gbfsData stationinformation.StationInformation
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestStationStatus20(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.0/station_status.json", TestFixturesV20+"station_status.json")
	var gbfsData stationstatus.StationStatus
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestSystemAlerts20(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.0/system_alerts.json", TestFixturesV20+"system_alerts.json")
	var gbfsData systemalerts.SystemAlerts
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestSystemInformation20(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.0/system_information.json", TestFixturesV20+"system_information.json")
	var gbfsData systeminformation.SystemInformation
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestSystemPricingPlans20(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.0/system_pricing_plans.json", TestFixturesV20+"system_pricing_plans.json")
	var gbfsData systempricingplans.SystemPricingPlans
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestSystemRegions20(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.0/system_regions.json", TestFixturesV20+"system_regions.json")
	var gbfsData systemregions.SystemRegions
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestSystemCalendar20(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.0/system_calendar.json", TestFixturesV20+"system_calendar.json")
	var gbfsData systemcalendar.SystemCalendar
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestSystemOperatingHours20(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.0/system_hours.json", TestFixturesV20+"system_hours.json")
	var gbfsData systemhours.SystemHours
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}

func TestFreeBikeStatus20(t *testing.T) {
	schemaLoader, jsonData := loadSchemaAndFixture(t, "../schemas/v2.0/free_bike_status.json", TestFixturesV20+"free_bike_status.json")
	var gbfsData freebikestatus.FreeBikeStatus
	err := json.Unmarshal(jsonData, &gbfsData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	validateSchemaToUnmarshal(t, schemaLoader, gbfsData)
}
