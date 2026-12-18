package dignity

import (
	"testing"

	"github.com/xydojhuk/Kosmika/astro/structs"
)

func TestTraditionalDignities(t *testing.T) {
	mars := TraditionalEssentialDignity(
		structs.BodyMars,
		0,
		5,
		true,
	)

	if !mars.Domicile || !mars.Face || mars.Peregrine || mars.Score != 6 {
		t.Fatalf("unexpected Mars dignity: %+v", mars)
	}

	venus := TraditionalEssentialDignity(
		structs.BodyVenus,
		11,
		5,
		true,
	)

	if !venus.Exaltation || !venus.Triplicity || !venus.Term || venus.Score != 9 {
		t.Fatalf("unexpected Venus dignity: %+v", venus)
	}
}

func TestOuterPlanetsDoNotReceiveClassicalExaltation(t *testing.T) {
	uranus := TraditionalEssentialDignity(
		structs.BodyUranus,
		0,
		5,
		true,
	)

	if uranus.Exaltation || uranus.Fall || uranus.Peregrine {
		t.Fatalf("unexpected classical dignities for Uranus: %+v", uranus)
	}
}
