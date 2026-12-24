package structs

import "time"

type BodyID string

const (
	BodySun         BodyID = "sun"
	BodyMoon        BodyID = "moon"
	BodyMercury     BodyID = "mercury"
	BodyVenus       BodyID = "venus"
	BodyMars        BodyID = "mars"
	BodyJupiter     BodyID = "jupiter"
	BodySaturn      BodyID = "saturn"
	BodyUranus      BodyID = "uranus"
	BodyNeptune     BodyID = "neptune"
	BodyPluto       BodyID = "pluto"
	BodyChiron      BodyID = "chiron"
	BodyNorthNode   BodyID = "north_node"
	BodySouthNode   BodyID = "south_node"
	BodyMeanLilith  BodyID = "mean_lilith"
	BodyPartFortune BodyID = "part_of_fortune"
	BodyPartSpirit  BodyID = "part_of_spirit"
)

type ChartInput struct {
	Name        string
	NameRussian string
	Year        int
	Month       int
	Day         int
	Hour        int
	Minute      int
	Second      int
	Timezone    string
	Latitude    float64
	Longitude   float64
}

type ChartHouses struct {
	System          string
	ASC             float64
	MC              float64
	DSC             float64
	IC              float64
	Cusps           [12]float64
	RulersClassical [12]BodyID
	RulersModern    [12]BodyID
}

type SkyData struct {
	GMSTDeg        float64
	LSTDeg         float64
	LSTHours       float64
	GASTDeg        float64
	LASTDeg        float64
	LASTHours      float64
	MeanObliquity  float64
	TrueObliquity  float64
	NutationLonDeg float64
	NutationOblDeg float64
}

type EssentialDignity struct {
	Domicile                bool
	Exaltation              bool
	Triplicity              bool
	Term                    bool
	Face                    bool
	Detriment               bool
	Fall                    bool
	Peregrine               bool
	TriplicityRuler         BodyID
	TriplicityParticipating BodyID
	TermRuler               BodyID
	FaceRuler               BodyID
	Score                   int
}

type SectData struct {
	IsDay           bool
	Name            string
	SunAltitudeDeg  float64
	SunHourAngleDeg float64
}

type ChartAspect struct {
	Body1                  BodyID
	Body2                  BodyID
	Type                   string
	ExactAngleDeg          float64
	ActualAngleDeg         float64
	OrbDeg                 float64
	MaxOrbDeg              float64
	RelativeSpeedDegPerDay float64
	Applying               bool
	Separating             bool
	Exact                  bool

	PerfectionFound     bool
	PerfectionJDTT      float64
	DaysUntilPerfection float64
}

type AspectEvent struct {
	LongitudeDeg  float64
	FromSign      int
	ToSign        int
	Body1         BodyID
	OrbDeg        float64
	PlanetID      BodyID
	PlanetName    string
	AspectType    string
	ExactAngleDeg float64
	JDTT          float64
	DaysFromChart float64
}

type LunarAspectEvent = AspectEvent

type LunarAnalysis struct {
	MoonSignIndex int
	MoonSignName  string

	NextSignIndex int

	PreviousSignIngressJDTT float64
	NextSignIngressJDTT     float64

	DaysSinceSignIngress float64
	DaysUntilSignIngress float64

	Events     []AspectEvent
	LastAspect *AspectEvent
	NextAspect *AspectEvent

	VoidOfCourse             bool
	VoidOfCourseStartJDTT    float64
	VoidOfCourseDurationDays float64
	VoidOfCourseMitigated    bool

	Method string
}

type HorarySignificator struct {
	Role           string
	House          int
	PlanetID       BodyID
	PlanetName     string
	LongitudeDeg   float64
	SignIndex      int
	SignName       string
	CoSignificator bool
}

type Reception struct {
	ReceiverID BodyID
	GuestID    BodyID
	Dignities  []string
}

type HoraryAnalysis struct {
	QuesitedHouse    int
	Querent          HorarySignificator
	Quesited         HorarySignificator
	Moon             HorarySignificator
	Receptions       []Reception
	MutualReception  bool
	SameSignificator bool
}

type BodyPosition struct {
	ID             BodyID
	Name           string
	LongitudeDeg   float64
	LatitudeDeg    float64
	DistanceAU     float64
	SpeedDegPerDay float64

	RightAscensionDeg float64
	DeclinationDeg    float64

	IsRetrograde bool
	IsStationary bool

	SignIndex      int
	SignName       string
	SignDeg        int
	SignMin        int
	SignSec        int
	House          int
	DegToNextCusp  float64
	NearNextCusp   bool
	RulerClassical BodyID
	RulerModern    BodyID
	Dignities      []string

	Essential      EssentialDignity
	EssentialScore int
	HouseType      string
	SunDistanceDeg float64
	IsUnderBeams   bool
	IsCombust      bool
	IsCazimi       bool
}

type TotalChart struct {
	Input           *ChartInput
	UTCTime         time.Time
	JD              float64
	JDTT            float64
	DeltaTSec       float64
	Centuries       float64
	Sky             *SkyData
	Houses          *ChartHouses
	Bodies          []BodyPosition
	Points          []BodyPosition
	Sect            SectData
	Aspects         []ChartAspect
	ChartAspects    []ChartAspect
	Lunar           LunarAnalysis
	PlanetaryEvents []AspectEvent
	Horary          *HoraryAnalysis
}
