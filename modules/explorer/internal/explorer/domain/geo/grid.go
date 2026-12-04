package geo

import (
	"math"
)

// Grid is the global geographic grid used to represent explored territory.
//
// It is an equirectangular lattice with a fixed step of CellDegrees (1/20000 deg)
// on both axes: a cell is about 5.56 m tall everywhere and 5.56*cos(lat) m wide.
// Row 0 starts at latitude -90 deg, column 0 at longitude -180 deg. Columns wrap
// around the antimeridian. The layout is identical to the mobile client grid.
type Grid struct {
	cellsPerDegree float64
	rowCount       int
	columnCount    int
}

func NewDefaultGrid() Grid {
	return Grid{
		cellsPerDegree: 20000,
		rowCount:       180 * 20000,
		columnCount:    360 * 20000,
	}
}

func (g Grid) CellDegrees() float64 {
	return 1.0 / g.cellsPerDegree
}

func (g Grid) CellHeightMeters() float64 {
	return MetersPerDegreeLatitude * g.CellDegrees()
}

func (g Grid) RowCount() int {
	return g.rowCount
}

func (g Grid) ColumnCount() int {
	return g.columnCount
}

type CellKey struct {
	Row    int
	Column int
}

func (g Grid) RowOf(latitude float64) int {
	row := int(math.Floor((latitude + 90.0) * g.cellsPerDegree))
	if row < 0 {
		return 0
	}
	if row >= g.rowCount {
		return g.rowCount - 1
	}
	return row
}

func (g Grid) ColumnOf(longitude float64) int {
	column := int(math.Floor((NormalizeLongitude(longitude) + 180.0) * g.cellsPerDegree))
	return ((column % g.columnCount) + g.columnCount) % g.columnCount
}

func (g Grid) CellOf(latitude, longitude float64) CellKey {
	return CellKey{Row: g.RowOf(latitude), Column: g.ColumnOf(longitude)}
}

func (g Grid) RowCenterLatitude(row int) float64 {
	return (float64(row)+0.5)*g.CellDegrees() - 90.0
}

func (g Grid) ColumnCenterLongitude(column int) float64 {
	return (float64(column)+0.5)*g.CellDegrees() - 180.0
}

// CellAreaSquareMeters is the ground area of one base cell in the given row.
func (g Grid) CellAreaSquareMeters(row int) float64 {
	height := g.CellHeightMeters()
	width := height * math.Cos(toRadians(g.RowCenterLatitude(row)))
	if width < 0 {
		width = -width
	}
	return height * width
}

// CellsWithinRadius returns all cells whose centre lies within radiusMeters of
// the point. The cell containing the point is always included. Handles the
// antimeridian (columns wrap); rows beyond the Web Mercator limit contribute
// only the point's own cell.
func (g Grid) CellsWithinRadius(latitude, longitude, radiusMeters float64) []CellKey {
	if radiusMeters <= 0 {
		return []CellKey{g.CellOf(latitude, longitude)}
	}
	result := make([]CellKey, 0, 9)
	centerRow := g.RowOf(latitude)
	rowSpan := int(math.Ceil(radiusMeters/g.CellHeightMeters())) + 1
	lon := NormalizeLongitude(longitude)
	for row := centerRow - rowSpan; row <= centerRow+rowSpan; row++ {
		if row < 0 || row >= g.rowCount {
			continue
		}
		rowLat := g.RowCenterLatitude(row)
		if math.Abs(rowLat) > MaxMercatorLatitude {
			continue
		}
		dy := (rowLat - latitude) * MetersPerDegreeLatitude
		remaining := radiusMeters*radiusMeters - dy*dy
		if remaining < 0 {
			continue
		}
		dxMeters := math.Sqrt(remaining)
		metersPerDegLon := MetersPerDegreeLongitude(rowLat)
		if metersPerDegLon < 1e-3 {
			metersPerDegLon = 1e-3
		}
		dxDegrees := dxMeters / metersPerDegLon
		if dxDegrees > 180 {
			dxDegrees = 180
		}
		first := math.Ceil((lon-dxDegrees+180.0)*g.cellsPerDegree - 0.5)
		last := math.Floor((lon+dxDegrees+180.0)*g.cellsPerDegree - 0.5)
		count := int(last - first + 1)
		if count > g.columnCount {
			count = g.columnCount
		}
		for i := 0; i < count; i++ {
			column := int(floorMod(int64(first)+int64(i), int64(g.columnCount)))
			result = append(result, CellKey{Row: row, Column: column})
		}
	}
	own := g.CellOf(latitude, longitude)
	for _, cell := range result {
		if cell == own {
			return result
		}
	}
	return append(result, own)
}

func floorMod(value, modulus int64) int64 {
	return ((value % modulus) + modulus) % modulus
}
