package vehicle_types

import (
	vehicle_types_v21 "github.com/phd-kerger/gbfs-go-adapter/models/v2.1/vehicle_types"
)

// Describes the types of vehicles that System operator has available for rent (added in
// v2.1-RC).
type VehicleTypes struct {
	vehicle_types_v21.VehicleTypes
}

type Data struct {
	vehicle_types_v21.Data
}

type VehicleType struct {
	vehicle_types_v21.VehicleType
}
