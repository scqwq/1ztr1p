package model

import "math"

type GeoPoint struct {
	Lng float64 `json:"lng"`
	Lat float64 `json:"lat"`
}

func (p GeoPoint) Valid() bool {
	return p.Lat >= -90 && p.Lat <= 90 && p.Lng >= -180 && p.Lng <= 180
}

// ValidTransferArea expects the perimeter in the order start, side, end, side.
func ValidTransferArea(area []GeoPoint) bool {
	if len(area) != 4 {
		return false
	}
	for _, p := range area {
		if !p.Valid() || math.Abs(p.Lng-area[0].Lng) > 90 {
			return false
		}
	}
	return cross(area[0], area[2], area[1])*cross(area[0], area[2], area[3]) < -1e-16
}

func PointInTransferArea(area []GeoPoint, p GeoPoint) bool {
	inside := false
	for i, a := range area {
		b := area[(i+1)%len(area)]
		if math.Abs(cross(a, b, p)) < 1e-8 &&
			p.Lng >= math.Min(a.Lng, b.Lng) && p.Lng <= math.Max(a.Lng, b.Lng) &&
			p.Lat >= math.Min(a.Lat, b.Lat) && p.Lat <= math.Max(a.Lat, b.Lat) {
			return true
		}
		if (a.Lat > p.Lat) != (b.Lat > p.Lat) && p.Lng < (b.Lng-a.Lng)*(p.Lat-a.Lat)/(b.Lat-a.Lat)+a.Lng {
			inside = !inside
		}
	}
	return inside
}

func cross(a, b, p GeoPoint) float64 {
	return (b.Lng-a.Lng)*(p.Lat-a.Lat) - (b.Lat-a.Lat)*(p.Lng-a.Lng)
}
