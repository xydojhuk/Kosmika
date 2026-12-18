package ephemeris

import "math"

func vsop87TDBMinusTTSeconds(jdTT float64) float64 {
	t := (jdTT - 2451545.0) / 36525.0

	return 0.001657*math.Sin(628.3076*t+6.2401) +
		0.000022*math.Sin(575.3385*t+4.2970) +
		0.000014*math.Sin(1256.6152*t+6.1969) +
		0.000005*math.Sin(606.9777*t+4.0212) +
		0.000005*math.Sin(52.9691*t+0.4444) +
		0.000002*math.Sin(21.3299*t+5.5431) +
		0.000010*t*math.Sin(628.3076*t+4.2490)
}

func vsop87TDBFromTT(jdTT float64) float64 {
	return jdTT + vsop87TDBMinusTTSeconds(jdTT)/86400.0
}
