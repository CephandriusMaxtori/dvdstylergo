package model

// TextSub represents a text subtitle file with rendering properties
type TextSub struct {
	// File path to the subtitle file
	Filename string

	// Character set (e.g., "UTF-8", "ISO-8859-1")
	CharacterSet string

	// Font properties
	FontFamily string // Font family name (e.g., "Arial")
	FontStyle  string // Font style (e.g., "Normal", "Bold", "Italic")
	FontSize   float64 // Font size in pixels

	// Colors (in #RRGGBB format)
	FillColour    string // Main text color
	OutlineColour string // Outline color
	ShadowColour  string // Shadow color

	// Outline and shadow
	OutlineThickness int     // Outline thickness in pixels
	ShadowDepth      int     // Shadow depth in pixels

	// Alignment (0=left, 1=center, 2=right)
	Alignment int

	// Margins in pixels
	MarginLeft   int
	MarginRight  int
	MarginTop    int
	MarginBottom int

	// Timing
	FPS         float64 // FPS for timing calculations
	AspectRatio float64 // Aspect ratio for positioning
}

// NewTextSub creates a new text subtitle with default settings
func NewTextSub(filename string) *TextSub {
	return &TextSub{
		Filename:         filename,
		CharacterSet:      "UTF-8",
		FontFamily:       "Arial",
		FontStyle:        "Normal",
		FontSize:         24,
		FillColour:       "#FFFFFF",
		OutlineColour:    "#000000",
		ShadowColour:     "#000000",
		OutlineThickness: 2,
		ShadowDepth:      2,
		Alignment:        2, // Right-aligned by default
		MarginLeft:       10,
		MarginRight:      10,
		MarginTop:        10,
		MarginBottom:     10,
		FPS:              25.0,
		AspectRatio:      16.0 / 9.0,
	}
}

// Clone creates a copy of the text subtitle
func (ts *TextSub) Clone() *TextSub {
	newTS := *ts
	return &newTS
}
