package mapsearch

import (
	"math"
	"testing"
)

func TestCoordinateConversionRoundTripInChina(t *testing.T) {
	t.Parallel()

	wgsLat, wgsLng := 30.24, 120.14
	gcjLat, gcjLng := wgs84ToGCJ02(wgsLat, wgsLng)
	if math.Abs(gcjLat-wgsLat) < 0.001 || math.Abs(gcjLng-wgsLng) < 0.001 {
		t.Fatalf("wgs84ToGCJ02(%f,%f) = %f,%f, want shifted coordinate", wgsLat, wgsLng, gcjLat, gcjLng)
	}

	convertedLat, convertedLng := gcj02ToWGS84(gcjLat, gcjLng)
	assertNear(t, convertedLat, wgsLat, 0.00002)
	assertNear(t, convertedLng, wgsLng, 0.00002)
}

func TestCoordinateConversionLeavesOutsideChinaUnchanged(t *testing.T) {
	t.Parallel()

	lat, lng := 37.7749, -122.4194
	gcjLat, gcjLng := wgs84ToGCJ02(lat, lng)
	assertNear(t, gcjLat, lat, 0)
	assertNear(t, gcjLng, lng, 0)

	wgsLat, wgsLng := gcj02ToWGS84(lat, lng)
	assertNear(t, wgsLat, lat, 0)
	assertNear(t, wgsLng, lng, 0)
}

func assertNear(t *testing.T, got float64, want float64, tolerance float64) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Fatalf("got %f, want %f within %f", got, want, tolerance)
	}
}
