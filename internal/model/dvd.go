package model

// Vmgm represents the Video Manager Menu Group
type Vmgm struct {
	// PGCs in the VMGM
	PGCs []*Pgc

	// First Program Chain commands
	FPC string
}

// NewVmgm creates a new VMGM
func NewVmgm() *Vmgm {
	return &Vmgm{
		PGCs: make([]*Pgc, 0),
	}
}

// AddPgc adds a PGC to the VMGM
func (v *Vmgm) AddPgc(pgc *Pgc) {
	pgc.Index = len(v.PGCs)
	v.PGCs = append(v.PGCs, pgc)
}

// GetPgc returns the PGC at the given index
func (v *Vmgm) GetPgc(index int) *Pgc {
	if index >= 0 && index < len(v.PGCs) {
		return v.PGCs[index]
	}
	return nil
}

// PgcCount returns the number of PGCs
func (v *Vmgm) PgcCount() int {
	return len(v.PGCs)
}

// DVD is the root project container
type DVD struct {
	// Project file name
	Filename string

	// Template file name
	TemplateFile string

	// Output directory
	OutputDir string

	// ISO file name
	IsoFile string

	// Disc label
	Label string

	// DVD resolution
	DvdResolution DvdResolution

	// Disc capacity
	Capacity DiscCapacity

	// Default post command
	DefPostCommand DefaultPostCommand

	// Video bitrate settings
	VideoBitrateAuto bool
	VideoBitrate     int
	AudioBitrate     int

	// Feature flags
	Jumppad    bool // Enable jumppads
	EmptyMenu bool // Enable empty menu creation

	// Video format
	VideoFormat VideoFormat

	// Audio format
	AudioFormat AudioFormat

	// Aspect ratio
	AspectRatio AspectRatio

	// Titlesets
	Titlesets []*Titleset

	// VMGM (Video Manager Menu Group)
	Vmgm *Vmgm

	// g-register tracking for special features
	PlayAllRegister            int // Register for "play all" (-1 if not used)
	RememberLastButtonRegister int // Register for "remember last button" (-1 if not used)
	LastMenuRegister           int // Register for "call last menu" (-1 if not used)

	// Title menu template (for auto-generated title menus)
	TitleMenuTemplate []byte
}

// NewDVD creates a new DVD project with default settings
func NewDVD() *DVD {
	return &DVD{
		Label:                   "DVD",
		DvdResolution:           DvdSD,
		Capacity:                DcDVD5,
		DefPostCommand:          CmdCALL_LAST_MENU,
		VideoBitrateAuto:        true,
		VideoBitrate:            4500,
		AudioBitrate:            192,
		Jumppad:                 true,
		EmptyMenu:               true,
		VideoFormat:             VfPAL,
		AudioFormat:             AfMP2,
		AspectRatio:             Ar16_9,
		Titlesets:               make([]*Titleset, 0),
		Vmgm:                    NewVmgm(),
		PlayAllRegister:         -1,
		RememberLastButtonRegister: -1,
		LastMenuRegister:        -1,
	}
}

// AddTitleset adds a new titleset to the DVD
func (d *DVD) AddTitleset() int {
	ts := NewTitleset(len(d.Titlesets))
	d.Titlesets = append(d.Titlesets, ts)
	return ts.Index
}

// GetTitleset returns the titleset at the given index
func (d *DVD) GetTitleset(index int) *Titleset {
	if index >= 0 && index < len(d.Titlesets) {
		return d.Titlesets[index]
	}
	return nil
}

// TitlesetCount returns the number of titlesets
func (d *DVD) TitlesetCount() int {
	return len(d.Titlesets)
}

// AddMenu adds a new menu to the DVD
func (d *DVD) AddMenu(tsi int) int {
	if tsi < 0 {
		// Add to VMGM
		pgc := NewMenuPgc()
		d.Vmgm.AddPgc(pgc)
		return pgc.Index
	}
	// Add to titleset
	ts := d.GetTitleset(tsi)
	if ts == nil {
		return -1
	}
	pgc := NewMenuPgc()
	ts.AddMenu(pgc)
	return pgc.Index
}

// AddMenuWithObject adds a menu with a specific menu object
func (d *DVD) AddMenuWithObject(menu *Menu, tsi int) int {
	pgc := NewMenuPgc()
	vob := NewMenuVob(menu)
	pgc.AddVob(vob)
	if tsi < 0 {
		d.Vmgm.AddPgc(pgc)
	} else {
		ts := d.GetTitleset(tsi)
		if ts == nil {
			return -1
		}
		ts.AddMenu(pgc)
	}
	return pgc.Index
}

// AddPgc adds a PGC to a titleset
func (d *DVD) AddPgc(tsi int, menu bool, pgc *Pgc) int {
	if menu {
		pgc.IsMenu = true
	} else {
		pgc.IsMenu = false
	}

	if tsi < 0 {
		d.Vmgm.AddPgc(pgc)
		return pgc.Index
	}

	ts := d.GetTitleset(tsi)
	if ts == nil {
		return -1
	}

	if menu {
		ts.AddMenu(pgc)
	} else {
		ts.AddTitle(pgc)
	}
	return pgc.Index
}

// GetPgc returns a PGC from the given titleset
func (d *DVD) GetPgc(tsi int, isMenu bool, pgci int) *Pgc {
	if tsi < 0 {
		return d.Vmgm.GetPgc(pgci)
	}
	ts := d.GetTitleset(tsi)
	if ts == nil {
		return nil
	}
	if isMenu {
		return ts.GetMenu(pgci)
	}
	return ts.GetTitle(pgci)
}

// GetVob returns a VOB from the given titleset, PGC, and VOB index
func (d *DVD) GetVob(tsi int, isMenu bool, pgci int, vobi int) *Vob {
	pgc := d.GetPgc(tsi, isMenu, pgci)
	if pgc == nil {
		return nil
	}
	return pgc.GetVob(vobi)
}

// GetMenuVob returns the first menu VOB from a titleset and PGC
func (d *DVD) GetMenuVob(tsi int, pgci int) *Vob {
	ts := d.GetTitleset(tsi)
	if ts == nil {
		return nil
	}
	menu := ts.GetMenu(pgci)
	if menu == nil {
		return nil
	}
	return menu.GetFirstMenuVob()
}

// GetMenu returns a menu from a titleset and PGC index
func (d *DVD) GetMenu(tsi int, pgci int) *Menu {
	ts := d.GetTitleset(tsi)
	if ts == nil {
		return nil
	}
	pgc := ts.GetMenu(pgci)
	if pgc == nil {
		return nil
	}
	vob := pgc.GetFirstMenuVob()
	if vob == nil {
		return nil
	}
	return vob.MenuRef
}

// HasMenus returns true if at least one menu exists
func (d *DVD) HasMenus() bool {
	// Check VMGM
	for _, pgc := range d.Vmgm.PGCs {
		if pgc.VobCount() > 0 {
			return true
		}
	}
	// Check titlesets
	for _, ts := range d.Titlesets {
		if ts.MenuCount() > 0 {
			return true
		}
	}
	return false
}

// GetAudioStreamCount returns the total number of audio streams
func (d *DVD) GetAudioStreamCount() int {
	count := 0
	for _, ts := range d.Titlesets {
		for _, title := range ts.Titles {
			for _, vob := range title.Vobs {
				count += len(vob.GetAudioStreams())
			}
		}
	}
	return count
}

// GetSubtitleStreamsCount returns the total number of subtitle streams
func (d *DVD) GetSubtitleStreamsCount() int {
	count := 0
	for _, ts := range d.Titlesets {
		for _, title := range ts.Titles {
			for _, vob := range title.Vobs {
				count += len(vob.GetSubtitleStreams())
			}
		}
	}
	return count
}

// GetPath returns the path of the loaded project file
func (d *DVD) GetPath(withSep bool) string {
	if d.Filename == "" {
		return ""
	}
	// Simple implementation - in real code would use filepath
	if withSep {
		// Find last separator
		for i := len(d.Filename) - 1; i >= 0; i-- {
			if d.Filename[i] == '/' || d.Filename[i] == '\\' {
				return d.Filename[:i+1]
			}
		}
	}
	return d.Filename
}

// GetDefPostCommandStr returns the default post command as a string
func (d *DVD) GetDefPostCommandStr() string {
	switch d.DefPostCommand {
	case CmdCALL_LAST_MENU:
		return "call last menu;"
	case CmdCALL_ROOT_MENU:
		return "call vmgm menu entry root;"
	case CmdJUMP_NEXT_TITLE:
		return "jump next title;"
	default:
		return ""
	}
}

// SetDefPostCommand sets the default post command and optionally updates all titles
func (d *DVD) SetDefPostCommand(cmd DefaultPostCommand, updateTitles bool) {
	d.DefPostCommand = cmd
	if updateTitles {
		postCmd := d.GetDefPostCommandStr()
		for _, ts := range d.Titlesets {
			for _, title := range ts.Titles {
				for _, vob := range title.Vobs {
					for _, cell := range vob.Cells {
						cell.VMCommand = postCmd
					}
				}
			}
		}
	}
}

// GetCapacityValue returns the disc capacity in KB
func (d *DVD) GetCapacityValue() int64 {
	return d.Capacity.CapacityKB()
}

// HasCallLastMenu returns true if at least one title uses "call last menu"
func (d *DVD) HasCallLastMenu() bool {
	for _, ts := range d.Titlesets {
		for _, title := range ts.Titles {
			for _, vob := range title.Vobs {
				for _, cell := range vob.Cells {
					if cell.VMCommand == "call last menu;" {
						return true
					}
				}
			}
		}
	}
	return false
}

// HasPlayAllTitlesetButton returns true if any button has "Play all titlesets"
func (d *DVD) HasPlayAllTitlesetButton() bool {
	for _, ts := range d.Titlesets {
		for _, menu := range ts.Menus {
			for _, vob := range menu.Vobs {
				if vob.MenuRef != nil {
					for _, obj := range vob.MenuRef.Objects {
						if obj.Type == MotBUTTON && obj.Action != nil && obj.Action.PlayAllTitlesets {
							return true
						}
					}
				}
			}
		}
	}
	return false
}

// FindFreeRegister finds a g-register that is not used
func (d *DVD) FindFreeRegister() int {
	for g := 0; g <= 15; g++ {
		if !d.IsRegisterUsed(g) {
			return g
		}
	}
	return -1
}

// IsRegisterUsed returns true if the given g-register is used
func (d *DVD) IsRegisterUsed(g int) bool {
	// Check if used in play all or remember last button
	if d.PlayAllRegister == g || d.RememberLastButtonRegister == g || d.LastMenuRegister == g {
		return true
	}
	// Would need to parse VM commands to check all uses
	// For now, just check the special registers
	return false
}

// Clone creates a copy of the DVD
func (d *DVD) Clone() *DVD {
	newDVD := *d
	newDVD.Titlesets = make([]*Titleset, len(d.Titlesets))
	for i, ts := range d.Titlesets {
		newDVD.Titlesets[i] = ts.Clone()
	}
	newDVD.Vmgm = &Vmgm{
		PGCs: make([]*Pgc, len(d.Vmgm.PGCs)),
		FPC:  d.Vmgm.FPC,
	}
	for i, pgc := range d.Vmgm.PGCs {
		newDVD.Vmgm.PGCs[i] = pgc.Clone()
	}
	if d.TitleMenuTemplate != nil {
		newDVD.TitleMenuTemplate = make([]byte, len(d.TitleMenuTemplate))
		copy(newDVD.TitleMenuTemplate, d.TitleMenuTemplate)
	}
	return &newDVD
}
