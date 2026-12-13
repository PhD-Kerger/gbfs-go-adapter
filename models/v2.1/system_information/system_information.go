package system_information

import (
	system_information_v20 "github.com/phd-kerger/gbfs-go-adapter/models/v2.0/system_information"
)

// Details including system operator, system location, year implemented, URL, contact info,
// time zone.
type SystemInformation struct {
	system_information_v20.SystemInformation
}

type Data struct {
	system_information_v20.Data
}
