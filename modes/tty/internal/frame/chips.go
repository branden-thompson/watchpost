package frame

// chips.go — a source's chip, one way everywhere (0.18.0 D-134): the map's
// badges, the credits and the Status window draw it alike (0.19.6 design
// MS-3).

import (
	"strings"

	"github.com/branden-thompson/watchpost/platform/render"
)

// chipGrounds are the sources' chips' grounds, by the name a chip shows
// (D-83, D-134): every source its own.
var chipGrounds = map[string]render.Token{
	"MRMS": render.MapRadarMRMSBG, "IEM": render.MapRadarIEMBG, "HRRR": render.MapRadarModelBG,
	"NWS": render.MapChipNWSBG, "NDFD": render.MapChipNDFDBG, "O-METEO": render.MapChipOMeteoBG,
	"USGS": render.MapChipUSGSBG, "NIFC": render.MapChipNIFCBG, "HMS": render.MapChipHMSBG,
	"NDBC": render.MapChipNDBCBG, "CO-OPS": render.MapChipCOOPSBG, "AIRNOW": render.MapChipAirNowBG,
	"EPA":       render.MapChipEPABG, // UV's cold start (D-167)
	"NHC":       render.MapChipNHCBG, // the credits' sources without a map layer yet (D-235)
	"NWR":       render.MapChipNWRBG,
	"FIRMS":     render.MapChipFIRMSBG,
	"RELAYS":    render.MapChipRelaysBG,
	"GEONAMES":  render.MapChipGeoNamesBG,
	"OFM":       render.MapChipOFMBG,
	"PIPER":     render.MapChipPiperBG,
	"SWPC":      render.MapChipSWPCBG, // the Propagation mode's sources (0.19.0 FR-4.1)
	"PYIRI":     render.MapChipPyIRIBG,
	"IGRF-14":   render.MapChipIGRFBG,
	"GIRO":      render.MapChipGIROBG,
	"ITUHFPROP": render.MapChipITUBG,
	"P.372":     render.MapChipITUBG, // ITU's blue, as ITUHFProp's: the noise constants (go-ionomaps NOTICE 5)
	"MUF(3000)": render.MapChipMUFBG, // the Propagation mode's fields (D-165)
	"foF2":      render.MapChipFoF2BG,
	"RECORDED":  render.MapChipRecordedBG, // not a source: the history, appended after one (D-173, D-178)
}

// HasChip reports whether a source has a chip of its own, so the app can
// hold every source it names to one (D-134).
func HasChip(name string) bool {
	_, ok := chipGrounds[name]
	return ok
}

// ChipFace is a source's chip, one way everywhere (D-134, the HUM LEAD's
// "<space><space><label><space><space>"): its name, bold, black or white as
// reads the more, on the source's own ground. MRMS≈ is MRMS's (D-132).
func ChipFace(face string) string {
	ground, ok := chipGrounds[strings.TrimRight(face, "≈~")]
	if !ok {
		return "  " + face + "  "
	}
	return render.TintRaw("  "+face+"  ", render.ChipTones(ground))
}
