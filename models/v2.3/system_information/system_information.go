package system_information

import (
	"github.com/phd-kerger/gbfs-go-adapter/common"
	system_information_v22 "github.com/phd-kerger/gbfs-go-adapter/models/v2.2/system_information"
)

// Details including system operator, system location, year implemented, URL, contact info,
// time zone.
type SystemInformation struct {
	system_information_v22.SystemInformation
	// Response data in the form of name:value pairs.
	Data Data `json:"data"`
}

// Response data in the form of name:value pairs.
type Data struct {
	system_information_v22.Data
	// An object where each key defines one of the items listed below (added in v2.3-RC).
	BrandAssets *common.BrandAssets `json:"brand_assets,omitempty"`
	// The date that the privacy policy provided at privacy_url was last updated (added in v2.3-RC).
	PrivacyLastUpdated *string `json:"privacy_last_updated,omitempty"`
	// A fully qualified URL pointing to the privacy policy for the service (added in v2.3-RC).
	PrivacyURL *common.URL `json:"privacy_url,omitempty"`
	// The date that the terms of service provided at terms_url were last updated (added in v2.3-RC).
	TermsLastUpdated *common.Date `json:"terms_last_updated,omitempty"`
	// A fully qualified URL pointing to the terms of service (added in v2.3-RC).
	TermsURL *common.URL `json:"terms_url,omitempty"`
}
