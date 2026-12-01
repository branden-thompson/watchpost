package mapview

// map_rows.go — the map's own Settings rows (0.19.6 D-25, design MS-4): the
// map names the rows it draws and answers, and the Settings window maps each
// of its row ids to one in its table's mapRow column (setup_rows.go).

// MapRow is one of the map's Settings rows; MapRowNone is any row that is
// not the map's. The detail rows are contiguous, in mapDetailLayers' order.
type MapRow uint8

// The map's rows, in the Settings window's focus order.
const (
	MapRowNone MapRow = iota
	MapRowOn
	MapRowDesc
	MapRowScale
	MapRowColours
	MapRowPlayback
	MapRowNearby
	MapRowRadarSource
	MapRowRadarAhead
	MapRowQuakes
	MapRowTempSource
	MapRowRainDetail
	MapRowUVCities
	MapRowPropRadius
	MapRowPropNoise
	MapRowPropRefresh
	MapRowPropReadings
	MapRowPropStations
	MapRowDetailLevel
	MapRowDetailBorders
	MapRowDetailWater
	MapRowDetailRivers
	MapRowDetailNames
	MapRowDetailRoads
	MapRowDetailRail
	MapRowDetailParks
	MapRowDetailNight
	MapRowClear
	MapRowLayers
)
