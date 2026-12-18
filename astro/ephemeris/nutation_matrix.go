package ephemeris

import (
	"fmt"
	"math"
)

type nutationRotationMatrix [3][3]float64

type nutationVector [3]float64

func meanObliquityIAU2006(jdTT float64) (float64, error) {
	if math.IsNaN(jdTT) || math.IsInf(jdTT, 0) {
		return 0, fmt.Errorf("invalid Julian date")
	}

	t := (jdTT - 2451545.0) / 36525.0

	arcsec := 84381.406 +
		t*(-46.836769+
			t*(-0.0001831+
				t*(0.00200340+
					t*(-0.000000576-
						0.0000000434*t))))

	return arcsec * nutationArcsecToRad, nil
}

func nutationRotationX(phi float64) nutationRotationMatrix {
	c := math.Cos(phi)
	s := math.Sin(phi)

	return nutationRotationMatrix{
		{1, 0, 0},
		{0, c, s},
		{0, -s, c},
	}
}

func nutationRotationZ(phi float64) nutationRotationMatrix {
	c := math.Cos(phi)
	s := math.Sin(phi)

	return nutationRotationMatrix{
		{c, s, 0},
		{-s, c, 0},
		{0, 0, 1},
	}
}

func nutationMatrixMultiply(
	a, b nutationRotationMatrix,
) nutationRotationMatrix {
	var result nutationRotationMatrix

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			for k := 0; k < 3; k++ {
				result[i][j] += a[i][k] * b[k][j]
			}
		}
	}

	return result
}

func nutationMatrixApply(
	matrix nutationRotationMatrix,
	vector nutationVector,
) nutationVector {
	var result nutationVector

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			result[i] += matrix[i][j] * vector[j]
		}
	}

	return result
}

func nutationMatrixIAU2006(jdTT float64) (nutationRotationMatrix, error) {
	nutation, err := nutationIAU2000R06(jdTT)
	if err != nil {
		return nutationRotationMatrix{}, err
	}

	eps, err := meanObliquityIAU2006(jdTT)
	if err != nil {
		return nutationRotationMatrix{}, err
	}

	rx1 := nutationRotationX(eps)
	rz := nutationRotationZ(-nutation.LongitudeRad)
	rx2 := nutationRotationX(-(eps + nutation.ObliquityRad))

	return nutationMatrixMultiply(
		rx2,
		nutationMatrixMultiply(rz, rx1),
	), nil
}

func nutationSphericalToVector(
	longitudeRad, latitudeRad float64,
) nutationVector {
	cosLat := math.Cos(latitudeRad)

	return nutationVector{
		cosLat * math.Cos(longitudeRad),
		cosLat * math.Sin(longitudeRad),
		math.Sin(latitudeRad),
	}
}

func nutationVectorToSpherical(
	vector nutationVector,
) (longitudeRad, latitudeRad float64) {
	longitudeRad = math.Atan2(vector[1], vector[0])

	if longitudeRad < 0 {
		longitudeRad += 2 * math.Pi
	}

	latitudeRad = math.Atan2(
		vector[2],
		math.Hypot(vector[0], vector[1]),
	)

	return longitudeRad, latitudeRad
}

func meanEclipticToTrueEquatorial(
	jdTT float64,
	longitudeRad, latitudeRad float64,
) (rightAscensionRad, declinationRad float64, err error) {
	eps, err := meanObliquityIAU2006(jdTT)
	if err != nil {
		return 0, 0, err
	}

	matrix, err := nutationMatrixIAU2006(jdTT)
	if err != nil {
		return 0, 0, err
	}

	eclipticVector := nutationSphericalToVector(
		longitudeRad,
		latitudeRad,
	)

	meanEquatorialVector := nutationMatrixApply(
		nutationRotationX(-eps),
		eclipticVector,
	)

	trueEquatorialVector := nutationMatrixApply(
		matrix,
		meanEquatorialVector,
	)

	rightAscensionRad, declinationRad = nutationVectorToSpherical(
		trueEquatorialVector,
	)

	return rightAscensionRad, declinationRad, nil
}

func trueEclipticToTrueEquatorial(
	jdTT float64,
	longitudeRad, latitudeRad float64,
) (rightAscensionRad, declinationRad float64, err error) {
	eps, err := meanObliquityIAU2006(jdTT)
	if err != nil {
		return 0, 0, err
	}

	nutation, err := nutationIAU2000R06(jdTT)
	if err != nil {
		return 0, 0, err
	}

	trueObliquity := eps + nutation.ObliquityRad

	eclipticVector := nutationSphericalToVector(
		longitudeRad,
		latitudeRad,
	)

	equatorialVector := nutationMatrixApply(
		nutationRotationX(-trueObliquity),
		eclipticVector,
	)

	rightAscensionRad, declinationRad = nutationVectorToSpherical(
		equatorialVector,
	)

	return rightAscensionRad, declinationRad, nil
}
