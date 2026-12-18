package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
)

type Location struct {
	VehicleID string  `json:"vehicle_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timestamp int64   `json:"timestamp"`
}

func ValidateLocation(location Location) error {
	if strings.TrimSpace(location.VehicleID) == "" {
		return errors.New("vehicle_id is required")
	}
	if location.Latitude < -90 || location.Latitude > 90 {
		return errors.New("latitude is out of range")
	}
	if location.Longitude < -180 || location.Longitude > 180 {
		return errors.New("longitude is out of range")
	}
	if location.Timestamp <= 0 {
		return errors.New("timestamp is required")
	}
	return nil
}

func main() {
	payload := []byte(`{"vehicle_id":"B1234XYZ","latitude":-6.2088,"longitude":106.8456,"timestamp":1715003456}`)

	var location Location

	if err := json.Unmarshal(payload, &location); err != nil {
		log.Fatal(err)
	}

	if err := ValidateLocation(location); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%s: %.4f, %.4f\n", location.VehicleID, location.Latitude, location.Longitude)
}
