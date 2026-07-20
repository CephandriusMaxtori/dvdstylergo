package model

// Cell represents a marker point within a VOB (chapter/program marker)
type Cell struct {
	// Time range in milliseconds
	Start int64 // Start time in milliseconds
	End   int64 // End time in milliseconds

	// Chapter/program flags
	Chapter bool // True if this cell starts a new chapter
	Program bool // True if this cell starts a new program

	// Pause duration in milliseconds (0 = no pause)
	PauseDuration int64

	// VM commands to execute when the cell plays
	VMCommand string
}

// NewCell creates a new cell with the given time range
func NewCell(start, end int64) *Cell {
	return &Cell{
		Start: start,
		End:   end,
	}
}

// Duration returns the cell duration in milliseconds
func (c *Cell) Duration() int64 {
	return c.End - c.Start
}

// Clone creates a copy of the cell
func (c *Cell) Clone() *Cell {
	newCell := *c
	return &newCell
}
