# Test Fixtures for GBFS

This directory contains JSON files used to test GBFS models for versions v2.0, v2.1, v2.2, v2.3, v3.0, and v3.1-RC3. The test fixtures help ensure that the models are correctly implemented and can handle the expected data formats.

These test fixtures are based on the GitHub specification examples from [MobilityData/gbfs](https://github.com/MobilityData/gbfs) for their respective versions.

## Deviations

In some situations, it is necessary to deviate from the original specification examples. These deviations are documented below.

### v2.0:
- In `gbfs.json`, `station_status` was added alongside `station_information` to satisfy the conditional feed requirement.
- In `gbfs.json`, `gbfs_versions.json`, and `system_hours.json`, `last_updated` was updated from `1434054678` to `1609866247` to satisfy the schema's minimum POSIX timestamp (`1450155600`).
- Feeds without complete standalone JSON examples in the v2.0 markdown (`free_bike_status.json`, `station_information.json`, `station_status.json`, `system_alerts.json`, `system_calendar.json`, `system_information.json`, `system_pricing_plans.json`, `system_regions.json`) were adapted from the v2.1 examples to conform strictly to v2.0 (including uppercase `rental_methods` and alert `type` enums).

### v2.1:
- In `gbfs.json`, `station_status` was added alongside `station_information`.
- In `geofencing_zones.json`, `geofencing_zones` was unwrapped from an array to a `FeatureCollection` object and `rules` was wrapped in an array to match the v2.1 specification and schema.
- In `system_information.json`, missing quotes around `feed_contact_email` were added to make valid JSON.
- In `station_information_virtual_station.json`, `station_name` was corrected to `name` and required `lat`/`lon` coordinates were added.
- In `free_bike_status.json`, `pricing_plan_id` (introduced in v2.2) was removed.
- `system_pricing_plans.json` was added as the v2.1 markdown did not include an inline example block.
- In `system_alerts.json`, the literal line break inside `description` was escaped.

### v2.2:
- In `gbfs.json`, `station_status` was added alongside `station_information`.
- In `system_information.json`, a trailing comma was removed to make valid JSON.
- In `station_information_virtual_station.json`, `station_name` was corrected to `name` and required `lat`/`lon` coordinates were added.
- In `system_alerts.json`, the literal line break inside `description` was escaped.

### v3.0:
- In geofencing_zones.json, the ride_through_allowed field was added to data.geofencing_zones.features[0].properties.rules[0] to comply with the schema. This change was made in a later version (https://github.com/MobilityData/gbfs/pull/651).
