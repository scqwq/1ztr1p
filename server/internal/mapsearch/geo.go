package mapsearch

import (
	"math"
	"strconv"
	"strings"
)

func parseLocation(raw string) (float64, float64) {
	parts := strings.Split(strings.TrimSpace(raw), ",")
	if len(parts) != 2 {
		return 0, 0
	}
	lng, _ := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	lat, _ := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	return lat, lng
}

func formatLocation(lat float64, lng float64) string {
	return strconv.FormatFloat(lng, 'f', 6, 64) + "," + strconv.FormatFloat(lat, 'f', 6, 64)
}

func haversineMeters(lat1 float64, lng1 float64, lat2 float64, lng2 float64) int {
	const earthRadius = 6371000.0
	dLat := degreesToRadians(lat2 - lat1)
	dLng := degreesToRadians(lng2 - lng1)
	lat1Rad := degreesToRadians(lat1)
	lat2Rad := degreesToRadians(lat2)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return int(math.Round(earthRadius * c))
}

func degreesToRadians(value float64) float64 {
	return value * math.Pi / 180
}

func max(a int, b int) int {
	if a > b {
		return a
	}
	return b
}
