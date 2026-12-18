package angle

import "math"

func Norm360(deg float64) float64 {
	r := math.Mod(deg, 360)
	if r < 0 {
		r += 360
	}
	if r >= 360 || r == 0 {
		return 0
	}
	return r
}

func Rad(deg float64) float64 {
	return deg * math.Pi / 180
}

func Deg(rad float64) float64 {
	return rad * 180 / math.Pi
}
