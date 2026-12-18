package ephemeris

import (
	"fmt"
	"math"
	"sync"

	"github.com/xydojhuk/Kosmika/astro/angle"
)

type Nutation struct {
	DPsiRad          float64
	DEpsRad          float64
	MeanObliquityRad float64
	TrueObliquityRad float64

	DPsiDeg          float64
	DEpsDeg          float64
	MeanObliquityDeg float64
	TrueObliquityDeg float64
}

const nutationCacheSize = 8

type nutationCacheEntry struct {
	jd    float64
	value nutationAngles
	used  bool
}

var nutationCache struct {
	sync.Mutex
	entries [nutationCacheSize]nutationCacheEntry
	next    int
}

func nutationCached(jdTT float64) (nutationAngles, error) {
	nutationCache.Lock()
	for i := range nutationCache.entries {
		e := &nutationCache.entries[i]
		if e.used && e.jd == jdTT {
			v := e.value
			nutationCache.Unlock()
			return v, nil
		}
	}
	nutationCache.Unlock()

	value, err := nutationIAU2000R06(jdTT)
	if err != nil {
		return nutationAngles{}, err
	}

	nutationCache.Lock()
	nutationCache.entries[nutationCache.next] = nutationCacheEntry{
		jd:    jdTT,
		value: value,
		used:  true,
	}
	nutationCache.next = (nutationCache.next + 1) % nutationCacheSize
	nutationCache.Unlock()

	return value, nil
}

func NutationAt(jdTT float64) (Nutation, error) {
	angles, err := nutationCached(jdTT)
	if err != nil {
		return Nutation{}, err
	}

	mean, err := meanObliquityIAU2006(jdTT)
	if err != nil {
		return Nutation{}, err
	}

	return Nutation{
		DPsiRad:          angles.LongitudeRad,
		DEpsRad:          angles.ObliquityRad,
		MeanObliquityRad: mean,
		TrueObliquityRad: mean + angles.ObliquityRad,

		DPsiDeg:          angle.Deg(angles.LongitudeRad),
		DEpsDeg:          angle.Deg(angles.ObliquityRad),
		MeanObliquityDeg: angle.Deg(mean),
		TrueObliquityDeg: angle.Deg(mean + angles.ObliquityRad),
	}, nil
}

func NutationMatrix(jdTT float64) ([3][3]float64, error) {
	m, err := nutationMatrixIAU2006(jdTT)
	if err != nil {
		return [3][3]float64{}, err
	}

	return [3][3]float64(m), nil
}

func EclipticToEquatorial(
	jdTT, lonDeg, latDeg float64,
) (raDeg, decDeg float64, err error) {
	if err := checkFiniteAngles(lonDeg, latDeg); err != nil {
		return 0, 0, err
	}

	ra, dec, err := trueEclipticToTrueEquatorial(
		jdTT,
		angle.Rad(lonDeg),
		angle.Rad(latDeg),
	)
	if err != nil {
		return 0, 0, err
	}

	return angle.Norm360(angle.Deg(ra)), angle.Deg(dec), nil
}

func EquatorialToEcliptic(
	jdTT, raDeg, decDeg float64,
) (lonDeg, latDeg float64, err error) {
	if err := checkFiniteAngles(raDeg, decDeg); err != nil {
		return 0, 0, err
	}

	nut, err := NutationAt(jdTT)
	if err != nil {
		return 0, 0, err
	}

	equatorial := nutationSphericalToVector(
		angle.Rad(raDeg),
		angle.Rad(decDeg),
	)

	ecliptic := nutationMatrixApply(
		nutationRotationX(nut.TrueObliquityRad),
		equatorial,
	)

	lon, lat := nutationVectorToSpherical(ecliptic)

	return angle.Norm360(angle.Deg(lon)), angle.Deg(lat), nil
}

func checkFiniteAngles(a, b float64) error {
	if math.IsNaN(a) || math.IsInf(a, 0) || math.IsNaN(b) || math.IsInf(b, 0) {
		return fmt.Errorf("non-finite angle: %v, %v", a, b)
	}

	return nil
}
