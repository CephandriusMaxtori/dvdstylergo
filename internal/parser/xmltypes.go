package parser

import "encoding/xml"

// XML root element
type xmlDVDStyler struct {
	XMLName        xml.Name `xml:"dvdstyler"`
	Format         int      `xml:"format,attr"`
	Name           string   `xml:"name,attr"`
	Template       string   `xml:"template,attr"`
	OutputDir      string   `xml:"outputDir,attr"`
	IsoFile        string   `xml:"isoFile,attr"`
	Resolution     string   `xml:"resolution,attr"`
	Capacity       string   `xml:"capacity,attr"`
	Jumppad        string   `xml:"jumppad,attr"`
	EmptyMenu      string   `xml:"emptyMenu,attr"`
	VideoFormat    string   `xml:"videoFormat,attr"`
	AudioFormat    string   `xml:"audioFormat,attr"`
	AspectRatio    string   `xml:"aspectRatio,attr"`
	VideoBitrate   string   `xml:"videoBitrate,attr"`
	AudioBitrate   string   `xml:"audioBitrate,attr"`
	DefPostCommand string   `xml:"defPostCommand,attr"`

	Colours *xmlColours `xml:"colours"`
	Vmgm    *xmlVmgm    `xml:"vmgm"`
	Titlesets []xmlTitleset `xml:"titleset"`
}

type xmlColours struct {
	Colour0  string `xml:"colour0,attr"`
	Colour1  string `xml:"colour1,attr"`
	Colour2  string `xml:"colour2,attr"`
	Colour3  string `xml:"colour3,attr"`
	Colour4  string `xml:"colour4,attr"`
	Colour5  string `xml:"colour5,attr"`
	Colour6  string `xml:"colour6,attr"`
	Colour7  string `xml:"colour7,attr"`
	Colour8  string `xml:"colour8,attr"`
	Colour9  string `xml:"colour9,attr"`
	Colour10 string `xml:"colour10,attr"`
	Colour11 string `xml:"colour11,attr"`
	Colour12 string `xml:"colour12,attr"`
	Colour13 string `xml:"colour13,attr"`
	Colour14 string `xml:"colour14,attr"`
	Colour15 string `xml:"colour15,attr"`
}

type xmlVmgm struct {
	Menus *xmlMenus `xml:"menus"`
}

type xmlTitleset struct {
	Menus  *xmlMenus  `xml:"menus"`
	Titles *xmlTitles `xml:"titles"`
}

type xmlMenus struct {
	Video      xmlVideo     `xml:"video"`
	Audio      []xmlAudio   `xml:"audio"`
	Subpicture *xmlSubpic   `xml:"subpicture"`
	PGCs       []xmlPgc     `xml:"pgc"`
}

type xmlTitles struct {
	Video      xmlVideo     `xml:"video"`
	Audio      []xmlAudio   `xml:"audio"`
	Subpicture *xmlSubpic   `xml:"subpicture"`
	PGCs       []xmlPgc     `xml:"pgc"`
}

type xmlVideo struct {
	Format     string `xml:"format,attr"`
	Aspect     string `xml:"aspect,attr"`
	Widescreen string `xml:"widescreen,attr"`
	Resolution string `xml:"resolution,attr"`
	Caption    string `xml:"caption,attr"`
}

type xmlAudio struct {
	Lang string `xml:"lang,attr"`
}

type xmlSubpic struct {
	Lang    string          `xml:"lang,attr"`
	Streams []xmlSubpicStr  `xml:"stream"`
}

type xmlSubpicStr struct {
	ID   int    `xml:"id,attr"`
	Mode string `xml:"mode,attr"`
}

type xmlPgc struct {
	Entry   string      `xml:"entry,attr"`
	Palette string      `xml:"palette,attr"`
	Pre     string      `xml:"pre"`
	Post    string      `xml:"post"`
	VOBs    []xmlVob    `xml:"vob"`
}

type xmlVob struct {
	File               string     `xml:"file,attr"`
	Pause              string     `xml:"pause,attr"`
	Chapters           string     `xml:"chapters,attr"`
	StartTime          string     `xml:"startTime,attr"`
	RecordingTime      string     `xml:"recordingTime,attr"`
	DoNotTranscode     string     `xml:"doNotTranscode,attr"`
	FadeIn             string     `xml:"fadeIn,attr"`
	FadeOut            string     `xml:"fadeOut,attr"`
	VideoBeforeFilters string     `xml:"videoBeforeFilters,attr"`
	VideoFilters       string     `xml:"videoFilters,attr"`

	Video     *xmlVobVideo     `xml:"video"`
	Audio     []xmlVobAudio    `xml:"audio"`
	Subtitle  []xmlVobSubtitle `xml:"subtitle"`
	TextSub   *xmlTextSub      `xml:"textsub"`
	Pad       *xmlPadCrop      `xml:"pad"`
	Crop      *xmlPadCrop      `xml:"crop"`
	Cells     []xmlCell        `xml:"cell"`
	Menu      *xmlMenu         `xml:"menu"`
	Slideshow *xmlSlideshow    `xml:"slideshow"`
}

type xmlVobVideo struct {
	Format       string `xml:"format,attr"`
	Interlaced   string `xml:"interlaced,attr"`
	KeepAspect   string `xml:"keepAspect,attr"`
	KeepAspectCrop string `xml:"keepAspectCrop,attr"`
}

type xmlVobAudio struct {
	Format       string `xml:"format,attr"`
	AdjustType   string `xml:"adjustType,attr"`
	Volume       string `xml:"volume,attr"`
	ChannelNumber string `xml:"channelNumber,attr"`
	TsOffset     string `xml:"tsOffset,attr"`
	Filters      string `xml:"filters,attr"`
	// Text content is the external audio filename
	Filename string `xml:",chardata"`
}

type xmlVobSubtitle struct {
	Format string `xml:"format,attr"`
}

type xmlTextSub struct {
	Filename         string `xml:"filename,attr"`
	CharacterSet     string `xml:"characterset,attr"`
	FontFamily       string `xml:"fontFamily,attr"`
	FontStyle        string `xml:"fontStyle,attr"`
	FontSize         string `xml:"fontsize,attr"`
	FillColour       string `xml:"fill-color,attr"`
	OutlineColour    string `xml:"outline-color,attr"`
	OutlineThickness string `xml:"outline-thickness,attr"`
	ShadowColour     string `xml:"shadow-color,attr"`
	ShadowOffset     string `xml:"shadow-offset,attr"`
	HAlignment       string `xml:"horizontal-alignment,attr"`
	VAlignment       string `xml:"vertical-alignment,attr"`
	LeftMargin       string `xml:"left-margin,attr"`
	RightMargin      string `xml:"right-margin,attr"`
	TopMargin        string `xml:"top-margin,attr"`
	BottomMargin     string `xml:"bottom-margin,attr"`
	SubtitleFPS      string `xml:"subtitle-fps,attr"`
	Force            string `xml:"force,attr"`
}

type xmlPadCrop struct {
	Left   int `xml:"left,attr"`
	Right  int `xml:"right,attr"`
	Top    int `xml:"top,attr"`
	Bottom int `xml:"bottom,attr"`
}

type xmlCell struct {
	Start string `xml:"start,attr"`
	End   string `xml:"end,attr"`
	Chapter string `xml:"chapter,attr"`
	Program string `xml:"program,attr"`
	Pause string `xml:"pause,attr"`
	// VM command as text content
	Command string `xml:",chardata"`
}

type xmlMenu struct {
	VideoFormat       string    `xml:"videoFormat,attr"`
	AspectRatio       string    `xml:"aspectRatio,attr"`
	StartTime         string    `xml:"startTime,attr"`
	EndTime           string    `xml:"endTime,attr"`
	RememberLastButton string   `xml:"rememberLastButton,attr"`
	SVG               *xmlSVG   `xml:"svg"`
	Buttons           []xmlButton `xml:"button"`
	Objects           []xmlObject `xml:"object"`
}

type xmlSVG struct {
	Width   int    `xml:"width,attr"`
	Height  int    `xml:"height,attr"`
	Content string `xml:",innerxml"`
}

type xmlButton struct {
	ID                 string          `xml:"id,attr"`
	DefSize            string          `xml:"defSize,attr"`
	AutoExecute        string          `xml:"autoExecute,attr"`
	KeepAspectRatio    string          `xml:"keepAspectRatio,attr"`
	DisplayVideoFrame  string          `xml:"displayVideoFrame,attr"`
	CustomVideoFrame   string          `xml:"customVideoFrame,attr"`
	VobId              string          `xml:"vobId,attr"`
	Action             *xmlAction      `xml:"action"`
	Direction          *xmlDirection   `xml:"direction"`
	Filename           string          `xml:"filename"`
	Parameters         []xmlParameter  `xml:"parameter"`
}

type xmlObject struct {
	ID              string         `xml:"id,attr"`
	DefSize         string         `xml:"defSize,attr"`
	KeepAspectRatio string         `xml:"keepAspectRatio,attr"`
	Filename        string         `xml:"filename"`
	Parameters      []xmlParameter `xml:"parameter"`
}

type xmlAction struct {
	ID       string `xml:"id,attr"`
	Tsi      string `xml:"tsi,attr"`
	Pgci     string `xml:"pgci,attr"`
	Chapter  string `xml:"chapter,attr"`
	PlayAll  string `xml:"playAll,attr"`
	PlayAllTitlesets string `xml:"playAllTitlesets,attr"`
	Audio    string `xml:"audio,attr"`
	Subtitle string `xml:"subtitle,attr"`
	// Custom VM command as text content
	VMCommand string `xml:",chardata"`
}

type xmlDirection struct {
	Left  string `xml:"left,attr"`
	Right string `xml:"right,attr"`
	Up    string `xml:"up,attr"`
	Down  string `xml:"down,attr"`
}

type xmlParameter struct {
	Name       string `xml:"name,attr"`
	Normal     string `xml:"normal,attr"`
	Highlighted string `xml:"highlighted,attr"`
	Selected   string `xml:"selected,attr"`
}

type xmlSlideshow struct {
	VideoFormat string     `xml:"videoFormat,attr"`
	AspectRatio string     `xml:"aspectRatio,attr"`
	Duration    string     `xml:"duration,attr"`
	Transition  string     `xml:"transition,attr"`
	Slides      []xmlSlide `xml:"slide"`
}

type xmlSlide struct {
	Filename   string `xml:"filename,attr"`
	Transition string `xml:"transition,attr"`
	Duration   string `xml:"duration,attr"`
}
