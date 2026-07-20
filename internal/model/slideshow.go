package model

// Slide represents a single slide in a slideshow
type Slide struct {
	// Image file path
	Filename string

	// Transition name (e.g., "fade", "dissolve", "none")
	Transition string

	// Duration in milliseconds (0 = use slideshow default)
	Duration int64
}

// NewSlide creates a new slide with the given filename
func NewSlide(filename string) *Slide {
	return &Slide{
		Filename:   filename,
		Transition: "fade",
	}
}

// Clone creates a copy of the slide
func (s *Slide) Clone() *Slide {
	newSlide := *s
	return &newSlide
}

// Slideshow represents an image slideshow with transitions
type Slideshow struct {
	// Slides in the slideshow
	Slides []*Slide

	// Global settings
	Duration      int64       // Default slide duration in milliseconds
	TransitionType string     // Default transition type
	VideoFormat   VideoFormat // Video format for the slideshow
	AspectRatio   AspectRatio // Aspect ratio

	// Background audio
	BackgroundAudio string // Background audio file path
	AudioVolume     int    // Audio volume (0-100)
}

// NewSlideshow creates a new slideshow with default settings
func NewSlideshow() *Slideshow {
	return &Slideshow{
		Slides:          make([]*Slide, 0),
		Duration:        5000, // 5 seconds per slide
		TransitionType:  "fade",
		VideoFormat:     VfPAL,
		AspectRatio:     Ar4_3,
		AudioVolume:     100,
	}
}

// AddSlide adds a slide to the slideshow
func (ss *Slideshow) AddSlide(slide *Slide) {
	ss.Slides = append(ss.Slides, slide)
}

// RemoveSlide removes a slide from the slideshow
func (ss *Slideshow) RemoveSlide(slide *Slide) {
	for i, s := range ss.Slides {
		if s == slide {
			ss.Slides = append(ss.Slides[:i], ss.Slides[i+1:]...)
			return
		}
	}
}

// GetSlide returns the slide at the given index
func (ss *Slideshow) GetSlide(index int) *Slide {
	if index >= 0 && index < len(ss.Slides) {
		return ss.Slides[index]
	}
	return nil
}

// SlideCount returns the number of slides
func (ss *Slideshow) SlideCount() int {
	return len(ss.Slides)
}

// GetTotalDuration returns the total duration of the slideshow
func (ss *Slideshow) GetTotalDuration() int64 {
	var total int64
	for _, slide := range ss.Slides {
		duration := slide.Duration
		if duration == 0 {
			duration = ss.Duration
		}
		total += duration
	}
	return total
}

// Clone creates a copy of the slideshow
func (ss *Slideshow) Clone() *Slideshow {
	newSS := *ss
	newSS.Slides = make([]*Slide, len(ss.Slides))
	for i, slide := range ss.Slides {
		newSS.Slides[i] = slide.Clone()
	}
	return &newSS
}
