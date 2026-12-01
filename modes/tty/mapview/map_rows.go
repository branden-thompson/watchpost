package mapview

// map_rows.go — the map's own Settings rows (0.19.6 D-25, design MS-4): the
// map names the rows it draws and answers, and the Settings window maps each
// of its row ids to one in its table's mapRow column (setup_rows.go).

// Row is one of the map's Settings rows; RowNone is any row that is
// not the map's. The detail rows are contiguous, in mapDetailLayers' order.
type Row uint8

// The map's rows, in the Settings window's focus order.
const (
	RowNone Row = iota
	RowOn
	RowDesc
	RowScale
	RowColours
	RowPlayback
	RowNearby
	RowRadarSource
	RowRadarAhead
	RowQuakes
	RowTempSource
	RowRainDetail
	RowUVCities
	RowPropRadius
	RowPropNoise
	RowPropRefresh
	RowPropReadings
	RowPropStations
	RowDetailLevel
	RowDetailBorders
	RowDetailWater
	RowDetailRivers
	RowDetailNames
	RowDetailRoads
	RowDetailRail
	RowDetailParks
	RowDetailNight
	RowClear
	RowLayers
)
