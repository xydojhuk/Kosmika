package assets

import "embed"

//go:embed finals2000A.all
var FinalsIERS []byte

//go:embed cities.db
var CityDatabase embed.FS
