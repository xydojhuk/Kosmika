package ephemeris

import (
	"math"
	"sync"
	"testing"

	"github.com/xydojhuk/Kosmika/astro/angle"
)

var testEpochs = []float64{
	2415020.5, 2440587.5, 2451545.0, 2453736.5, 2459580.25,
	2461383.000800741, 2470000.5, 2488070.5,
}

func arcsec(rad float64) float64 { return rad / nutationArcsecToRad }

func TestNutationAtSOFAReference(t *testing.T) {
	n, err := NutationAt(2453736.5)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(n.DPsiRad-(-0.9630912025820308797e-5)) > 1e-12 {
		t.Errorf("dpsi %.16e", n.DPsiRad)
	}
	if math.Abs(n.DEpsRad-0.4063238496887249798e-4) > 1e-12 {
		t.Errorf("deps %.16e", n.DEpsRad)
	}
	if math.Abs(n.TrueObliquityRad-(n.MeanObliquityRad+n.DEpsRad)) > 1e-18 {
		t.Error("true obliquity != mean + deps")
	}
	if math.Abs(n.DPsiDeg-angle.Deg(n.DPsiRad)) > 1e-15 {
		t.Error("deg/rad mismatch")
	}
}

func TestNutationMeeusExample22a(t *testing.T) {
	n, err := NutationAt(2446895.5)
	if err != nil {
		t.Fatal(err)
	}
	checks := []struct {
		name      string
		got, want float64
		tol       float64
	}{
		{"dpsi", arcsec(n.DPsiRad), -3.788, 0.02},
		{"deps", arcsec(n.DEpsRad), 9.443, 0.01},
		{"eps0", arcsec(n.MeanObliquityRad), 23*3600 + 26*60 + 27.407, 0.05},
		{"eps", arcsec(n.TrueObliquityRad), 23*3600 + 26*60 + 36.850, 0.05},
	}
	for _, c := range checks {
		if math.Abs(c.got-c.want) > c.tol {
			t.Errorf("%s: got %.4f″ want %.4f″", c.name, c.got, c.want)
		}
	}
}

func TestEclipticToEquatorialMeeus13a(t *testing.T) {
	eps := angle.Rad(23.4392911)
	v := nutationSphericalToVector(angle.Rad(113.215630), angle.Rad(6.684170))
	v = nutationMatrixApply(nutationRotationX(-eps), v)
	ra, dec := nutationVectorToSpherical(v)
	if math.Abs(angle.Deg(ra)-116.328942) > 2e-6 {
		t.Errorf("RA %.6f", angle.Deg(ra))
	}
	if math.Abs(angle.Deg(dec)-28.026183) > 2e-6 {
		t.Errorf("Dec %.6f", angle.Deg(dec))
	}
}

func TestEclipticToEquatorialClosedForm(t *testing.T) {
	for _, jd := range testEpochs {
		n, err := NutationAt(jd)
		if err != nil {
			t.Fatal(err)
		}
		eps := n.TrueObliquityRad
		for lon := 0.0; lon < 360; lon += 17 {
			for lat := -80.0; lat <= 80; lat += 16 {
				l, b := angle.Rad(lon), angle.Rad(lat)
				wantRA := math.Atan2(math.Sin(l)*math.Cos(eps)-math.Tan(b)*math.Sin(eps), math.Cos(l))
				wantDec := math.Asin(math.Sin(b)*math.Cos(eps) + math.Cos(b)*math.Sin(eps)*math.Sin(l))

				ra, dec, err := EclipticToEquatorial(jd, lon, lat)
				if err != nil {
					t.Fatal(err)
				}
				dRA := math.Remainder(angle.Rad(ra)-wantRA, 2*math.Pi)
				if math.Abs(dRA) > 1e-11 || math.Abs(angle.Rad(dec)-wantDec) > 1e-11 {
					t.Fatalf("jd %.1f λ=%v β=%v: RA %.10f/%.10f Dec %.10f/%.10f",
						jd, lon, lat, ra, angle.Deg(wantRA), dec, angle.Deg(wantDec))
				}
			}
		}
	}
}

func TestEclipticEquatorialRoundTrip(t *testing.T) {
	for _, jd := range testEpochs {
		for lon := 0.5; lon < 360; lon += 23 {
			for lat := -85.0; lat <= 85; lat += 17 {
				ra, dec, err := EclipticToEquatorial(jd, lon, lat)
				if err != nil {
					t.Fatal(err)
				}
				l2, b2, err := EquatorialToEcliptic(jd, ra, dec)
				if err != nil {
					t.Fatal(err)
				}
				if math.Abs(math.Remainder(l2-lon, 360)) > 1e-9 || math.Abs(b2-lat) > 1e-9 {
					t.Fatalf("jd %.1f (%v,%v) -> (%v,%v)", jd, lon, lat, l2, b2)
				}
			}
		}
	}
}

func TestEclipticToEquatorialSpecialPoints(t *testing.T) {
	const jd = 2461383.000800741
	n, _ := NutationAt(jd)

	ra, dec, _ := EclipticToEquatorial(jd, 0, 0)
	if math.Abs(ra) > 1e-9 && math.Abs(ra-360) > 1e-9 || math.Abs(dec) > 1e-9 {
		t.Errorf("equinox point: %v %v", ra, dec)
	}
	ra, dec, _ = EclipticToEquatorial(jd, 90, 0)
	if math.Abs(ra-90) > 1e-9 || math.Abs(dec-n.TrueObliquityDeg) > 1e-9 {
		t.Errorf("solstice: %v %v", ra, dec)
	}
	ra, dec, _ = EclipticToEquatorial(jd, 270, 0)
	if math.Abs(ra-270) > 1e-9 || math.Abs(dec+n.TrueObliquityDeg) > 1e-9 {
		t.Errorf("winter solstice: %v %v", ra, dec)
	}
	_, dec, _ = EclipticToEquatorial(jd, 123, 90)
	if math.Abs(dec-(90-n.TrueObliquityDeg)) > 1e-9 {
		t.Errorf("ecliptic pole dec %v", dec)
	}
}

func TestEclipticToEquatorialRejectsBadInput(t *testing.T) {
	if _, _, err := EclipticToEquatorial(math.NaN(), 10, 0); err == nil {
		t.Error("NaN JD accepted")
	}
	if _, _, err := EclipticToEquatorial(2461383, math.Inf(1), 0); err == nil {
		t.Error("Inf longitude accepted")
	}
	if _, _, err := EquatorialToEcliptic(2461383, 0, math.NaN()); err == nil {
		t.Error("NaN dec accepted")
	}
}

func TestNutationMatrixProperties(t *testing.T) {
	for _, jd := range testEpochs {
		m, err := NutationMatrix(jd)
		if err != nil {
			t.Fatal(err)
		}
		det := m[0][0]*(m[1][1]*m[2][2]-m[1][2]*m[2][1]) -
			m[0][1]*(m[1][0]*m[2][2]-m[1][2]*m[2][0]) +
			m[0][2]*(m[1][0]*m[2][1]-m[1][1]*m[2][0])
		if math.Abs(det-1) > 1e-14 {
			t.Errorf("jd %.1f det %.16f", jd, det)
		}

		n, _ := NutationAt(jd)
		c, s := math.Cos(n.MeanObliquityRad), math.Sin(n.MeanObliquityRad)
		approx := [3][3]float64{
			{1, -n.DPsiRad * c, -n.DPsiRad * s},
			{n.DPsiRad * c, 1, -n.DEpsRad},
			{n.DPsiRad * s, n.DEpsRad, 1},
		}
		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				if math.Abs(m[i][j]-approx[i][j]) > 1e-8 {
					t.Errorf("jd %.1f [%d][%d]: %.3e vs %.3e", jd, i, j, m[i][j], approx[i][j])
				}
			}
		}
	}
}

func TestMeanAndTrueEclipticPathsAgree(t *testing.T) {
	for _, jd := range testEpochs {
		n, _ := NutationAt(jd)
		for lon := 1.0; lon < 6.2; lon += 0.9 {
			lat := -0.3 + 0.1*lon
			ra1, d1, err := meanEclipticToTrueEquatorial(jd, lon, lat)
			if err != nil {
				t.Fatal(err)
			}
			ra2, d2, err := trueEclipticToTrueEquatorial(jd, lon+n.DPsiRad, lat)
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(math.Remainder(ra1-ra2, 2*math.Pi)) > 1e-12 || math.Abs(d1-d2) > 1e-12 {
				t.Errorf("jd %.1f λ=%v: ΔRA=%.2e ΔDec=%.2e", jd, lon, ra1-ra2, d1-d2)
			}
		}
	}
}

func TestNutationCacheConsistentAndRaceFree(t *testing.T) {
	jds := []float64{2461383.0, 2461383.002, 2461382.998, 2451545.0, 2453736.5, 2459580.25}
	want := make([]nutationAngles, len(jds))
	for i, jd := range jds {
		v, err := nutationIAU2000R06(jd)
		if err != nil {
			t.Fatal(err)
		}
		want[i] = v
	}

	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for k := 0; k < 200; k++ {
				i := (g + k) % len(jds)
				got, err := nutationCached(jds[i])
				if err != nil || got != want[i] {
					t.Errorf("cache mismatch jd %v: %v %v", jds[i], got, err)
					return
				}
			}
		}(g)
	}
	wg.Wait()

	if _, err := nutationCached(math.NaN()); err == nil {
		t.Error("NaN accepted by cache")
	}
}

func TestComputeAllBodiesEquatorial(t *testing.T) {
	for _, jd := range []float64{2451545.0, 2461383.000800741} {
		n, _ := NutationAt(jd)
		eps := n.TrueObliquityRad
		for _, b := range ComputeAllBodies(jd) {
			l, bb := angle.Rad(b.LongitudeDeg), angle.Rad(b.LatitudeDeg)
			wantDec := angle.Deg(math.Asin(math.Sin(bb)*math.Cos(eps) + math.Cos(bb)*math.Sin(eps)*math.Sin(l)))
			wantRA := angle.Norm360(angle.Deg(math.Atan2(math.Sin(l)*math.Cos(eps)-math.Tan(bb)*math.Sin(eps), math.Cos(l))))
			if math.Abs(b.DeclinationDeg-wantDec) > 1e-9 ||
				math.Abs(math.Remainder(b.RightAscensionDeg-wantRA, 360)) > 1e-9 {
				t.Errorf("%s: RA %.8f/%.8f Dec %.8f/%.8f", b.ID, b.RightAscensionDeg, wantRA, b.DeclinationDeg, wantDec)
			}
			if b.RightAscensionDeg < 0 || b.RightAscensionDeg >= 360 {
				t.Errorf("%s: RA out of range %v", b.ID, b.RightAscensionDeg)
			}
			if math.Abs(b.DeclinationDeg) > n.TrueObliquityDeg+math.Abs(b.LatitudeDeg)+1e-9 {
				t.Errorf("%s: |Dec| too large %v", b.ID, b.DeclinationDeg)
			}
		}
	}
}

func TestNodesEquatorialOpposition(t *testing.T) {
	var nn, sn *struct{ ra, dec float64 }
	for _, b := range ComputeAllBodies(2461383.000800741) {
		v := &struct{ ra, dec float64 }{b.RightAscensionDeg, b.DeclinationDeg}
		switch b.ID {
		case "north_node":
			nn = v
		case "south_node":
			sn = v
		}
	}
	if nn == nil || sn == nil {
		t.Fatal("nodes missing")
	}
	if math.Abs(nn.dec+sn.dec) > 1e-9 ||
		math.Abs(math.Abs(math.Remainder(nn.ra-sn.ra, 360))-180) > 1e-9 {
		t.Errorf("nodes not opposite: %+v %+v", *nn, *sn)
	}
}
