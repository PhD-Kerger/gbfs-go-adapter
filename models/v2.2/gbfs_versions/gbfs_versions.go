package gbfsversions

import (
	versions_v21 "github.com/phd-kerger/gbfs-go-adapter/models/v2.1/gbfs_versions"
)

// Lists all feed endpoints published according to versions of the GBFS documentation. (added in v1.1)
type GbfsVersions struct {
	versions_v21.GbfsVersions
}
