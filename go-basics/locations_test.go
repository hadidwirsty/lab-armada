package main

import "testing"

func TestLatest(t *testing.T) {
	tests := []struct {
		name   string
		input  []Location
		wantTS int64
		wantOK bool
	}{
		{
			name:   "unsorted samples",
			input:  sampleLocations(),
			wantTS: 1715003464,
			wantOK: true,
		},
		{
			name:   "empty slice",
			input:  []Location{},
			wantTS: 0,
			wantOK: false,
		},
		{
			name:   "nil slice",
			input:  []Location(nil),
			wantTS: 0,
			wantOK: false,
		},
		{
			name: "single element match",
			input: []Location{
				{VehicleID: "B1234XYZ", Latitude: -6.2080, Longitude: 106.8456, Timestamp: 1715003464},
			},
			wantTS: 1715003464,
			wantOK: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := Latest(tc.input)
			if ok != tc.wantOK {
				t.Fatalf("Latest() ok = %v, want %v", ok, tc.wantOK)
			}
			if ok && got.Timestamp != tc.wantTS {
				t.Fatalf("Latest() timestamp = %d, want %d", got.Timestamp, tc.wantTS)
			}
		})
	}
}

func TestInRange(t *testing.T) {
	tests := []struct {
		name    string
		input   []Location
		start   int64
		end     int64
		wantLen int
		wantTS  []int64
	}{
		{
			name:    "range match 3 data",
			input:   sampleLocations(),
			start:   1715003458,
			end:     1715003462,
			wantLen: 3,
			wantTS:  []int64{1715003458, 1715003460, 1715003462},
		},
		{
			name:    "range outside data",
			input:   sampleLocations(),
			start:   1715003500,
			end:     1715003600,
			wantLen: 0,
			wantTS:  []int64{},
		},
		{
			name:    "empty slice",
			input:   []Location{},
			start:   1715003458,
			end:     1715003462,
			wantLen: 0,
			wantTS:  []int64{},
		},
		{
			name:    "nil slice",
			input:   []Location(nil),
			start:   1715003458,
			end:     1715003462,
			wantLen: 0,
			wantTS:  []int64{},
		},
		{
			name: "single element match",
			input: []Location{
				{VehicleID: "B1234XYZ", Latitude: -6.2087, Longitude: 106.8456, Timestamp: 1715003460},
			},
			start:   1715003458,
			end:     1715003462,
			wantLen: 1,
			wantTS:  []int64{1715003460},
		},
		{
			name:    "start equals end",
			input:   sampleLocations(),
			start:   1715003460,
			end:     1715003460,
			wantLen: 1,
			wantTS:  []int64{1715003460},
		},
		{
			name:    "start greater than end",
			input:   sampleLocations(),
			start:   1715003462,
			end:     1715003458,
			wantLen: 0,
			wantTS:  []int64{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := InRange(tc.input, tc.start, tc.end)
			if got == nil {
				t.Fatal("InRange() returned nil, want non-nil slice")
			}
			if len(got) != tc.wantLen {
				t.Fatalf("InRange() len = %d, want %d", len(got), tc.wantLen)
			}
			for i, want := range tc.wantTS {
				if got[i].Timestamp != want {
					t.Fatalf("InRange()[%d].Timestamp = %d, want %d", i, got[i].Timestamp, want)
				}
			}
		})
	}
}
