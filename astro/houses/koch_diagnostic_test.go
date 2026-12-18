package houses

import (
	"fmt"
	"testing"
)

func TestKochDiagnostic(t *testing.T) {
	tests := []struct {
		name      string
		lst       float64
		obliquity float64
		latitude  float64
	}{
		{
			name:      "Rostov",
			lst:       289.78667,
			obliquity: 23.43821,
			latitude:  47.23135,
		},
		{
			name:      "Equator",
			lst:       289.78667,
			obliquity: 23.43821,
			latitude:  0,
		},
		{
			name:      "Southern hemisphere",
			lst:       289.78667,
			obliquity: 23.43821,
			latitude:  -47.23135,
		},
		{
			name:      "Northern high latitude",
			lst:       100,
			obliquity: 23.43821,
			latitude:  66.5,
		},
		{
			name:      "Southern high latitude",
			lst:       100,
			obliquity: 23.43821,
			latitude:  -66.5,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h, err := Koch(
				tc.lst,
				tc.obliquity,
				tc.latitude,
			)

			if err != nil {
				t.Fatalf("Koch error: %v", err)
			}

			fmt.Printf("\n=== %s ===\n", tc.name)
			fmt.Printf("LST: %.8f\n", tc.lst)
			fmt.Printf("Latitude: %.8f\n", tc.latitude)
			fmt.Printf("ASC: %.10f\n", h.ASC)
			fmt.Printf("MC: %.10f\n", h.MC)

			for i, cusp := range h.Cusps {
				fmt.Printf("House %02d: %.10f\n", i+1, cusp)
			}
		})
	}
}
