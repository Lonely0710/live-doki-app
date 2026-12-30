package theme

// Typography font families (A1 editorial, A2 native, A3 mono-numerals).
const (
	FontBrand = "PP Editorial New"
	FontUI    = ""
	FontMono  = "monospace"
)

// 6+2 integer typography scale (A5 6plus2-strict).
const (
	FontMicro   = 11
	FontCaption = 12
	FontBody    = 13
	FontTitleSm = 15
	FontTitleMd = 20
	FontTitleLg = 24
	FontStageSm = 36 // artist hero (> 12 runes) and stage signature figures
	FontStageLg = 48 // artist hero default
)

// 4-tier font weight hierarchy (A4 4-tier).
const (
	WeightRegular = 400
	WeightMedium  = 500
	WeightSemi    = 600
	WeightBold    = 700
)

// 3-tier line height rhythm (A5 6plus2-strict).
const (
	LineTight = float32(1.2)
	LineBody  = float32(1.45)
	LineQuote = float32(1.6)
)
