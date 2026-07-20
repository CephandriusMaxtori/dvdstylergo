package model

import (
	"image"
)

// Menu represents a DVD menu
type Menu struct {
	// Video format for the menu
	VideoFormat VideoFormat

	// Aspect ratio
	AspectRatio AspectRatio

	// Background properties
	BackgroundImage string        // Background image file path
	BackgroundColor string        // Background color in #RRGGBB format
	BackgroundVideo string        // Background video file path

	// Background audio
	BackgroundAudio string        // Background audio file path
	AudioVolume     int           // Audio volume (0-100)

	// Menu timing
 StartTime int64               // Start time in milliseconds (for video menus)
	EndTime   int64               // End time in milliseconds (for video menus)

	// Menu objects (buttons, text, images)
	Objects []*MenuObject

	// Actions (for button navigation)
	Actions []*DVDAction

	// Menu size (width x height in pixels)
	Width  int
	Height int

	// Color palette (16 colors for DVD subpicture)
	Palette [16]image.RGBA

	// Whether this is a VMGM menu or titleset menu
	IsVMGM bool

	// Titleset index (for titleset menus)
	TitlesetIndex int

	// PGC index
	PGCIndex int

	// Menu index within the PGC
	MenuIndex int
}

// NewMenu creates a new menu with default settings
func NewMenu() *Menu {
	return &Menu{
		VideoFormat:     VfPAL,
		AspectRatio:     Ar16_9,
		BackgroundColor: "#000000",
		Width:           720,
		Height:          576,
		AudioVolume:     100,
	}
}

// NewVMGMMenu creates a new VMGM menu
func NewVMGMMenu() *Menu {
	menu := NewMenu()
	menu.IsVMGM = true
	return menu
}

// NewTitlesetMenu creates a new titleset menu
func NewTitlesetMenu(tsi, pgci int) *Menu {
	menu := NewMenu()
	menu.IsVMGM = false
	menu.TitlesetIndex = tsi
	menu.PGCIndex = pgci
	return menu
}

// AddObject adds a menu object to the menu
func (m *Menu) AddObject(obj *MenuObject) {
	m.Objects = append(m.Objects, obj)
}

// RemoveObject removes a menu object from the menu
func (m *Menu) RemoveObject(obj *MenuObject) {
	for i, o := range m.Objects {
		if o == obj {
			m.Objects = append(m.Objects[:i], m.Objects[i+1:]...)
			return
		}
	}
}

// GetObject returns the object at the given index
func (m *Menu) GetObject(index int) *MenuObject {
	if index >= 0 && index < len(m.Objects) {
		return m.Objects[index]
	}
	return nil
}

// ObjectCount returns the number of menu objects
func (m *Menu) ObjectCount() int {
	return len(m.Objects)
}

// FindObjectAt finds the topmost object at the given point
func (m *Menu) FindObjectAt(p image.Point) *MenuObject {
	// Search in reverse order (topmost first)
	for i := len(m.Objects) - 1; i >= 0; i-- {
		if m.Objects[i].Contains(p) {
			return m.Objects[i]
		}
	}
	return nil
}

// GetButtons returns all button objects in the menu
func (m *Menu) GetButtons() []*MenuObject {
	var buttons []*MenuObject
	for _, obj := range m.Objects {
		if obj.Type == MotBUTTON {
			buttons = append(buttons, obj)
		}
	}
	return buttons
}

// GetButtonCount returns the number of buttons in the menu
func (m *Menu) GetButtonCount() int {
	count := 0
	for _, obj := range m.Objects {
		if obj.Type == MotBUTTON {
			count++
		}
	}
	return count
}

// Clone creates a copy of the menu
func (m *Menu) Clone() *Menu {
	newMenu := *m
	newMenu.Objects = make([]*MenuObject, len(m.Objects))
	for i, obj := range m.Objects {
		newMenu.Objects[i] = obj.Clone()
	}
	newMenu.Actions = make([]*DVDAction, len(m.Actions))
	for i, action := range m.Actions {
		newMenu.Actions[i] = action.Clone()
	}
	return &newMenu
}
