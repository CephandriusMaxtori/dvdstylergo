package parser

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dvdstyler/dvdstyler-go/internal/model"
)

func TestParseTime(t *testing.T) {
	tests := []struct {
		input string
		want  int64
	}{
		{"00:00:00.0", 0},
		{"00:01:30.0", 90000},
		{"01:00:00.0", 3600000},
		{"00:00:05.500", 5500},
		{"1.5", 1500},
		{"", 0},
		{"inf", 0},
		{"00:00:00.100", 100},
	}
	for _, tt := range tests {
		got := parseTime(tt.input)
		if got != tt.want {
			t.Errorf("parseTime(%q) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestParseInt(t *testing.T) {
	if got := parseInt("42"); got != 42 {
		t.Errorf("parseInt(\"42\") = %d, want 42", got)
	}
	if got := parseInt(""); got != 0 {
		t.Errorf("parseInt(\"\") = %d, want 0", got)
	}
	if got := parseInt("abc"); got != 0 {
		t.Errorf("parseInt(\"abc\") = %d, want 0", got)
	}
}

func TestParseBool(t *testing.T) {
	if !parseBool("1") {
		t.Error("parseBool(\"1\") should be true")
	}
	if !parseBool("true") {
		t.Error("parseBool(\"true\") should be true")
	}
	if !parseBool("True") {
		t.Error("parseBool(\"True\") should be true")
	}
	if parseBool("0") {
		t.Error("parseBool(\"0\") should be false")
	}
	if parseBool("") {
		t.Error("parseBool(\"\") should be false")
	}
}

func TestParseVideoFormat(t *testing.T) {
	if got := parseVideoFormat("2"); got != 2 {
		t.Errorf("parseVideoFormat(\"2\") = %d, want 2 (PAL)", got)
	}
	if got := parseVideoFormat("pal"); got != 2 {
		t.Errorf("parseVideoFormat(\"pal\") = %d, want 2 (PAL)", got)
	}
	if got := parseVideoFormat("ntsc"); got != 3 {
		t.Errorf("parseVideoFormat(\"ntsc\") = %d, want 3 (NTSC)", got)
	}
}

func TestParseAspectRatio(t *testing.T) {
	if got := parseAspectRatio("0"); got != 0 {
		t.Errorf("parseAspectRatio(\"0\") = %d, want 0 (Auto)", got)
	}
	if got := parseAspectRatio("1"); got != 1 {
		t.Errorf("parseAspectRatio(\"1\") = %d, want 1 (4:3)", got)
	}
	if got := parseAspectRatio("2"); got != 2 {
		t.Errorf("parseAspectRatio(\"2\") = %d, want 2 (16:9)", got)
	}
}

func TestParseEntryTypes(t *testing.T) {
	entries := parseEntryTypes("root")
	if len(entries) != 1 || entries[0] != 1 { // ENTRY_ROOT = 1
		t.Errorf("parseEntryTypes(\"root\") = %v, want [ENTRY_ROOT]", entries)
	}

	entries = parseEntryTypes("root,ptt")
	if len(entries) != 2 {
		t.Errorf("parseEntryTypes(\"root,ptt\") length = %d, want 2", len(entries))
	}

	entries = parseEntryTypes("")
	if entries != nil {
		t.Errorf("parseEntryTypes(\"\") = %v, want nil", entries)
	}
}

func TestParseHexByte(t *testing.T) {
	tests := []struct {
		input string
		want  byte
		ok    bool
	}{
		{"00", 0, true},
		{"ff", 255, true},
		{"FF", 255, true},
		{"80", 128, true},
		{"gg", 0, false},
	}
	for _, tt := range tests {
		got, ok := parseHexByte(tt.input)
		if ok != tt.ok || got != tt.want {
			t.Errorf("parseHexByte(%q) = (%d, %v), want (%d, %v)", tt.input, got, ok, tt.want, tt.ok)
		}
	}
}

func TestParseColor(t *testing.T) {
	c := parseColor("#ff0000")
	if c.R != 255 || c.G != 0 || c.B != 0 {
		t.Errorf("parseColor(\"#ff0000\") = %v, want red", c)
	}
	c = parseColor("#00ff00")
	if c.R != 0 || c.G != 255 || c.B != 0 {
		t.Errorf("parseColor(\"#00ff00\") = %v, want green", c)
	}
	c = parseColor("invalid")
	if c.R != 255 || c.G != 255 || c.B != 255 {
		t.Errorf("parseColor(\"invalid\") = %v, want white fallback", c)
	}
}

func TestOpenTemplate(t *testing.T) {
	// Find the template file relative to the project root
	templatePath := filepath.Join("..", "..", "..", "templates", "Basic", "blue.dvdt")
	if _, err := os.Stat(templatePath); os.IsNotExist(err) {
		t.Skip("template file not found, skipping integration test")
	}

	dvd, err := Open(templatePath)
	if err != nil {
		t.Fatalf("Open(%q) error: %v", templatePath, err)
	}

	// Verify basic properties
	if dvd.VideoFormat != 2 { // PAL
		t.Errorf("VideoFormat = %d, want 2 (PAL)", dvd.VideoFormat)
	}
	if dvd.AudioFormat != 3 { // AC3
		t.Errorf("AudioFormat = %d, want 3 (AC3)", dvd.AudioFormat)
	}
	if dvd.AspectRatio != 1 { // 4:3
		t.Errorf("AspectRatio = %d, want 1 (4:3)", dvd.AspectRatio)
	}

	// Verify VMGM
	if dvd.Vmgm == nil {
		t.Fatal("Vmgm is nil")
	}
	if len(dvd.Vmgm.PGCs) != 0 {
		t.Errorf("VMGM PGC count = %d, want 0", len(dvd.Vmgm.PGCs))
	}

	// Verify titlesets
	if len(dvd.Titlesets) != 1 {
		t.Fatalf("Titleset count = %d, want 1", len(dvd.Titlesets))
	}

	ts := dvd.Titlesets[0]
	if len(ts.Menus) != 2 {
		t.Errorf("Titleset menu count = %d, want 2", len(ts.Menus))
	}

	// Check first menu has root entry
	if len(ts.Menus) > 0 {
		menu0 := ts.Menus[0]
		if _, ok := menu0.GetEntry(1); !ok { // ENTRY_ROOT = 1
			t.Error("First menu should have root entry")
		}
		if menu0.VobCount() != 1 {
			t.Errorf("First menu VOB count = %d, want 1", menu0.VobCount())
		}
	}

	// Check second menu has ptt entry
	if len(ts.Menus) > 1 {
		menu1 := ts.Menus[1]
		if _, ok := menu1.GetEntry(3); !ok { // ENTRY_PTT = 3
			t.Error("Second menu should have ptt entry")
		}
	}

	// Check titleset titles (empty in this template)
	if len(ts.Titles) != 0 {
		t.Errorf("Titleset title count = %d, want 0", len(ts.Titles))
	}

	// Check template file is set
	if dvd.TemplateFile == "" {
		t.Error("TemplateFile should be set")
	}
}

func TestOpenMinimalProject(t *testing.T) {
	// Create a minimal project in memory
	xml := `<?xml version="1.0" encoding="utf-8"?>
<dvdstyler format="4" name="Test DVD" videoFormat="2" audioFormat="3" aspectRatio="1">
  <vmgm>
    <menus>
      <video format="pal" aspect="4:3"/>
      <pgc entry="title">
        <pre>jump titleset 1 menu entry root;</pre>
        <vob pause="inf">
          <menu videoFormat="PAL" aspectRatio="1">
            <button id="button01">
              <action tsi="0" pgci="0" chapter="1"/>
              <filename>text-circle-v2.xml</filename>
            </button>
          </menu>
        </vob>
      </pgc>
    </menus>
  </vmgm>
  <titleset>
    <menus>
      <video format="pal" aspect="4:3"/>
      <pgc entry="root,ptt">
        <vob pause="inf">
          <menu videoFormat="PAL" aspectRatio="1">
            <svg width="720" height="540"/>
            <button id="btn1">
              <action pgci="0" playAll="true"/>
              <filename>text-circle-v2.xml</filename>
            </button>
            <button id="btn2">
              <action pgci="1"/>
              <filename>text-circle-v2.xml</filename>
              <direction left="btn1" right="btn3" up="btn1" down="btn3"/>
            </button>
          </menu>
        </vob>
      </pgc>
    </menus>
    <titles>
      <video format="pal" aspect="4:3"/>
      <pgc>
        <vob file="movie.mpeg" chapters="0:01:00.0,0:05:30.0" pause="0" startTime="0" recordingTime="360">
          <video format="1" interlaced="0" keepAspect="1"/>
          <audio format="1" volume="1.0" channelNumber="2"/>
          <subtitle format="1"/>
          <textsub filename="subs.srt" characterset="UTF-8" fontFamily="Arial" fontsize="24"
                    fill-color="#ffffff" outline-color="#000000" outline-thickness="2"
                    horizontal-alignment="center" subtitle-fps="25"/>
          <cell start="00:01:00.0" end="00:05:30.0" chapter="1" program="1"/>
          <cell start="00:05:30.0" chapter="1" pause="inf">
            call last menu;
          </cell>
        </vob>
      </pgc>
    </titles>
  </titleset>
</dvdstyler>`

	// Write to temp file
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.dvds")
	if err := os.WriteFile(tmpFile, []byte(xml), 0644); err != nil {
		t.Fatal(err)
	}

	dvd, err := Open(tmpFile)
	if err != nil {
		t.Fatalf("Open() error: %v", err)
	}

	// Verify DVD properties
	if dvd.Label != "Test DVD" {
		t.Errorf("Label = %q, want %q", dvd.Label, "Test DVD")
	}
	if dvd.VideoFormat != 2 {
		t.Errorf("VideoFormat = %d, want 2 (PAL)", dvd.VideoFormat)
	}
	if dvd.AudioFormat != 3 {
		t.Errorf("AudioFormat = %d, want 3 (AC3)", dvd.AudioFormat)
	}

	// Verify VMGM
	if dvd.Vmgm == nil {
		t.Fatal("Vmgm is nil")
	}
	if len(dvd.Vmgm.PGCs) != 1 {
		t.Fatalf("VMGM PGC count = %d, want 1", len(dvd.Vmgm.PGCs))
	}
	vmgmPgc := dvd.Vmgm.PGCs[0]
	if vmgmPgc.Pre != "jump titleset 1 menu entry root;" {
		t.Errorf("VMGM PGC pre = %q", vmgmPgc.Pre)
	}

	// Verify titleset
	if len(dvd.Titlesets) != 1 {
		t.Fatalf("Titleset count = %d, want 1", len(dvd.Titlesets))
	}
	ts := dvd.Titlesets[0]

	// Verify menu
	if len(ts.Menus) != 1 {
		t.Fatalf("Menu count = %d, want 1", len(ts.Menus))
	}
	menuPgc := ts.Menus[0]
	if _, ok := menuPgc.GetEntry(1); !ok { // ENTRY_ROOT
		t.Error("Menu should have root entry")
	}
	if _, ok := menuPgc.GetEntry(3); !ok { // ENTRY_PTT
		t.Error("Menu should have ptt entry")
	}

	// Verify menu VOB and objects
	if menuPgc.VobCount() != 1 {
		t.Fatalf("Menu VOB count = %d, want 1", menuPgc.VobCount())
	}
	menuVob := menuPgc.GetFirstMenuVob()
	if menuVob == nil {
		t.Fatal("Menu VOB is nil")
	}
	if menuVob.MenuRef == nil {
		t.Fatal("MenuRef is nil")
	}
	if len(menuVob.MenuRef.Objects) != 2 {
		t.Fatalf("Menu object count = %d, want 2", len(menuVob.MenuRef.Objects))
	}

	// Check button
	btn := menuVob.MenuRef.Objects[0]
	if btn.ID != "btn1" {
		t.Errorf("Button ID = %q, want %q", btn.ID, "btn1")
	}
	if btn.Action == nil {
		t.Fatal("Button action is nil")
	}
	if btn.Action.PlayAll != true {
		t.Error("Button should have PlayAll=true")
	}

	// Check button with direction
	btn2 := menuVob.MenuRef.Objects[1]
	if btn2.ID != "btn2" {
		t.Errorf("Button ID = %q, want %q", btn2.ID, "btn2")
	}
	if btn2.NavLeft != "btn1" {
		t.Errorf("NavLeft = %q, want %q", btn2.NavLeft, "btn1")
	}

	// Verify titles
	if len(ts.Titles) != 1 {
		t.Fatalf("Title count = %d, want 1", len(ts.Titles))
	}
	titlePgc := ts.Titles[0]
	if titlePgc.VobCount() != 1 {
		t.Fatalf("Title VOB count = %d, want 1", titlePgc.VobCount())
	}

	// Verify video VOB
	vob := titlePgc.Vobs[0]
	if vob.Filename != "movie.mpeg" {
		t.Errorf("VOB filename = %q, want %q", vob.Filename, "movie.mpeg")
	}
	if vob.StartTime != 0 {
		t.Errorf("VOB StartTime = %d, want 0", vob.StartTime)
	}
	if vob.RecordingTime != 360000 {
		t.Errorf("VOB RecordingTime = %d, want 360000", vob.RecordingTime)
	}

	// Verify streams
	if len(vob.Streams) != 3 { // video + audio + subtitle
		t.Fatalf("Stream count = %d, want 3", len(vob.Streams))
	}

	// Verify text subtitle
	if len(vob.TextSubtitles) != 1 {
		t.Fatalf("TextSub count = %d, want 1", len(vob.TextSubtitles))
	}
	sub := vob.TextSubtitles[0]
	if sub.Filename != "subs.srt" {
		t.Errorf("TextSub filename = %q, want %q", sub.Filename, "subs.srt")
	}
	if sub.FontFamily != "Arial" {
		t.Errorf("TextSub FontFamily = %q, want %q", sub.FontFamily, "Arial")
	}

	// Verify cells
	if len(vob.Cells) != 2 {
		t.Fatalf("Cell count = %d, want 2", len(vob.Cells))
	}
	cell0 := vob.Cells[0]
	if cell0.Start != 60000 {
		t.Errorf("Cell 0 Start = %d, want 60000", cell0.Start)
	}
	if cell0.End != 330000 {
		t.Errorf("Cell 0 End = %d, want 330000", cell0.End)
	}
	if !cell0.Chapter {
		t.Error("Cell 0 should be a chapter")
	}
	if !cell0.Program {
		t.Error("Cell 0 should be a program")
	}

	cell1 := vob.Cells[1]
	if cell1.PauseDuration != -1 {
		t.Errorf("Cell 1 PauseDuration = %d, want -1 (inf)", cell1.PauseDuration)
	}
	if cell1.VMCommand != "call last menu;" {
		t.Errorf("Cell 1 VMCommand = %q, want %q", cell1.VMCommand, "call last menu;")
	}
}

func TestParsePalette(t *testing.T) {
	p := &Parser{}
	pgc := newTestPgc()
	p.parsePalette("00356a,aae3ff,004080", pgc)

	if pgc.Palette[0] != [3]byte{0x00, 0x35, 0x6a} {
		t.Errorf("Palette[0] = %v, want [0 53 106]", pgc.Palette[0])
	}
	if pgc.Palette[1] != [3]byte{0xaa, 0xe3, 0xff} {
		t.Errorf("Palette[1] = %v, want [170 227 255]", pgc.Palette[1])
	}
	if pgc.Palette[2] != [3]byte{0x00, 0x40, 0x80} {
		t.Errorf("Palette[2] = %v, want [0 64 128]", pgc.Palette[2])
	}
}

func newTestPgc() *model.Pgc {
	return model.NewPgc()
}

func TestOpenWithSlideshow(t *testing.T) {
	xml := `<?xml version="1.0" encoding="utf-8"?>
<dvdstyler format="4" name="Slideshow Test" videoFormat="2" audioFormat="3" aspectRatio="0">
  <vmgm/>
  <titleset>
    <titles>
      <video format="pal" aspect="4:3"/>
      <pgc>
        <vob file="slideshow.mpg" pause="0">
          <slideshow videoFormat="PAL" aspectRatio="1" duration="5" transition="fade">
            <slide filename="photo1.jpg" transition="fade"/>
            <slide filename="photo2.jpg" transition="wipeLeftToRight.xml" duration="10"/>
          </slideshow>
        </vob>
      </pgc>
    </titles>
  </titleset>
</dvdstyler>`

	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "slideshow.dvds")
	if err := os.WriteFile(tmpFile, []byte(xml), 0644); err != nil {
		t.Fatal(err)
	}

	dvd, err := Open(tmpFile)
	if err != nil {
		t.Fatalf("Open() error: %v", err)
	}

	if len(dvd.Titlesets) != 1 {
		t.Fatalf("Titleset count = %d, want 1", len(dvd.Titlesets))
	}

	ts := dvd.Titlesets[0]
	if len(ts.Titles) != 1 {
		t.Fatalf("Title count = %d, want 1", len(ts.Titles))
	}

	vob := ts.Titles[0].Vobs[0]
	if vob.SlideshowRef == nil {
		t.Fatal("SlideshowRef is nil")
	}

	ss := vob.SlideshowRef
	if ss.Duration != 5000 {
		t.Errorf("Slideshow Duration = %d, want 5000", ss.Duration)
	}
	if len(ss.Slides) != 2 {
		t.Fatalf("Slide count = %d, want 2", len(ss.Slides))
	}
	if ss.Slides[0].Filename != "photo1.jpg" {
		t.Errorf("Slide 0 filename = %q, want %q", ss.Slides[0].Filename, "photo1.jpg")
	}
	if ss.Slides[1].Duration != 10000 {
		t.Errorf("Slide 1 Duration = %d, want 10000", ss.Slides[1].Duration)
	}
}

func TestParseChapters(t *testing.T) {
	p := &Parser{}
	times := p.parseChapters("0:01:00.0,0:05:30.0,0:10:00.0")
	if len(times) != 3 {
		t.Fatalf("parseChapters() returned %d times, want 3", len(times))
	}
	if times[0] != 60000 {
		t.Errorf("times[0] = %d, want 60000", times[0])
	}
	if times[1] != 330000 {
		t.Errorf("times[1] = %d, want 330000", times[1])
	}
	if times[2] != 600000 {
		t.Errorf("times[2] = %d, want 600000", times[2])
	}
}

func TestParseVideoFormatName(t *testing.T) {
	tests := []struct {
		input string
		want  int // using int for comparison
	}{
		{"pal", 2},
		{"ntsc", 3},
		{"PAL", 2},
		{"NTSC", 3},
		{"", 0},
	}
	for _, tt := range tests {
		got := int(parseVideoFormatName(tt.input))
		if got != tt.want {
			t.Errorf("parseVideoFormatName(%q) = %d, want %d", tt.input, got, tt.want)
		}
	}
}
