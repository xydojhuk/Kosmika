package houses

import (
	"fmt"
	"math"

	"github.com/xydojhuk/Kosmika/astro/angle"
	"github.com/xydojhuk/Kosmika/astro/structs"
)

type HouseSystem string

const SystemKoch HouseSystem = "koch"

func validateGeographicLatitude(latitudeDeg float64) error {
	if math.IsNaN(latitudeDeg) || math.IsInf(latitudeDeg, 0) {
		return fmt.Errorf("invalid latitude: %v", latitudeDeg)
	}
	if latitudeDeg < -90 || latitudeDeg > 90 {
		return fmt.Errorf("latitude %.4f is outside the range -90..90", latitudeDeg)
	}
	return nil
}

func validateCusps(h *structs.ChartHouses) (*structs.ChartHouses, error) {
	if h == nil {
		return nil, fmt.Errorf("failed to calculate houses: empty result")
	}
	for i, c := range h.Cusps {
		if math.IsNaN(c) || math.IsInf(c, 0) {
			return nil, fmt.Errorf("invalid cusp for house %d: %v", i+1, c)
		}
		h.Cusps[i] = angle.Norm360(c)
	}
	h.ASC = angle.Norm360(h.ASC)
	h.MC = angle.Norm360(h.MC)
	h.DSC = angle.Norm360(h.DSC)
	h.IC = angle.Norm360(h.IC)
	return h, nil
}

func ArcSpanDeg(startDeg, endDeg float64) float64 {
	span := angle.Norm360(endDeg - startDeg)
	if span == 0 {
		return 360
	}
	return span
}

func AngleInSector(deg, startDeg, endDeg float64) bool {
	return angle.Norm360(deg-startDeg) < ArcSpanDeg(startDeg, endDeg)
}

func Compute(system HouseSystem, lstDeg, obliquityDeg, latitudeDeg float64) (*structs.ChartHouses, error) {
	if system != "" && system != SystemKoch {
		return nil, fmt.Errorf("unknown house system %q; only Koch is supported", system)
	}
	h, err := Koch(lstDeg, obliquityDeg, latitudeDeg)
	if err != nil {
		return nil, err
	}
	return validateCusps(h)
}
