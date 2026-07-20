package model

// Pgc represents a Program Chain (the fundamental DVD navigation unit)
type Pgc struct {
	// VOBs in this PGC
	Vobs []*Vob

	// Navigation entry points
	Entries map[EntryType]int // Entry type -> VOB index

	// VM pre/post commands
	Pre  string // VM command to execute before playing
	Post string // VM command to execute after playing

	// Color palette (16 colors for DVD subpicture)
	Palette [16][3]byte // RGB values

	// Audio language codes (ISO 639)
	AudioLangCodes []string

	// Subpicture streams
	SubPictures []*SubPicture

	// Video parameters
	Video *VideoParams

	// PGC index within the titleset or VMGM
	Index int

	// Whether this is a menu PGC or title PGC
	IsMenu bool
}

// SubPicture represents a subpicture stream
type SubPicture struct {
	// Language code (ISO 639)
	Language string

	// Stream ID
	StreamID int

	// Mode (0=normal, 1=wide, 2=letterbox, 3=panscan)
	Mode int
}

// VideoParams represents video parameters for a PGC
type VideoParams struct {
	Format     VideoFormat
	AspectRatio AspectRatio
}

// NewPgc creates a new PGC
func NewPgc() *Pgc {
	return &Pgc{
		Vobs:            make([]*Vob, 0),
		Entries:         make(map[EntryType]int),
		AudioLangCodes:  make([]string, 0),
		SubPictures:     make([]*SubPicture, 0),
		Video: &VideoParams{
			Format:     VfPAL,
			AspectRatio: Ar16_9,
		},
	}
}

// NewMenuPgc creates a new menu PGC
func NewMenuPgc() *Pgc {
	pgc := NewPgc()
	pgc.IsMenu = true
	return pgc
}

// NewTitlePgc creates a new title PGC
func NewTitlePgc() *Pgc {
	pgc := NewPgc()
	pgc.IsMenu = false
	return pgc
}

// AddVob adds a VOB to the PGC
func (p *Pgc) AddVob(vob *Vob) {
	vob.Order = len(p.Vobs)
	p.Vobs = append(p.Vobs, vob)
}

// GetVob returns the VOB at the given index
func (p *Pgc) GetVob(index int) *Vob {
	if index >= 0 && index < len(p.Vobs) {
		return p.Vobs[index]
	}
	return nil
}

// VobCount returns the number of VOBs
func (p *Pgc) VobCount() int {
	return len(p.Vobs)
}

// SetEntry sets a navigation entry point
func (p *Pgc) SetEntry(entry EntryType, vobIndex int) {
	p.Entries[entry] = vobIndex
}

// GetEntry returns the VOB index for the given entry type
func (p *Pgc) GetEntry(entry EntryType) (int, bool) {
	idx, ok := p.Entries[entry]
	return idx, ok
}

// AddAudioLangCode adds an audio language code
func (p *Pgc) AddAudioLangCode(code string) {
	p.AudioLangCodes = append(p.AudioLangCodes, code)
}

// AddSubPicture adds a subpicture stream
func (p *Pgc) AddSubPicture(sp *SubPicture) {
	p.SubPictures = append(p.SubPictures, sp)
}

// GetDuration returns the total duration of all VOBs in milliseconds
func (p *Pgc) GetDuration() int64 {
	var total int64
	for _, vob := range p.Vobs {
		total += vob.GetDuration()
	}
	return total
}

// GetFirstMenuVob returns the first menu VOB (if any)
func (p *Pgc) GetFirstMenuVob() *Vob {
	for _, vob := range p.Vobs {
		if vob.IsMenu() {
			return vob
		}
	}
	return nil
}

// Clone creates a copy of the PGC
func (p *Pgc) Clone() *Pgc {
	newPgc := *p
	newPgc.Vobs = make([]*Vob, len(p.Vobs))
	for i, vob := range p.Vobs {
		newPgc.Vobs[i] = vob.Clone()
	}
	newPgc.Entries = make(map[EntryType]int)
	for k, v := range p.Entries {
		newPgc.Entries[k] = v
	}
	newPgc.AudioLangCodes = make([]string, len(p.AudioLangCodes))
	copy(newPgc.AudioLangCodes, p.AudioLangCodes)
	newPgc.SubPictures = make([]*SubPicture, len(p.SubPictures))
	copy(newPgc.SubPictures, p.SubPictures)
	return &newPgc
}
