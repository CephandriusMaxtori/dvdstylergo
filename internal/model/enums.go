package model

// VideoFormat represents the video format for DVD encoding
type VideoFormat int

const (
	VfNONE           VideoFormat = iota
	VfCOPY                       // Copy video as-is (no transcoding)
	VfPAL                        // PAL 720x576
	VfNTSC                       // NTSC 720x480
	VfPAL_CROPPED                // PAL with cropping
	VfNTSC_CROPPED               // NTSC with cropping
	VfPAL_HALF_DVD               // Half DVD PAL
	VfNTSC_HALF_DVD              // Half DVD NTSC
	VfPAL_HALF_DVD_CROPPED       // Half DVD PAL cropped
	VfNTSC_HALF_DVD_CROPPED      // Half DVD NTSC cropped
	VfPAL_HDV                    // HDV PAL (1440x1080)
	VfNTSC_HDV                   // HDV NTSC (1440x1080)
	VfPAL_FULL_HD                // Full HD PAL (1920x1080)
	VfNTSC_FULL_HD               // Full HD NTSC (1920x1080)
)

// String returns the display name for the video format
func (vf VideoFormat) String() string {
	switch vf {
	case VfNONE:
		return "None"
	case VfCOPY:
		return "Copy"
	case VfPAL:
		return "PAL"
	case VfNTSC:
		return "NTSC"
	case VfPAL_CROPPED:
		return "PAL cropped"
	case VfNTSC_CROPPED:
		return "NTSC cropped"
	case VfPAL_HALF_DVD:
		return "Half DVD PAL"
	case VfNTSC_HALF_DVD:
		return "Half DVD NTSC"
	case VfPAL_HALF_DVD_CROPPED:
		return "Half DVD PAL cropped"
	case VfNTSC_HALF_DVD_CROPPED:
		return "Half DVD NTSC cropped"
	case VfPAL_HDV:
		return "HDV PAL"
	case VfNTSC_HDV:
		return "HDV NTSC"
	case VfPAL_FULL_HD:
		return "Full HD PAL"
	case VfNTSC_FULL_HD:
		return "Full HD NTSC"
	default:
		return "Unknown"
	}
}

// Width returns the width in pixels for the video format
func (vf VideoFormat) Width() int {
	switch vf {
	case VfPAL, VfPAL_CROPPED, VfPAL_HDV:
		return 720
	case VfNTSC, VfNTSC_CROPPED, VfNTSC_HDV:
		return 720
	case VfPAL_HALF_DVD, VfPAL_HALF_DVD_CROPPED:
		return 352
	case VfNTSC_HALF_DVD, VfNTSC_HALF_DVD_CROPPED:
		return 352
	case VfPAL_FULL_HD, VfNTSC_FULL_HD:
		return 1920
	default:
		return 0
	}
}

// Height returns the height in pixels for the video format
func (vf VideoFormat) Height() int {
	switch vf {
	case VfPAL, VfPAL_CROPPED:
		return 576
	case VfNTSC, VfNTSC_CROPPED:
		return 480
	case VfPAL_HALF_DVD, VfPAL_HALF_DVD_CROPPED:
		return 576
	case VfNTSC_HALF_DVD, VfNTSC_HALF_DVD_CROPPED:
		return 480
	case VfPAL_HDV, VfNTSC_HDV, VfPAL_FULL_HD, VfNTSC_FULL_HD:
		return 1080
	default:
		return 0
	}
}

// FPS returns the frames per second for the video format
func (vf VideoFormat) FPS() float64 {
	switch vf {
	case VfPAL, VfPAL_CROPPED, VfPAL_HALF_DVD, VfPAL_HALF_DVD_CROPPED, VfPAL_HDV, VfPAL_FULL_HD:
		return 25.0
	case VfNTSC, VfNTSC_CROPPED, VfNTSC_HALF_DVD, VfNTSC_HALF_DVD_CROPPED, VfNTSC_HDV, VfNTSC_FULL_HD:
		return 30000.0 / 1001.0 // 29.97
	default:
		return 0
	}
}

// IsPAL returns true if the format is PAL-based
func (vf VideoFormat) IsPAL() bool {
	return vf == VfPAL || vf == VfPAL_CROPPED || vf == VfPAL_HALF_DVD ||
		vf == VfPAL_HALF_DVD_CROPPED || vf == VfPAL_HDV || vf == VfPAL_FULL_HD
}

// IsNTSC returns true if the format is NTSC-based
func (vf VideoFormat) IsNTSC() bool {
	return vf == VfNTSC || vf == VfNTSC_CROPPED || vf == VfNTSC_HALF_DVD ||
		vf == VfNTSC_HALF_DVD_CROPPED || vf == VfNTSC_HDV || vf == VfNTSC_FULL_HD
}

// AudioFormat represents the audio format for DVD encoding
type AudioFormat int

const (
	AfNONE AudioFormat = iota
	AfCOPY             // Copy audio as-is
	AfMP2              // MPEG Layer 2
	AfAC3              // AC3 (Dolby Digital)
	AfPCM              // PCM (uncompressed)
)

// String returns the display name for the audio format
func (af AudioFormat) String() string {
	switch af {
	case AfNONE:
		return "None"
	case AfCOPY:
		return "Copy"
	case AfMP2:
		return "MP2"
	case AfAC3:
		return "AC3"
	case AfPCM:
		return "PCM"
	default:
		return "Unknown"
	}
}

// SampleRate returns the sample rate in Hz for the audio format
func (af AudioFormat) SampleRate() int {
	switch af {
	case AfMP2, AfAC3:
		return 48000
	case AfPCM:
		return 48000
	default:
		return 0
	}
}

// BitsPerSample returns the bits per sample for the audio format
func (af AudioFormat) BitsPerSample() int {
	switch af {
	case AfMP2:
		return 16
	case AfAC3:
		return 16
	case AfPCM:
		return 16
	default:
		return 0
	}
}

// SubtitleFormat represents the subtitle format for DVD encoding
type SubtitleFormat int

const (
	SfNONE   SubtitleFormat = iota
	SfCOPY                  // Copy subtitle as-is
	SfDVD                   // DVD subpicture format
)

// String returns the display name for the subtitle format
func (sf SubtitleFormat) String() string {
	switch sf {
	case SfNONE:
		return "None"
	case SfCOPY:
		return "Copy"
	case SfDVD:
		return "DVD"
	default:
		return "Unknown"
	}
}

// AspectRatio represents the aspect ratio for video
type AspectRatio int

const (
	ArAUTO AspectRatio = iota
	Ar4_3             // 4:3 standard
	Ar16_9            // 16:9 widescreen
)

// String returns the display name for the aspect ratio
func (ar AspectRatio) String() string {
	switch ar {
	case ArAUTO:
		return "Auto"
	case Ar4_3:
		return "4:3"
	case Ar16_9:
		return "16:9"
	default:
		return "Unknown"
	}
}

// DvdResolution represents the DVD resolution setting
type DvdResolution int

const (
	DvdSD     DvdResolution = iota // Standard Definition
	DvdHalfHD                      // Half HD (1440x1080)
	DvdHDV                         // HDV
	DvdFullHD                      // Full HD (1920x1080)
)

// String returns the display name for the DVD resolution
func (dr DvdResolution) String() string {
	switch dr {
	case DvdSD:
		return "SD"
	case DvdHalfHD:
		return "Half HD"
	case DvdHDV:
		return "HDV"
	case DvdFullHD:
		return "Full HD"
	default:
		return "Unknown"
	}
}

// DiscCapacity represents the disc capacity setting
type DiscCapacity int

const (
	DcCD        DiscCapacity = iota // CD (700MB)
	DcDVD1                         // DVD-1 (1.4GB)
	DcDVD2                         // DVD-2 (2.8GB)
	DcDVD5                         // DVD-5 (4.7GB)
	DcDVD9                         // DVD-9 (8.5GB)
	DcUNLIMITED                    // No limit
)

// String returns the display name for the disc capacity
func (dc DiscCapacity) String() string {
	switch dc {
	case DcCD:
		return "CD (700 MB)"
	case DcDVD1:
		return "DVD-1 (1.4 GB)"
	case DcDVD2:
		return "DVD-2 (2.8 GB)"
	case DcDVD5:
		return "DVD-5 (4.7 GB)"
	case DcDVD9:
		return "DVD-9 (8.5 GB)"
	case DcUNLIMITED:
		return "Unlimited"
	default:
		return "Unknown"
	}
}

// CapacityKB returns the capacity in kilobytes
func (dc DiscCapacity) CapacityKB() int64 {
	switch dc {
	case DcCD:
		return 700 * 1024 // 700 MB
	case DcDVD1:
		return 1400 * 1024 // 1.4 GB
	case DcDVD2:
		return 2800 * 1024 // 2.8 GB
	case DcDVD5:
		return 4700 * 1024 // 4.7 GB
	case DcDVD9:
		return 8500 * 1024 // 8.5 GB
	case DcUNLIMITED:
		return 0
	default:
		return 0
	}
}

// DefaultPostCommand represents the default post-command for titles
type DefaultPostCommand int

const (
	CmdCALL_LAST_MENU   DefaultPostCommand = iota // Call last menu
	CmdCALL_ROOT_MENU                              // Call root menu
	CmdJUMP_NEXT_TITLE                             // Jump to next title
)

// String returns the display name for the default post command
func (dpc DefaultPostCommand) String() string {
	switch dpc {
	case CmdCALL_LAST_MENU:
		return "Call last menu"
	case CmdCALL_ROOT_MENU:
		return "Call root menu"
	case CmdJUMP_NEXT_TITLE:
		return "Jump to next title"
	default:
		return "Unknown"
	}
}

// FirstField represents the field order for interlaced video
type FirstField int

const (
	FfAUTO   FirstField = iota // Auto-detect
	FfBOTTOM                   // Bottom field first
	FfTOP                      // Top field first
)

// WidescreenType represents the widescreen encoding mode
type WidescreenType int

const (
	WtAUTO         WidescreenType = iota // Auto-detect
	WtNOPANSCAN                          // No pan-scan
	WtNOLETTERBOX                        // No letterbox
)

// StreamType represents the type of a stream
type StreamType int

const (
	StVIDEO    StreamType = iota // Video stream
	StAUDIO                     // Audio stream
	StSUBTITLE                  // Subtitle stream
)

// DVDFileType represents the type of XML file being generated
type DVDFileType int

const (
	DVDSTYLER_XML  DVDFileType = iota // DVDStyler project file
	DVDAUTHOR_XML                     // dvdauthor configuration
	SPUMUX_XML                        // spumux configuration
)

// CacheFileType represents the type of cached file
type CacheFileType int

const (
	CfVIDEO   CacheFileType = iota // Video file
	CfAUDIO                        // Audio file
	CfSUBTITLE                     // Subtitle file
)

// MenuObjectType represents the type of menu object
type MenuObjectType int

const (
	MotUNKNOWN MenuObjectType = iota
	MotIMAGE
	MotTEXT
	MotBUTTON
)

// DVD ID encoding helpers
// These pack/unpack tsi (titleset index), pgci (PGC index),
// vobi (VOB index), and menu flag into a single int.

// MakeId creates a VOB ID from titleset index, PGC index, VOB index, and menu flag
func MakeId(tsi, pgci, vobi int, menu bool) int {
	menuVal := 0
	if menu {
		menuVal = 0
	} else {
		menuVal = 1
	}
	return ((tsi+1)<<24) + ((pgci*2+menuVal)<<8) + vobi
}

// GetTsi extracts the titleset index from a VOB ID
func GetTsi(id int) int {
	return (id >> 24) - 1
}

// GetPgci extracts the PGC index from a VOB ID
func GetPgci(id int) int {
	return ((id >> 8) & 0xFFFF) / 2
}

// IsMenu checks if a VOB ID represents a menu
func IsMenuId(id int) bool {
	return ((id>>8)&0xFFFF)%2 == 0
}

// GetVobi extracts the VOB index from a VOB ID
func GetVobi(id int) int {
	return id & 0xFF
}
