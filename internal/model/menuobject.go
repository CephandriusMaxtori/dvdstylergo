package model

import (
	"image"
	"image/color"
)

// MenuObject represents an object on a DVD menu (button, text, image)
type MenuObject struct {
	// Object type
	Type MenuObjectType

	// Bounding rectangle (position and size)
	Bounds image.Rectangle

	// Rotation in degrees
	Rotation float64

	// Object ID (for SVG references)
	ID string

	// Button-specific fields
	Action      *DVDAction // Navigation action for buttons
	NormalColor    color.RGBA // Normal state color (for text/buttons)
	HighlightedColor color.RGBA // Highlighted state color
	SelectedColor  color.RGBA // Selected state color

	// Navigation targets (for buttons)
	NavLeft   string // Left navigation target
	NavRight  string // Right navigation target
	NavUp     string // Up navigation target
	NavDown   string // Down navigation target

	// Text-specific fields
	Text     string  // Text content
	FontFile string  // Font file path
	FontSize float64 // Font size in pixels

	// Image-specific fields
	ImageFile    string // Image file path
	OriginalFile string // Original file path (before processing)

	// SVG content (for inline SVG objects)
	SVGData []byte

	// Video frame display (for auto-generated title thumbnails)
	ShowVideoFrame   bool
	VideoFrameIndex  int
}

// NewImageObject creates a new image menu object
func NewImageObject(x, y, width, height int, file string) *MenuObject {
	return &MenuObject{
		Type:        MotIMAGE,
		Bounds:      image.Rect(x, y, x+width, y+height),
		ImageFile:   file,
		NormalColor: color.RGBA{255, 255, 255, 255},
	}
}

// NewTextObject creates a new text menu object
func NewTextObject(x, y, width, height int, text string) *MenuObject {
	return &MenuObject{
		Type:            MotTEXT,
		Bounds:          image.Rect(x, y, x+width, y+height),
		Text:            text,
		FontSize:        24,
		NormalColor:     color.RGBA{255, 255, 255, 255},
		HighlightedColor: color.RGBA{0, 255, 0, 255},
		SelectedColor:   color.RGBA{255, 0, 0, 255},
	}
}

// NewButtonObject creates a new button menu object
func NewButtonObject(x, y, width, height int, action *DVDAction) *MenuObject {
	return &MenuObject{
		Type:            MotBUTTON,
		Bounds:          image.Rect(x, y, x+width, y+height),
		Action:          action,
		NormalColor:     color.RGBA{255, 255, 255, 255},
		HighlightedColor: color.RGBA{0, 255, 0, 255},
		SelectedColor:   color.RGBA{255, 0, 0, 255},
	}
}

// Center returns the center point of the object
func (mo *MenuObject) Center() image.Point {
	return image.Point{
		X: mo.Bounds.Min.X + mo.Bounds.Dx()/2,
		Y: mo.Bounds.Min.Y + mo.Bounds.Dy()/2,
	}
}

// SetPosition moves the object to the given position
func (mo *MenuObject) SetPosition(x, y int) {
	width := mo.Bounds.Dx()
	height := mo.Bounds.Dy()
	mo.Bounds = image.Rect(x, y, x+width, y+height)
}

// SetSize changes the size of the object
func (mo *MenuObject) SetSize(width, height int) {
	mo.Bounds = image.Rect(
		mo.Bounds.Min.X,
		mo.Bounds.Min.Y,
		mo.Bounds.Min.X+width,
		mo.Bounds.Min.Y+height,
	)
}

// Contains checks if the given point is inside the object
func (mo *MenuObject) Contains(p image.Point) bool {
	return p.In(mo.Bounds)
}

// Clone creates a copy of the menu object
func (mo *MenuObject) Clone() *MenuObject {
	newMO := *mo
	if mo.Action != nil {
		newMO.Action = mo.Action.Clone()
	}
	return &newMO
}
