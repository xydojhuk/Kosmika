package geo

import "strings"

type CityAlias struct {
	LanguageCode string
	Name         string
	IsPreferred  bool
	IsShort      bool
	IsColloquial bool
	IsHistoric   bool
	ValidFrom    string
	ValidTo      string
}

type City struct {
	ID           string
	Name         string
	NameOriginal string
	NameASCII    string
	NameEnglish  string
	NameRussian  string

	Region        string
	RegionEnglish string
	RegionRussian string

	Country        string
	CountryEnglish string
	CountryRussian string
	CountryCode    string
	CountryID      string

	Admin1Code        string
	Admin1ID          string
	Admin2Code        string
	Admin2ID          string
	Admin2NameEnglish string
	Admin2NameRussian string

	Latitude  float64
	Longitude float64
	Timezone  string

	Population       int64
	FeatureClass     string
	FeatureCode      string
	ElevationM       int
	ModificationDate string

	Type    string
	Aliases []CityAlias
}

func normalizeQuery(query string) string {
	query = strings.ToLower(strings.TrimSpace(query))

	replacer := strings.NewReplacer(
		",", " ",
		";", " ",
		"(", " ",
		")", " ",
		"—", " ",
	)

	return strings.Join(strings.Fields(replacer.Replace(query)), " ")
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}

	return ""
}

func (city *City) aliasFor(language string) string {
	var best *CityAlias

	for i := range city.Aliases {
		alias := &city.Aliases[i]

		if !strings.EqualFold(alias.LanguageCode, language) {
			continue
		}

		if best == nil || aliasScore(alias) > aliasScore(best) {
			best = alias
		}
	}

	if best == nil {
		return ""
	}

	return best.Name
}

func aliasScore(alias *CityAlias) int {
	score := 0

	if alias.IsPreferred {
		score += 100
	}
	if !alias.IsHistoric {
		score += 20
	}
	if !alias.IsColloquial {
		score += 10
	}
	if !alias.IsShort {
		score += 5
	}

	return score
}

func (city *City) DisplayName(language string) string {
	switch strings.ToLower(strings.TrimSpace(language)) {
	case "ru":
		return firstNonEmpty(
			city.NameRussian,
			city.aliasFor("ru"),
			city.NameEnglish,
			city.NameOriginal,
			city.NameASCII,
		)

	case "en":
		return firstNonEmpty(
			city.NameEnglish,
			city.aliasFor("en"),
			city.NameASCII,
			city.NameOriginal,
			city.NameRussian,
		)

	default:
		return firstNonEmpty(city.aliasFor(language), city.Name)
	}
}

func (city *City) DisplayCountry(language string) string {
	switch strings.ToLower(strings.TrimSpace(language)) {
	case "ru":
		return firstNonEmpty(city.CountryRussian, city.CountryEnglish)
	case "en":
		return firstNonEmpty(city.CountryEnglish, city.CountryRussian)
	default:
		return city.Country
	}
}
