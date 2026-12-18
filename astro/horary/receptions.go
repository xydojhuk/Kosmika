package horary

import (
	"fmt"

	"github.com/xydojhuk/Kosmika/astro/angle"
	"github.com/xydojhuk/Kosmika/astro/dignity"
	"github.com/xydojhuk/Kosmika/astro/structs"
)

func DerivedHouse(fromHouse, relativeHouse int) (int, error) {
	if fromHouse < 1 || fromHouse > 12 {
		return 0, fmt.Errorf("starting house must be between 1 and 12")
	}

	if relativeHouse < 1 || relativeHouse > 12 {
		return 0, fmt.Errorf("derived house must be between 1 and 12")
	}

	return ((fromHouse - 1 + relativeHouse - 1) % 12) + 1, nil
}

func findChartBody(
	bodies []structs.BodyPosition,
	id structs.BodyID,
) (structs.BodyPosition, bool) {
	for _, body := range bodies {
		if body.ID == id {
			return body, true
		}
	}

	return structs.BodyPosition{}, false
}

func makeSignificator(
	role string,
	house int,
	body structs.BodyPosition,
	coSignificator bool,
) structs.HorarySignificator {
	longitude := angle.Norm360(body.LongitudeDeg)
	signIndex := int(longitude / 30)

	return structs.HorarySignificator{
		Role:           role,
		House:          house,
		PlanetID:       body.ID,
		PlanetName:     body.Name,
		LongitudeDeg:   longitude,
		SignIndex:      signIndex,
		SignName:       dignity.SignNames[signIndex],
		CoSignificator: coSignificator,
	}
}

func significatorForHouse(
	chart *structs.TotalChart,
	house int,
	role string,
) (structs.HorarySignificator, error) {
	if chart.Houses == nil {
		return structs.HorarySignificator{}, fmt.Errorf("chart houses have not been calculated")
	}

	if house < 1 || house > 12 {
		return structs.HorarySignificator{}, fmt.Errorf("house number must be between 1 and 12")
	}

	rulerID := chart.Houses.RulersClassical[house-1]

	if rulerID == "" {
		return structs.HorarySignificator{}, fmt.Errorf("unable to determine the traditional ruler of house %d", house)
	}

	body, ok := findChartBody(chart.Bodies, rulerID)

	if !ok {
		return structs.HorarySignificator{}, fmt.Errorf(
			"ruler of house %d (%s) is missing from the chart bodies",
			house,
			rulerID,
		)
	}

	return makeSignificator(role, house, body, false), nil
}

func receptionDignities(
	receiver structs.BodyPosition,
	guest structs.BodyPosition,
	isDay bool,
) []string {
	if receiver.ID == guest.ID {
		return nil
	}

	guestLongitude := angle.Norm360(guest.LongitudeDeg)
	signIndex := int(guestLongitude / 30)
	degreeInSign := guestLongitude - float64(signIndex)*30

	d := dignity.TraditionalEssentialDignity(
		receiver.ID,
		signIndex,
		degreeInSign,
		isDay,
	)

	result := make([]string, 0, 6)

	if d.Domicile {
		result = append(result, "domicile")
	}

	if d.Exaltation {
		result = append(result, "exaltation")
	}

	if d.Triplicity {
		result = append(result, "triplicity")
	}

	if d.Term {
		result = append(result, "term")
	}

	if d.Face {
		result = append(result, "face")
	}

	if d.TriplicityParticipating == receiver.ID && !d.Triplicity {
		result = append(result, "participating_triplicity")
	}

	return result
}

func receptionBetween(
	receiver structs.BodyPosition,
	guest structs.BodyPosition,
	isDay bool,
) (structs.Reception, bool) {
	dignities := receptionDignities(receiver, guest, isDay)

	if len(dignities) == 0 {
		return structs.Reception{}, false
	}

	return structs.Reception{
		ReceiverID: receiver.ID,
		GuestID:    guest.ID,
		Dignities:  dignities,
	}, true
}

func AnalyzeQuestion(
	chart *structs.TotalChart,
	quesitedHouse int,
) (*structs.HoraryAnalysis, error) {
	if chart == nil {
		return nil, fmt.Errorf("chart is nil")
	}

	if quesitedHouse < 1 || quesitedHouse > 12 {
		return nil, fmt.Errorf("quesited house must be between 1 and 12")
	}

	querent, err := significatorForHouse(chart, 1, "querent")
	if err != nil {
		return nil, err
	}

	quesited, err := significatorForHouse(chart, quesitedHouse, "quesited")
	if err != nil {
		return nil, err
	}

	moonBody, ok := findChartBody(chart.Bodies, structs.BodyMoon)

	if !ok {
		return nil, fmt.Errorf("Moon is missing from the chart bodies")
	}

	moon := makeSignificator(
		"moon_co_significator",
		1,
		moonBody,
		true,
	)

	result := &structs.HoraryAnalysis{
		QuesitedHouse:    quesitedHouse,
		Querent:          querent,
		Quesited:         quesited,
		Moon:             moon,
		Receptions:       make([]structs.Reception, 0, 6),
		SameSignificator: querent.PlanetID == quesited.PlanetID,
	}

	querentBody, _ := findChartBody(chart.Bodies, querent.PlanetID)
	quesitedBody, _ := findChartBody(chart.Bodies, quesited.PlanetID)

	if reception, found := receptionBetween(
		querentBody,
		quesitedBody,
		chart.Sect.IsDay,
	); found {
		result.Receptions = append(result.Receptions, reception)
	}

	if reception, found := receptionBetween(
		quesitedBody,
		querentBody,
		chart.Sect.IsDay,
	); found {
		result.Receptions = append(result.Receptions, reception)
	}

	querentReceivesQuesited := len(
		receptionDignities(querentBody, quesitedBody, chart.Sect.IsDay),
	) > 0

	quesitedReceivesQuerent := len(
		receptionDignities(quesitedBody, querentBody, chart.Sect.IsDay),
	) > 0

	result.MutualReception = querentReceivesQuesited &&
		quesitedReceivesQuerent

	if !result.SameSignificator &&
		moonBody.ID != querentBody.ID &&
		moonBody.ID != quesitedBody.ID {

		if reception, found := receptionBetween(
			querentBody,
			moonBody,
			chart.Sect.IsDay,
		); found {
			result.Receptions = append(result.Receptions, reception)
		}

		if reception, found := receptionBetween(
			moonBody,
			querentBody,
			chart.Sect.IsDay,
		); found {
			result.Receptions = append(result.Receptions, reception)
		}

		if reception, found := receptionBetween(
			quesitedBody,
			moonBody,
			chart.Sect.IsDay,
		); found {
			result.Receptions = append(result.Receptions, reception)
		}

		if reception, found := receptionBetween(
			moonBody,
			quesitedBody,
			chart.Sect.IsDay,
		); found {
			result.Receptions = append(result.Receptions, reception)
		}
	}

	chart.Horary = result

	return result, nil
}

func AnalyzeDerivedQuestion(
	chart *structs.TotalChart,
	fromHouse int,
	relativeHouse int,
) (*structs.HoraryAnalysis, error) {
	house, err := DerivedHouse(fromHouse, relativeHouse)

	if err != nil {
		return nil, err
	}

	return AnalyzeQuestion(chart, house)
}
