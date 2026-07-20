package model

// Stream represents a single audio/video/subtitle stream within a VOB
type Stream struct {
	// Stream type (video, audio, subtitle)
	Type StreamType

	// Source properties (from the original file)
	SourceCodec       string  // Codec name (e.g., "mpeg2video", "mp2")
	SourceBitrate     int     // Bitrate in kbps
	SourceChannels    int     // Number of audio channels
	SourceSampleRate  int     // Sample rate in Hz (audio)
	SourceWidth       int     // Video width in pixels
	SourceHeight      int     // Video height in pixels
	SourceAspectRatio string  // Aspect ratio string (e.g., "4:3", "16:9")
	SourceFPS         float64 // Frames per second

	// Destination properties (for encoding)
	DestFormat    SubtitleFormat // Subtitle format (for subtitle streams)
	AudioFormat   AudioFormat    // Audio format (for audio streams)
	AudioVolume   int            // Audio volume (0-100, for audio streams)
	ChannelNumber int            // Channel number (for audio streams)
	ReplayGain    float64        // Replay gain value
	Filters       string         // Video filters string

	// Stream index in the source file
	SourceIndex int
}

// NewVideoStream creates a new video stream
func NewVideoStream() *Stream {
	return &Stream{
		Type: StVIDEO,
	}
}

// NewAudioStream creates a new audio stream
func NewAudioStream() *Stream {
	return &Stream{
		Type:        StAUDIO,
		AudioFormat: AfMP2,
		AudioVolume: 100,
	}
}

// NewSubtitleStream creates a new subtitle stream
func NewSubtitleStream() *Stream {
	return &Stream{
		Type:       StSUBTITLE,
		DestFormat: SfDVD,
	}
}

// Clone creates a copy of the stream
func (s *Stream) Clone() *Stream {
	newStream := *s
	return &newStream
}
