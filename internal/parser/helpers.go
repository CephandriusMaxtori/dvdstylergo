package parser

import (
	"strconv"
	"strings"

	"github.com/dvdstyler/dvdstyler-go/internal/model"
)

// parseTime parses a DVD time string like "00:01:30.0" or "1.5" into milliseconds.
func parseTime(s string) int64 {
	if s == "" || s == "inf" {
		return 0
	}
	// Try parsing as seconds first (e.g. "1.5")
	if !strings.Contains(s, ":") {
		f, err := strconv.ParseFloat(s, 64)
		if err == nil {
			return int64(f * 1000)
		}
		return 0
	}
	// Parse HH:MM:SS.mmm format
	parts := strings.Split(s, ":")
	if len(parts) != 3 {
		return 0
	}
	hours, _ := strconv.ParseInt(parts[0], 10, 64)
	minutes, _ := strconv.ParseInt(parts[1], 10, 64)
	secParts := strings.SplitN(parts[2], ".", 2)
	seconds, _ := strconv.ParseInt(secParts[0], 10, 64)
	var millis int64
	if len(secParts) > 1 {
		// Pad or truncate to 3 digits
		frac := secParts[1]
		if len(frac) > 3 {
			frac = frac[:3]
		}
		for len(frac) < 3 {
			frac += "0"
		}
		millis, _ = strconv.ParseInt(frac, 10, 64)
	}
	return hours*3600000 + minutes*60000 + seconds*1000 + millis
}

// parseInt parses a string to int, returning 0 on failure.
func parseInt(s string) int {
	if s == "" {
		return 0
	}
	v, _ := strconv.Atoi(s)
	return v
}

// parseInt64 parses a string to int64, returning 0 on failure.
func parseInt64(s string) int64 {
	if s == "" {
		return 0
	}
	v, _ := strconv.ParseInt(s, 10, 64)
	return v
}

// parseFloat parses a string to float64, returning 0 on failure.
func parseFloat(s string) float64 {
	if s == "" {
		return 0
	}
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

// parseBool parses a string to bool ("1" or "true" = true).
func parseBool(s string) bool {
	return s == "1" || strings.ToLower(s) == "true"
}

// parseVideoFormat converts a string video format enum to model.VideoFormat.
// The XML stores the integer value directly in format >= 3 projects.
func parseVideoFormat(s string) model.VideoFormat {
	// Try string names first (format 2 and earlier)
	switch strings.ToLower(s) {
	case "pal":
		return model.VfPAL
	case "ntsc":
		return model.VfNTSC
	case "copy":
		return model.VfCOPY
	}
	// Try as integer
	v := parseInt(s)
	if v >= 0 && v <= int(model.VfNTSC_FULL_HD) {
		return model.VideoFormat(v)
	}
	return model.VfNONE
}

// parseAudioFormat converts a string audio format enum to model.AudioFormat.
func parseAudioFormat(s string) model.AudioFormat {
	v := parseInt(s)
	if v >= 0 && v <= int(model.AfPCM) {
		return model.AudioFormat(v)
	}
	return model.AfNONE
}

// parseAspectRatio converts a string aspect ratio to model.AspectRatio.
func parseAspectRatio(s string) model.AspectRatio {
	switch strings.ToLower(s) {
	case "4:3":
		return model.Ar4_3
	case "16:9":
		return model.Ar16_9
	}
	v := parseInt(s)
	if v >= 0 && v <= int(model.Ar16_9) {
		return model.AspectRatio(v)
	}
	return model.ArAUTO
}

// parseVideoFormatName converts a video format name string (like "pal") to model.VideoFormat
// used in the <video> element inside menus/titles.
func parseVideoFormatName(s string) model.VideoFormat {
	switch strings.ToLower(s) {
	case "pal":
		return model.VfPAL
	case "ntsc":
		return model.VfNTSC
	case "copy":
		return model.VfCOPY
	}
	// Try as integer
	return parseVideoFormat(s)
}

// parseAspectName converts an aspect ratio name (like "4:3") to model.AspectRatio
// used in the <video> element inside menus/titles.
func parseAspectName(s string) model.AspectRatio {
	switch strings.ToLower(s) {
	case "4:3":
		return model.Ar4_3
	case "16:9":
		return model.Ar16_9
	}
	return parseAspectRatio(s)
}

// parseWidescreen converts a widescreen type name to model.WidescreenType.
func parseWidescreen(s string) model.WidescreenType {
	switch strings.ToLower(s) {
	case "nopanscan":
		return model.WtNOPANSCAN
	case "noletterbox":
		return model.WtNOLETTERBOX
	default:
		return model.WtAUTO
	}
}

// parseEntryTypes parses a comma-separated entry string (e.g. "root,ptt")
// into a slice of model.EntryType.
func parseEntryTypes(s string) []model.EntryType {
	if s == "" {
		return nil
	}
	var entries []model.EntryType
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		switch strings.ToLower(part) {
		case "root":
			entries = append(entries, model.ENTRY_ROOT)
		case "title":
			entries = append(entries, model.ENTRY_TITLE)
		case "ptt":
			entries = append(entries, model.ENTRY_PTT)
		case "fpc":
			entries = append(entries, model.ENTRY_FPC)
		case "cell":
			entries = append(entries, model.ENTRY_CELL)
		case "program":
			entries = append(entries, model.ENTRY_PROGRAM)
		case "pgc":
			entries = append(entries, model.ENTRY_PGC)
		case "next":
			entries = append(entries, model.ENTRY_NEXT)
		case "prev":
			entries = append(entries, model.ENTRY_PREV)
		case "top":
			entries = append(entries, model.ENTRY_TOP)
		case "up":
			entries = append(entries, model.ENTRY_UP)
		case "last":
			entries = append(entries, model.ENTRY_LAST)
		}
	}
	return entries
}

// parseSubpictureMode converts a subpicture mode string to an int.
func parseSubpictureMode(s string) int {
	switch strings.ToLower(s) {
	case "widescreen":
		return 1
	case "letterbox":
		return 2
	case "panscan":
		return 3
	default:
		return 0
	}
}

// parseSubtitleFormat converts a subtitle format string/number to model.SubtitleFormat.
func parseSubtitleFormat(s string) model.SubtitleFormat {
	v := parseInt(s)
	if v >= 0 && v <= int(model.SfDVD) {
		return model.SubtitleFormat(v)
	}
	return model.SfNONE
}
