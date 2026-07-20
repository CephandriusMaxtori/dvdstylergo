package model

// DVDAction represents a DVD navigation action
type DVDAction struct {
	// Target titleset index (-1 for VMGM)
	TargetTitleset int

	// Target PGC index
	TargetPgc int

	// Target chapter index (0 = first chapter)
	TargetChapter int

	// Target entry type
	TargetEntry EntryType

	// Whether this is a menu or title action
	IsMenu bool

	// Custom VM command string (if not using structured target)
	VMCommand string

	// Special action types
	PlayAll            bool // Play all titles in sequence
	PlayAllTitlesets   bool // Play all titlesets
	SelectAudio        bool // Select audio stream
	SelectSubtitle     bool // Select subtitle stream
	AudioStreamIndex   int  // Audio stream to select
	SubtitleStreamIndex int // Subtitle stream to select
}

// EntryType represents the entry point type for navigation
type EntryType int

const (
	ENTRY_NONE   EntryType = iota
	ENTRY_ROOT              // Root menu
	ENTRY_TITLE             // Title menu
	ENTRY_PTT               // Program/chapter
	ENTRY_FPC               // First program chain
	ENTRY_CELL              // Cell
	ENTRY_PROGRAM           // Program
	ENTRY_PGC               // PGC
	ENTRY_NEXT              // Next item
	ENTRY_PREV              // Previous item
	ENTRY_TOP               // Top item
	ENTRY_UP                // Up item
	ENTRY_LAST              // Last item
)

// String returns the display name for the entry type
func (et EntryType) String() string {
	switch et {
	case ENTRY_NONE:
		return "None"
	case ENTRY_ROOT:
		return "Root"
	case ENTRY_TITLE:
		return "Title"
	case ENTRY_PTT:
		return "Chapter"
	case ENTRY_FPC:
		return "FPC"
	case ENTRY_CELL:
		return "Cell"
	case ENTRY_PROGRAM:
		return "Program"
	case ENTRY_PGC:
		return "PGC"
	case ENTRY_NEXT:
		return "Next"
	case ENTRY_PREV:
		return "Previous"
	case ENTRY_TOP:
		return "Top"
	case ENTRY_UP:
		return "Up"
	case ENTRY_LAST:
		return "Last"
	default:
		return "Unknown"
	}
}

// NewDVDAction creates a new DVD action with default values
func NewDVDAction() *DVDAction {
	return &DVDAction{
		TargetTitleset: -1,
		TargetPgc:      0,
		TargetChapter:  0,
		TargetEntry:    ENTRY_NONE,
		IsMenu:         true,
	}
}

// NewJumpAction creates a new jump action to a specific target
func NewJumpAction(tsi, pgci, chapter int, isMenu bool) *DVDAction {
	return &DVDAction{
		TargetTitleset: tsi,
		TargetPgc:      pgci,
		TargetChapter:  chapter,
		TargetEntry:    ENTRY_NONE,
		IsMenu:         isMenu,
	}
}

// NewVMCommandAction creates a new action with a custom VM command
func NewVMCommandAction(command string) *DVDAction {
	return &DVDAction{
		VMCommand: command,
	}
}

// NewPlayAllAction creates a new "play all" action
func NewPlayAllAction() *DVDAction {
	return &DVDAction{
		PlayAll: true,
	}
}

// NewPlayAllTitlesetsAction creates a new "play all titlesets" action
func NewPlayAllTitlesetsAction() *DVDAction {
	return &DVDAction{
		PlayAllTitlesets: true,
	}
}

// NewSelectAudioAction creates a new audio stream selection action
func NewSelectAudioAction(streamIndex int) *DVDAction {
	return &DVDAction{
		SelectAudio:      true,
		AudioStreamIndex: streamIndex,
	}
}

// NewSelectSubtitleAction creates a new subtitle stream selection action
func NewSelectSubtitleAction(streamIndex int) *DVDAction {
	return &DVDAction{
		SelectSubtitle:     true,
		SubtitleStreamIndex: streamIndex,
	}
}

// IsEmpty returns true if the action has no target
func (da *DVDAction) IsEmpty() bool {
	return da.VMCommand == "" && da.TargetTitleset == -1 && !da.PlayAll && !da.PlayAllTitlesets
}

// Clone creates a copy of the DVD action
func (da *DVDAction) Clone() *DVDAction {
	newDA := *da
	return &newDA
}
