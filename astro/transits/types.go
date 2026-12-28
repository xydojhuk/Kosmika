package transits

type Profile struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Date         string  `json:"date"`
	Time         string  `json:"time"`
	City         string  `json:"city"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	Timezone     string  `json:"timezone"`
	CalendarZone string  `json:"calendarZone"`
	HouseSystem  string  `json:"houseSystem"`
	Fold         string  `json:"fold"`
}

type Position struct {
	ID        string  `json:"id"`
	Longitude float64 `json:"longitude"`
	Sign      int     `json:"sign"`
	House     int     `json:"house"`
}

type Request struct {
	Profile Profile        `json:"profile"`
	Year    int            `json:"year"`
	Orbs    map[string]int `json:"orbs"`
}

type Pass struct {
	ID        string  `json:"id"`
	At        int64   `json:"at"`
	Longitude float64 `json:"longitude"`
	Motion    string  `json:"motion"`
	Number    int     `json:"number"`
	Total     int     `json:"total"`
	Group     string  `json:"group"`
}

type Interval struct {
	ID     string   `json:"id"`
	Planet string   `json:"planet"`
	Natal  Position `json:"natal"`
	Aspect string   `json:"aspect"`
	Angle  int      `json:"angle"`
	Orb    int      `json:"orb"`
	Start  *int64   `json:"start"`
	End    *int64   `json:"end"`
	Passes []Pass   `json:"passes"`
}

type Calendar struct {
	Months    []int64    `json:"months"`
	Intervals []Interval `json:"intervals"`
}
