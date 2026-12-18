package main

import "sort"

func sampleLocations() []Location {
	return []Location{
		{VehicleID: "B1234XYZ", Latitude: -6.2080, Longitude: 106.8456, Timestamp: 1715003462},
		{VehicleID: "B1234XYZ", Latitude: -6.2080, Longitude: 106.8456, Timestamp: 1715003456},
		{VehicleID: "B1234XYZ", Latitude: -6.2088, Longitude: 106.8456, Timestamp: 1715003464},
		{VehicleID: "B1234XYZ", Latitude: -6.2088, Longitude: 106.8456, Timestamp: 1715003458},
		{VehicleID: "B1234XYZ", Latitude: -6.2087, Longitude: 106.8456, Timestamp: 1715003460},
	}
}

func Latest(locations []Location) (Location, bool) {
	if len(locations) == 0 {
		return Location{}, false
	}

	latest := locations[0]
	for _, loc := range locations[1:] {
		if loc.Timestamp > latest.Timestamp {
			latest = loc
		}
	}

	return latest, true
}

func InRange(locations []Location, start, end int64) []Location {
	result := []Location{}

	for _, loc := range locations {
		if loc.Timestamp >= start && loc.Timestamp <= end {
			result = append(result, loc)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Timestamp < result[j].Timestamp
	})

	return result
}
