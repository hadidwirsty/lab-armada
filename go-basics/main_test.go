package main

import (
	"testing"
)

func TestValidateLocation(t *testing.T) {
	tests := []struct {
		name    string
		input   Location
		wantErr bool
	}{
		{
			name:    "valid sample",
			input:   Location{VehicleID: "B1234XYZ", Latitude: -6.2088, Longitude: 106.8456, Timestamp: 1715003456},
			wantErr: false,
		},
		{
			name: "empty vehicle_id",
			input: Location{
				VehicleID: "",
				Latitude:  -6.2088,
				Longitude: 106.8456,
				Timestamp: 1715003456,
			},
			wantErr: true,
		},
		{
			name: "latitude out of range",
			input: Location{
				VehicleID: "B1234XYZ",
				Latitude:  91,
				Longitude: 106.8456,
				Timestamp: 1715003456,
			},
			wantErr: true,
		},
		{
			name: "longitude out of range",
			input: Location{
				VehicleID: "B1234XYZ",
				Latitude:  -6.2088,
				Longitude: 181,
				Timestamp: 1715003456,
			},
			wantErr: true,
		},
		{
			name: "zero timestamp",
			input: Location{
				VehicleID: "B1234XYZ",
				Latitude:  -6.2088,
				Longitude: 106.8456,
				Timestamp: 0,
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateLocation(tc.input)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ValidateLocation() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
