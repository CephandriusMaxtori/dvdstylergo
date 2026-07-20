package parser

import (
	"encoding/xml"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strings"

	"github.com/dvdstyler/dvdstyler-go/internal/model"
)

// Parser holds state during project file parsing.
type Parser struct {
	// Format version from the XML (2, 3, or 4)
	format int
	// Base directory of the project file (for resolving relative paths)
	baseDir string
	// Errors accumulated during parsing
	errors []error
}

// Open loads a DVDStyler project file and returns a populated DVD model.
func Open(filename string) (*model.DVD, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("reading file %s: %w", filename, err)
	}

	var xmlDoc xmlDVDStyler
	if err := xml.Unmarshal(data, &xmlDoc); err != nil {
		return nil, fmt.Errorf("parsing XML: %w", err)
	}

	p := &Parser{
		format:  xmlDoc.Format,
		baseDir: filepath.Dir(filename),
	}

	dvd := model.NewDVD()
	if err := p.putDVDXML(&xmlDoc, dvd); err != nil {
		return nil, err
	}

	if !strings.HasSuffix(strings.ToLower(filename), ".dvdt") {
		dvd.Filename = filename
	} else {
		dvd.TemplateFile = filename
	}

	return dvd, nil
}

// putDVDXML populates a DVD model from parsed XML data.
func (p *Parser) putDVDXML(doc *xmlDVDStyler, dvd *model.DVD) error {
	dvd.Label = doc.Name

	if doc.Template != "" {
		dvd.TemplateFile = doc.Template
	}
	if doc.OutputDir != "" {
		dvd.OutputDir = doc.OutputDir
	}
	if doc.IsoFile != "" {
		dvd.IsoFile = doc.IsoFile
	}
	if v := parseInt(doc.Resolution); v != 0 || doc.Resolution != "" {
		dvd.DvdResolution = model.DvdResolution(v)
	}
	if doc.Capacity != "" {
		v := parseInt(doc.Capacity)
		dvd.Capacity = model.DiscCapacity(v + 3) // XML stores offset by -3
	}
	if doc.Jumppad != "" {
		dvd.Jumppad = parseBool(doc.Jumppad)
	}
	if doc.EmptyMenu != "" {
		dvd.EmptyMenu = parseBool(doc.EmptyMenu)
	}

	// Video/audio format with version offset
	formatOffset := 0
	if p.format == 2 {
		formatOffset = 2
	} else if p.format == 3 {
		formatOffset = 1
	}
	if doc.VideoFormat != "" {
		v := parseInt(doc.VideoFormat)
		dvd.VideoFormat = model.VideoFormat(v + formatOffset)
	}
	if doc.AudioFormat != "" {
		v := parseInt(doc.AudioFormat)
		dvd.AudioFormat = model.AudioFormat(v + formatOffset)
	}
	if doc.AspectRatio != "" {
		dvd.AspectRatio = parseAspectRatio(doc.AspectRatio)
	}
	if doc.VideoBitrate != "" {
		v := parseInt(doc.VideoBitrate)
		if v == -1 {
			dvd.VideoBitrateAuto = true
			dvd.VideoBitrate = 4500
		} else {
			dvd.VideoBitrateAuto = false
			dvd.VideoBitrate = v
		}
	}
	if doc.AudioBitrate != "" {
		dvd.AudioBitrate = parseInt(doc.AudioBitrate)
	}
	if doc.DefPostCommand != "" {
		v := parseInt(doc.DefPostCommand)
		dvd.DefPostCommand = model.DefaultPostCommand(v)
	}

	// Parse colours
	if doc.Colours != nil {
		// Colours are stored in the global colour palette;
		// we don't have a direct field for them in the DVD model.
		// They're used by the UI. For now, we just acknowledge them.
		_ = doc.Colours
	}

	// Parse VMGM
	if doc.Vmgm != nil {
		if err := p.putVmgmXML(doc.Vmgm, dvd); err != nil {
			return fmt.Errorf("parsing vmgm: %w", err)
		}
	}

	// Parse titlesets
	for i, xmlTS := range doc.Titlesets {
		ts := model.NewTitleset(i)
		if err := p.putTitlesetXML(&xmlTS, ts, i); err != nil {
			return fmt.Errorf("parsing titleset %d: %w", i, err)
		}
		dvd.Titlesets = append(dvd.Titlesets, ts)
	}

	return nil
}

// putVmgmXML parses the VMGM section.
func (p *Parser) putVmgmXML(xmlVmgm *xmlVmgm, dvd *model.DVD) error {
	if xmlVmgm.Menus == nil {
		return nil
	}
	return p.putMenusXML(xmlVmgm.Menus, dvd, -1)
}

// putTitlesetXML parses a titleset (menus + titles).
func (p *Parser) putTitlesetXML(xmlTS *xmlTitleset, ts *model.Titleset, tsi int) error {
	if xmlTS.Menus != nil {
		// Parse menu PGCs - we need the DVD reference to add them
		for _, xmlPgc := range xmlTS.Menus.PGCs {
			pgc := model.NewMenuPgc()
			if err := p.putPgcXML(&xmlPgc, pgc, true); err != nil {
				return fmt.Errorf("parsing menu pgc: %w", err)
			}
			ts.AddMenu(pgc)
		}
	}

	if xmlTS.Titles != nil {
		for _, xmlPgc := range xmlTS.Titles.PGCs {
			pgc := model.NewTitlePgc()
			if err := p.putPgcXML(&xmlPgc, pgc, false); err != nil {
				return fmt.Errorf("parsing title pgc: %w", err)
			}
			ts.AddTitle(pgc)
		}
	}

	return nil
}

// putMenusXML parses a menus element (used for both VMGM and titleset menus).
// For VMGM (tsi=-1), it adds PGCs to dvd.Vmgm.
// For titleset menus, it's handled by putTitlesetXML.
func (p *Parser) putMenusXML(xmlMenus *xmlMenus, dvd *model.DVD, tsi int) error {
	for _, xmlPgc := range xmlMenus.PGCs {
		pgc := model.NewMenuPgc()
		if err := p.putPgcXML(&xmlPgc, pgc, true); err != nil {
			return fmt.Errorf("parsing pgc: %w", err)
		}
		dvd.Vmgm.AddPgc(pgc)
	}
	return nil
}

// putPgcXML parses a PGC element.
func (p *Parser) putPgcXML(xmlPgc *xmlPgc, pgc *model.Pgc, isMenu bool) error {
	pgc.IsMenu = isMenu

	// Parse entry attributes
	if xmlPgc.Entry != "" {
		entries := parseEntryTypes(xmlPgc.Entry)
		for i, entry := range entries {
			pgc.SetEntry(entry, i)
		}
	}

	// Parse palette
	if xmlPgc.Palette != "" {
		p.parsePalette(xmlPgc.Palette, pgc)
	}

	// Pre/post commands (stored as raw strings for Phase 3)
	pgc.Pre = strings.TrimSpace(xmlPgc.Pre)
	pgc.Post = strings.TrimSpace(xmlPgc.Post)

	// Parse VOBs
	for _, xmlVob := range xmlPgc.VOBs {
		vob := model.NewVob(xmlVob.File)
		if err := p.putVobXML(&xmlVob, vob); err != nil {
			return fmt.Errorf("parsing vob: %w", err)
		}
		pgc.AddVob(vob)
	}

	return nil
}

// parsePalette parses a palette attribute string into 16 RGB triples.
func (p *Parser) parsePalette(s string, pgc *model.Pgc) {
	// Palette format: comma-separated hex values like "00356a,aae3ff,..."
	parts := strings.Split(s, ",")
	for i, part := range parts {
		if i >= 16 {
			break
		}
		part = strings.TrimSpace(part)
		if len(part) != 6 {
			continue
		}
		r, ok1 := parseHexByte(part[0:2])
		g, ok2 := parseHexByte(part[2:4])
		b, ok3 := parseHexByte(part[4:6])
		if ok1 && ok2 && ok3 {
			pgc.Palette[i] = [3]byte{r, g, b}
		}
	}
}

// parseHexByte parses a 2-character hex string to a byte.
func parseHexByte(s string) (byte, bool) {
	if len(s) != 2 {
		return 0, false
	}
	var v byte
	for _, c := range s {
		v *= 16
		switch {
		case c >= '0' && c <= '9':
			v += byte(c - '0')
		case c >= 'a' && c <= 'f':
			v += byte(c-'a') + 10
		case c >= 'A' && c <= 'F':
			v += byte(c-'A') + 10
		default:
			return 0, false
		}
	}
	return v, true
}

// putVobXML parses a VOB element.
func (p *Parser) putVobXML(xmlVob *xmlVob, vob *model.Vob) error {
	vob.Filename = xmlVob.File

	// Parse pause
	if xmlVob.Pause == "inf" {
		vob.Cells = append(vob.Cells, &model.Cell{
			PauseDuration: -1, // -1 means infinite
		})
	}

	// Parse chapters (e.g. "0:01:00.0,0:05:30.0")
	chapterTimes := p.parseChapters(xmlVob.Chapters)

	// Parse time properties
	if xmlVob.StartTime != "" {
		vob.StartTime = parseTime(xmlVob.StartTime)
	}
	if xmlVob.RecordingTime != "" {
		vob.RecordingTime = parseTime(xmlVob.RecordingTime)
	}
	if xmlVob.DoNotTranscode != "" {
		// DoNotTranscode implies copy format
		if parseBool(xmlVob.DoNotTranscode) {
			vob.Interlaced = false
		}
	}
	if xmlVob.FadeIn != "" {
		vob.FadeIn = int(parseFloat(xmlVob.FadeIn) * 1000)
	}
	if xmlVob.FadeOut != "" {
		vob.FadeOut = int(parseFloat(xmlVob.FadeOut) * 1000)
	}
	if xmlVob.VideoFilters != "" {
		vob.CustomFilters = xmlVob.VideoFilters
	}

	// Parse video stream
	if xmlVob.Video != nil {
		stream := model.NewVideoStream()
		if xmlVob.Video.Format != "" {
			stream.AudioFormat = parseAudioFormat(xmlVob.Video.Format) // reuse parse for int
		}
		if xmlVob.Video.Interlaced != "" {
			vob.Interlaced = parseBool(xmlVob.Video.Interlaced)
		}
		if xmlVob.Video.KeepAspect != "" {
			vob.KeepAspectRatio = parseBool(xmlVob.Video.KeepAspect)
		}
		vob.AddStream(stream)
	}

	// Parse audio streams
	for i, xmlAudio := range xmlVob.Audio {
		stream := model.NewAudioStream()
		if xmlAudio.Format != "" {
			stream.AudioFormat = parseAudioFormat(xmlAudio.Format)
		}
		if xmlAudio.Volume != "" {
			stream.AudioVolume = int(parseFloat(xmlAudio.Volume) * 100)
		}
		if xmlAudio.ChannelNumber != "" {
			stream.ChannelNumber = parseInt(xmlAudio.ChannelNumber)
		}
		if xmlAudio.Filters != "" {
			stream.Filters = xmlAudio.Filters
		}
		stream.SourceIndex = i
		vob.AddStream(stream)

		// External audio file
		if xmlAudio.Filename != "" {
			vob.AddAudioFile(strings.TrimSpace(xmlAudio.Filename))
		}
	}

	// Parse subtitle streams
	for _, xmlSub := range xmlVob.Subtitle {
		stream := model.NewSubtitleStream()
		if xmlSub.Format != "" {
			stream.DestFormat = parseSubtitleFormat(xmlSub.Format)
		}
		vob.AddStream(stream)
	}

	// Parse text subtitle
	if xmlVob.TextSub != nil {
		sub := p.putTextSubXML(xmlVob.TextSub)
		vob.AddTextSubtitle(sub)
	}

	// Parse pad
	if xmlVob.Pad != nil {
		vob.PadLeft = xmlVob.Pad.Left
		vob.PadRight = xmlVob.Pad.Right
		vob.PadTop = xmlVob.Pad.Top
		vob.PadBottom = xmlVob.Pad.Bottom
	}

	// Parse crop
	if xmlVob.Crop != nil {
		vob.CropLeft = xmlVob.Crop.Left
		vob.CropRight = xmlVob.Crop.Right
		vob.CropTop = xmlVob.Crop.Top
		vob.CropBottom = xmlVob.Crop.Bottom
	}

	// Parse cells
	for i, xmlCell := range xmlVob.Cells {
		cell := p.putCellXML(&xmlCell, i)
		vob.AddCell(cell)
	}

	// Create cells from chapter times if no explicit cells
	if len(vob.Cells) == 0 && len(chapterTimes) > 0 {
		for _, ct := range chapterTimes {
			cell := model.NewCell(ct, 0)
			cell.Chapter = true
			cell.Program = true
			vob.AddCell(cell)
		}
		// Set end times
		for i := range vob.Cells {
			if i+1 < len(chapterTimes) {
				vob.Cells[i].End = chapterTimes[i+1]
			} else if vob.RecordingTime > 0 {
				vob.Cells[i].End = vob.RecordingTime
			}
		}
	}

	// Parse menu
	if xmlVob.Menu != nil {
		menu := model.NewMenu()
		if err := p.putMenuXML(xmlVob.Menu, menu); err != nil {
			return fmt.Errorf("parsing menu: %w", err)
		}
		vob.MenuRef = menu
	}

	// Parse slideshow
	if xmlVob.Slideshow != nil {
		slideshow := p.putSlideshowXML(xmlVob.Slideshow)
		vob.SlideshowRef = slideshow
	}

	return nil
}

// parseChapters parses a chapters string like "0:01:00.0,0:05:30.0" into millisecond timestamps.
func (p *Parser) parseChapters(s string) []int64 {
	if s == "" {
		return nil
	}
	var times []int64
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if t := parseTime(part); t > 0 {
			times = append(times, t)
		}
	}
	return times
}

// putCellXML parses a cell element.
func (p *Parser) putCellXML(xmlCell *xmlCell, index int) *model.Cell {
	cell := &model.Cell{}

	if xmlCell.Start != "" {
		cell.Start = parseTime(xmlCell.Start)
	}
	if xmlCell.End != "" {
		cell.End = parseTime(xmlCell.End)
	}
	if xmlCell.Chapter != "" {
		cell.Chapter = parseBool(xmlCell.Chapter)
	}
	if xmlCell.Program != "" {
		cell.Program = parseBool(xmlCell.Program)
	}
	if xmlCell.Pause == "inf" {
		cell.PauseDuration = -1
	} else if xmlCell.Pause != "" {
		cell.PauseDuration = parseTime(xmlCell.Pause)
	}

	cell.VMCommand = strings.TrimSpace(xmlCell.Command)

	return cell
}

// putTextSubXML parses a textsub element.
func (p *Parser) putTextSubXML(xml *xmlTextSub) *model.TextSub {
	sub := model.NewTextSub(xml.Filename)

	if xml.CharacterSet != "" {
		sub.CharacterSet = xml.CharacterSet
	}
	if xml.FontFamily != "" {
		sub.FontFamily = xml.FontFamily
	}
	if xml.FontStyle != "" {
		sub.FontStyle = xml.FontStyle
	}
	if xml.FontSize != "" {
		sub.FontSize = parseFloat(xml.FontSize)
	}
	if xml.FillColour != "" {
		sub.FillColour = xml.FillColour
	}
	if xml.OutlineColour != "" {
		sub.OutlineColour = xml.OutlineColour
	}
	if xml.OutlineThickness != "" {
		sub.OutlineThickness = int(parseFloat(xml.OutlineThickness))
	}
	if xml.ShadowColour != "" {
		sub.ShadowColour = xml.ShadowColour
	}
	if xml.ShadowOffset != "" {
		// Parse "2,2" format
		parts := strings.Split(xml.ShadowOffset, ",")
		if len(parts) >= 1 {
			sub.ShadowDepth = int(parseFloat(parts[0]))
		}
	}
	if xml.HAlignment != "" {
		switch strings.ToLower(xml.HAlignment) {
		case "left":
			sub.Alignment = 0
		case "center":
			sub.Alignment = 1
		case "right":
			sub.Alignment = 2
		}
	}
	if xml.LeftMargin != "" {
		sub.MarginLeft = parseInt(xml.LeftMargin)
	}
	if xml.RightMargin != "" {
		sub.MarginRight = parseInt(xml.RightMargin)
	}
	if xml.TopMargin != "" {
		sub.MarginTop = parseInt(xml.TopMargin)
	}
	if xml.BottomMargin != "" {
		sub.MarginBottom = parseInt(xml.BottomMargin)
	}
	if xml.SubtitleFPS != "" {
		sub.FPS = parseFloat(xml.SubtitleFPS)
	}

	return sub
}

// putMenuXML parses a menu element.
func (p *Parser) putMenuXML(xmlMenu *xmlMenu, menu *model.Menu) error {
	if xmlMenu.VideoFormat != "" {
		menu.VideoFormat = parseVideoFormat(xmlMenu.VideoFormat)
	}
	if xmlMenu.AspectRatio != "" {
		menu.AspectRatio = parseAspectRatio(xmlMenu.AspectRatio)
	}
	if xmlMenu.StartTime != "" {
		menu.StartTime = parseTime(xmlMenu.StartTime)
	}
	if xmlMenu.EndTime != "" {
		menu.EndTime = parseTime(xmlMenu.EndTime)
	}
	// rememberLastButton is handled at the DVD level

	// Parse SVG
	if xmlMenu.SVG != nil {
		menu.Width = xmlMenu.SVG.Width
		menu.Height = xmlMenu.SVG.Height
		// Store raw SVG content for later rendering
		// We don't parse it into structured data here;
		// the SVG rendering layer will handle that.
	}

	// Parse buttons
	for _, xmlBtn := range xmlMenu.Buttons {
		obj := p.putButtonXML(&xmlBtn)
		menu.AddObject(obj)
	}

	// Parse objects
	for _, xmlObj := range xmlMenu.Objects {
		obj := p.putObjectXML(&xmlObj)
		menu.AddObject(obj)
	}

	return nil
}

// putButtonXML parses a button element into a MenuObject.
func (p *Parser) putButtonXML(xmlBtn *xmlButton) *model.MenuObject {
	obj := &model.MenuObject{
		Type: model.MotBUTTON,
		ID:   xmlBtn.ID,
	}

	if xmlBtn.KeepAspectRatio != "" {
		// Store in a temporary field or just note it
		_ = parseBool(xmlBtn.KeepAspectRatio)
	}
	if xmlBtn.DisplayVideoFrame != "" {
		obj.ShowVideoFrame = parseBool(xmlBtn.DisplayVideoFrame)
	}

	// Parse action
	if xmlBtn.Action != nil {
		obj.Action = p.putActionXML(xmlBtn.Action)
	}

	// Parse direction
	if xmlBtn.Direction != nil {
		obj.NavLeft = xmlBtn.Direction.Left
		obj.NavRight = xmlBtn.Direction.Right
		obj.NavUp = xmlBtn.Direction.Up
		obj.NavDown = xmlBtn.Direction.Down
	}

	// Store definition filename
	if xmlBtn.Filename != "" {
		obj.ImageFile = xmlBtn.Filename
	}

	// Parse parameters (colors)
	for _, param := range xmlBtn.Parameters {
		switch param.Name {
		case "circleFill", "fill", "stroke":
			// Parse color values
			if param.Normal != "" && param.Normal != "none" {
				obj.NormalColor = parseColor(param.Normal)
			}
			if param.Highlighted != "" && param.Highlighted != "none" {
				obj.HighlightedColor = parseColor(param.Highlighted)
			}
			if param.Selected != "" && param.Selected != "none" {
				obj.SelectedColor = parseColor(param.Selected)
			}
		}
	}

	return obj
}

// putObjectXML parses an object element into a MenuObject.
func (p *Parser) putObjectXML(xmlObj *xmlObject) *model.MenuObject {
	obj := &model.MenuObject{
		Type: model.MotIMAGE,
		ID:   xmlObj.ID,
	}

	if xmlObj.Filename != "" {
		obj.ImageFile = xmlObj.Filename
	}

	// Parse parameters
	for _, param := range xmlObj.Parameters {
		switch param.Name {
		case "href":
			if param.Normal != "" {
				obj.ImageFile = param.Normal
			}
		}
	}

	return obj
}

// putActionXML parses an action element into a DVDAction.
func (p *Parser) putActionXML(xmlAct *xmlAction) *model.DVDAction {
	action := model.NewDVDAction()

	// Check for structured action (with tsi/pgci attributes)
	if xmlAct.Tsi != "" || xmlAct.Pgci != "" {
		if xmlAct.Tsi != "" {
			action.TargetTitleset = parseInt(xmlAct.Tsi)
		}
		if xmlAct.Pgci != "" {
			action.TargetPgc = parseInt(xmlAct.Pgci)
		}
		if xmlAct.Chapter != "" {
			action.TargetChapter = parseInt(xmlAct.Chapter)
		}
		if xmlAct.PlayAll != "" {
			action.PlayAll = parseBool(xmlAct.PlayAll)
		}
		if xmlAct.PlayAllTitlesets != "" {
			action.PlayAllTitlesets = parseBool(xmlAct.PlayAllTitlesets)
		}
		if xmlAct.Audio != "" {
			action.SelectAudio = true
			action.AudioStreamIndex = parseInt(xmlAct.Audio)
		}
		if xmlAct.Subtitle != "" {
			action.SelectSubtitle = true
			action.SubtitleStreamIndex = parseInt(xmlAct.Subtitle)
		}
		return action
	}

	// Check for custom VM command
	vmCmd := strings.TrimSpace(xmlAct.VMCommand)
	if vmCmd != "" {
		action.VMCommand = vmCmd
	}

	return action
}

// putSlideshowXML parses a slideshow element.
func (p *Parser) putSlideshowXML(xmlSS *xmlSlideshow) *model.Slideshow {
	ss := model.NewSlideshow()

	if xmlSS.VideoFormat != "" {
		ss.VideoFormat = parseVideoFormat(xmlSS.VideoFormat)
	}
	if xmlSS.AspectRatio != "" {
		ss.AspectRatio = parseAspectRatio(xmlSS.AspectRatio)
	}
	if xmlSS.Duration != "" {
		ss.Duration = parseInt64(xmlSS.Duration) * 1000 // seconds to ms
	}
	if xmlSS.Transition != "" {
		ss.TransitionType = xmlSS.Transition
	}

	for _, xmlSlide := range xmlSS.Slides {
		slide := model.NewSlide(xmlSlide.Filename)
		if xmlSlide.Transition != "" {
			slide.Transition = xmlSlide.Transition
		}
		if xmlSlide.Duration != "" {
			slide.Duration = parseInt64(xmlSlide.Duration) * 1000
		}
		ss.AddSlide(slide)
	}

	return ss
}

// parseColor parses a hex color string like "#RRGGBB" to color.RGBA.
func parseColor(s string) color.RGBA {
	if len(s) != 7 || s[0] != '#' {
		return color.RGBA{255, 255, 255, 255}
	}
	r, _ := parseHexByte(s[1:3])
	g, _ := parseHexByte(s[3:5])
	b, _ := parseHexByte(s[5:7])
	return color.RGBA{R: r, G: g, B: b, A: 255}
}
