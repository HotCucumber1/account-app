package geo

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHaversineMeters(t *testing.T) {
	// One hundredth of a degree of latitude is about 1111.95 metres.
	distance := HaversineMeters(55.75222, 37.61556, 55.76222, 37.61556)
	require.InDelta(t, 1111.95, distance, 1.0)

	// The distance of a zero-length path is zero.
	require.Zero(t, HaversineMeters(10, 20, 10, 20))

	// The antimeridian is handled: 1 degree of longitude at the equator.
	around := HaversineMeters(0, 179.5, 0, -179.5)
	require.InDelta(t, 111194.9, around, 1.0)
}

func TestNormalizeLongitude(t *testing.T) {
	require.InDelta(t, -180.0, NormalizeLongitude(180), 1e-9)
	require.InDelta(t, -180.0, NormalizeLongitude(-180), 1e-9)
	require.InDelta(t, 179.5, NormalizeLongitude(-180.5), 1e-9)
	require.InDelta(t, -179.5, NormalizeLongitude(180.5), 1e-9)
}

func TestIsValidCoordinate(t *testing.T) {
	require.True(t, IsValidCoordinate(55.75222, 37.61556))
	require.True(t, IsValidCoordinate(-90, 180))
	require.False(t, IsValidCoordinate(90.5, 0))
	require.False(t, IsValidCoordinate(0, -180.5))
	require.False(t, IsValidCoordinate(math.NaN(), 0))
	require.False(t, IsValidCoordinate(0, math.Inf(1)))
}

func TestGridRowAndColumn(t *testing.T) {
	grid := NewDefaultGrid()
	require.Equal(t, 3_600_000, grid.RowCount())
	require.Equal(t, 7_200_000, grid.ColumnCount())
	require.InDelta(t, 0.00005, grid.CellDegrees(), 1e-12)

	// Row 0 starts at latitude -90, column 0 at longitude -180.
	require.Equal(t, 0, grid.RowOf(-90))
	require.Equal(t, 0, grid.ColumnOf(-180))
	require.Equal(t, grid.RowCount()-1, grid.RowOf(90))
	require.Equal(t, 0, grid.ColumnOf(180))

	cell := grid.CellOf(55.75222, 37.61556)
	require.Equal(t, cell, grid.CellOf(cellRowCenter(cell.Row), cellColumnCenter(cell.Column)))

	// Columns wrap around the antimeridian.
	west := grid.ColumnOf(-180.0000001)
	east := grid.ColumnOf(179.9999999)
	require.Equal(t, east, west)
}

func TestGridCellArea(t *testing.T) {
	grid := NewDefaultGrid()

	// A cell is about 5.56 m tall everywhere.
	require.InDelta(t, 5.56, grid.CellHeightMeters(), 0.01)

	// At the equator a cell is roughly square.
	equator := grid.CellAreaSquareMeters(grid.RowOf(0))
	require.InDelta(t, 5.56*5.56, equator, 0.05)

	// At Moscow's latitude the width shrinks by cos(55.75 deg).
	moscow := grid.CellAreaSquareMeters(grid.RowOf(55.75222))
	expected := 5.56 * 5.56 * math.Cos(55.75222*math.Pi/180)
	require.InDelta(t, expected, moscow, 0.05)
	require.Less(t, moscow, equator)
}

func TestCellsWithinRadius(t *testing.T) {
	grid := NewDefaultGrid()

	// The cell containing the point is always included.
	center := grid.CellOf(55.75222, 37.61556)
	cells := grid.CellsWithinRadius(55.75222, 37.61556, 0)
	require.Equal(t, []CellKey{center}, cells)

	// A small radius keeps only the neighbouring cells.
	cells = grid.CellsWithinRadius(55.75222, 37.61556, 20)
	require.Contains(t, cells, center)
	require.Greater(t, len(cells), 1)
	require.Less(t, len(cells), 200)

	// Every returned cell centre is within the radius.
	for _, cell := range cells {
		lat := cellRowCenter(cell.Row)
		lon := cellColumnCenter(cell.Column)
		require.LessOrEqual(t, HaversineMeters(55.75222, 37.61556, lat, lon), 20.0+1e-6)
	}

	// The antimeridian wraps: a point near longitude -180 gets cells from both sides.
	point := grid.CellOf(0, 179.9999999)
	require.Equal(t, grid.ColumnCount()-1, point.Column)
	wrapped := grid.CellsWithinRadius(0, 179.9999999, 20)
	columns := make(map[int]struct{}, len(wrapped))
	for _, cell := range wrapped {
		columns[cell.Column] = struct{}{}
	}
	require.Contains(t, columns, grid.ColumnCount()-1)
	require.Contains(t, columns, 0)
}

func cellRowCenter(row int) float64 {
	grid := NewDefaultGrid()
	return grid.RowCenterLatitude(row)
}

func cellColumnCenter(column int) float64 {
	grid := NewDefaultGrid()
	return grid.ColumnCenterLongitude(column)
}
