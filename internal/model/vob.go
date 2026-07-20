package model

// Vob represents a Video Object (video segment in a DVD)
type Vob struct {
	// Source: either a filename, a Menu, or a Slideshow
	Filename   string     // Video file path
	MenuRef    *Menu      // Reference to a menu (for menu VOBs)
	SlideshowRef *Slideshow // Reference to a slideshow

	// Audio files (can have multiple audio streams)
	AudioFiles []string

	// Text subtitles
	TextSubtitles []*TextSub

	// Cells (chapter/program markers)
	Cells []*Cell

	// Streams (audio/video/subtitle)
	Streams []*Stream

	// Processing properties
	CropLeft   int    // Crop pixels from left
	CropRight  int    // Crop pixels from right
	CropTop    int    // Crop pixels from top
	CropBottom int    // Crop pixels from bottom
	PadLeft    int    // Pad pixels to left
	PadRight   int    // Pad pixels to right
	PadTop     int    // Pad pixels to top
	PadBottom  int    // Pad pixels to bottom

	// Encoding properties
	FadeIn           int     // Fade in duration in milliseconds
	FadeOut          int     // Fade out duration in milliseconds
	Interlaced       bool    // Whether the video is interlaced
	KeepAspectRatio  bool    // Whether to keep aspect ratio
	CustomFilters    string  // Custom ffmpeg filters

	// Time properties
	RecordingTime    int64   // Recording time in milliseconds
	StartTime        int64   // Start time in milliseconds
	EndTime          int64   // End time in milliseconds

	// VOB ID (for dvdauthor)
	VobID int

	// Order in the PGC
	Order int
}

// NewVob creates a new VOB with the given filename
func NewVob(filename string) *Vob {
	return &Vob{
		Filename:        filename,
		KeepAspectRatio: true,
		Streams:         make([]*Stream, 0),
		Cells:           make([]*Cell, 0),
		AudioFiles:      make([]string, 0),
		TextSubtitles:   make([]*TextSub, 0),
	}
}

// NewMenuVob creates a new VOB for a menu
func NewMenuVob(menu *Menu) *Vob {
	return &Vob{
		MenuRef:         menu,
		KeepAspectRatio: true,
		Streams:         make([]*Stream, 0),
		Cells:           make([]*Cell, 0),
		AudioFiles:      make([]string, 0),
		TextSubtitles:   make([]*TextSub, 0),
	}
}

// NewSlideshowVob creates a new VOB for a slideshow
func NewSlideshowVob(slideshow *Slideshow) *Vob {
	return &Vob{
		SlideshowRef:    slideshow,
		KeepAspectRatio: true,
		Streams:         make([]*Stream, 0),
		Cells:           make([]*Cell, 0),
		AudioFiles:      make([]string, 0),
		TextSubtitles:   make([]*TextSub, 0),
	}
}

// IsMenu returns true if this VOB is a menu
func (v *Vob) IsMenu() bool {
	return v.MenuRef != nil
}

// IsSlideshow returns true if this VOB is a slideshow
func (v *Vob) IsSlideshow() bool {
	return v.SlideshowRef != nil
}

// IsVideo returns true if this VOB is a video file
func (v *Vob) IsVideo() bool {
	return v.Filename != "" && v.MenuRef == nil && v.SlideshowRef == nil
}

// GetDuration returns the duration in milliseconds
func (v *Vob) GetDuration() int64 {
	if v.EndTime > v.StartTime {
		return v.EndTime - v.StartTime
	}
	return v.RecordingTime
}

// AddCell adds a cell to the VOB
func (v *Vob) AddCell(cell *Cell) {
	v.Cells = append(v.Cells, cell)
}

// GetCell returns the cell at the given index
func (v *Vob) GetCell(index int) *Cell {
	if index >= 0 && index < len(v.Cells) {
		return v.Cells[index]
	}
	return nil
}

// CellCount returns the number of cells
func (v *Vob) CellCount() int {
	return len(v.Cells)
}

// AddStream adds a stream to the VOB
func (v *Vob) AddStream(stream *Stream) {
	v.Streams = append(v.Streams, stream)
}

// GetVideoStream returns the video stream (if any)
func (v *Vob) GetVideoStream() *Stream {
	for _, stream := range v.Streams {
		if stream.Type == StVIDEO {
			return stream
		}
	}
	return nil
}

// GetAudioStreams returns all audio streams
func (v *Vob) GetAudioStreams() []*Stream {
	var streams []*Stream
	for _, stream := range v.Streams {
		if stream.Type == StAUDIO {
			streams = append(streams, stream)
		}
	}
	return streams
}

// GetSubtitleStreams returns all subtitle streams
func (v *Vob) GetSubtitleStreams() []*Stream {
	var streams []*Stream
	for _, stream := range v.Streams {
		if stream.Type == StSUBTITLE {
			streams = append(streams, stream)
		}
	}
	return streams
}

// AddAudioFile adds an audio file to the VOB
func (v *Vob) AddAudioFile(filename string) {
	v.AudioFiles = append(v.AudioFiles, filename)
}

// AddTextSubtitle adds a text subtitle to the VOB
func (v *Vob) AddTextSubtitle(sub *TextSub) {
	v.TextSubtitles = append(v.TextSubtitles, sub)
}

// Clone creates a copy of the VOB
func (v *Vob) Clone() *Vob {
	newVob := *v
	newVob.Cells = make([]*Cell, len(v.Cells))
	for i, cell := range v.Cells {
		newVob.Cells[i] = cell.Clone()
	}
	newVob.Streams = make([]*Stream, len(v.Streams))
	for i, stream := range v.Streams {
		newVob.Streams[i] = stream.Clone()
	}
	newVob.AudioFiles = make([]string, len(v.AudioFiles))
	copy(newVob.AudioFiles, v.AudioFiles)
	newVob.TextSubtitles = make([]*TextSub, len(v.TextSubtitles))
	for i, sub := range v.TextSubtitles {
		newVob.TextSubtitles[i] = sub.Clone()
	}
	return &newVob
}
