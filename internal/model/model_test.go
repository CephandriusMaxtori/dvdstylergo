package model

import (
	"testing"
)

func TestVideoFormat(t *testing.T) {
	tests := []struct {
		format VideoFormat
		width  int
		height int
		fps    float64
		isPAL  bool
		isNTSC bool
	}{
		{VfPAL, 720, 576, 25.0, true, false},
		{VfNTSC, 720, 480, 30000.0 / 1001.0, false, true},
		{VfPAL_CROPPED, 720, 576, 25.0, true, false},
		{VfNTSC_CROPPED, 720, 480, 30000.0 / 1001.0, false, true},
		{VfPAL_HALF_DVD, 352, 576, 25.0, true, false},
		{VfNTSC_HALF_DVD, 352, 480, 30000.0 / 1001.0, false, true},
		{VfPAL_FULL_HD, 1920, 1080, 25.0, true, false},
		{VfNTSC_FULL_HD, 1920, 1080, 30000.0 / 1001.0, false, true},
		{VfNONE, 0, 0, 0, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.format.String(), func(t *testing.T) {
			if got := tt.format.Width(); got != tt.width {
				t.Errorf("Width() = %d, want %d", got, tt.width)
			}
			if got := tt.format.Height(); got != tt.height {
				t.Errorf("Height() = %d, want %d", got, tt.height)
			}
			if got := tt.format.FPS(); got != tt.fps {
				t.Errorf("FPS() = %f, want %f", got, tt.fps)
			}
			if got := tt.format.IsPAL(); got != tt.isPAL {
				t.Errorf("IsPAL() = %v, want %v", got, tt.isPAL)
			}
			if got := tt.format.IsNTSC(); got != tt.isNTSC {
				t.Errorf("IsNTSC() = %v, want %v", got, tt.isNTSC)
			}
		})
	}
}

func TestDiscCapacity(t *testing.T) {
	tests := []struct {
		capacity DiscCapacity
		kb       int64
	}{
		{DcCD, 700 * 1024},
		{DcDVD1, 1400 * 1024},
		{DcDVD2, 2800 * 1024},
		{DcDVD5, 4700 * 1024},
		{DcDVD9, 8500 * 1024},
		{DcUNLIMITED, 0},
	}

	for _, tt := range tests {
		t.Run(tt.capacity.String(), func(t *testing.T) {
			if got := tt.capacity.CapacityKB(); got != tt.kb {
				t.Errorf("CapacityKB() = %d, want %d", got, tt.kb)
			}
		})
	}
}

func TestMakeId(t *testing.T) {
	tests := []struct {
		tsi    int
		pgci   int
		vobi   int
		menu   bool
		id     int
	}{
		{0, 0, 0, true, MakeId(0, 0, 0, true)},
		{0, 0, 0, false, MakeId(0, 0, 0, false)},
		{1, 2, 3, true, MakeId(1, 2, 3, true)},
		{1, 2, 3, false, MakeId(1, 2, 3, false)},
	}

	for _, tt := range tests {
		id := MakeId(tt.tsi, tt.pgci, tt.vobi, tt.menu)
		if id != tt.id {
			t.Errorf("MakeId(%d, %d, %d, %v) = %d, want %d", tt.tsi, tt.pgci, tt.vobi, tt.menu, id, tt.id)
		}
		if got := GetTsi(id); got != tt.tsi {
			t.Errorf("GetTsi(%d) = %d, want %d", id, got, tt.tsi)
		}
		if got := GetPgci(id); got != tt.pgci {
			t.Errorf("GetPgci(%d) = %d, want %d", id, got, tt.pgci)
		}
		if got := GetVobi(id); got != tt.vobi {
			t.Errorf("GetVobi(%d) = %d, want %d", id, got, tt.vobi)
		}
		if got := IsMenuId(id); got != tt.menu {
			t.Errorf("IsMenuId(%d) = %v, want %v", id, got, tt.menu)
		}
	}
}

func TestNewDVD(t *testing.T) {
	dvd := NewDVD()

	if dvd.Label != "DVD" {
		t.Errorf("NewDVD().Label = %q, want %q", dvd.Label, "DVD")
	}
	if dvd.DvdResolution != DvdSD {
		t.Errorf("NewDVD().DvdResolution = %v, want %v", dvd.DvdResolution, DvdSD)
	}
	if dvd.Capacity != DcDVD5 {
		t.Errorf("NewDVD().Capacity = %v, want %v", dvd.Capacity, DcDVD5)
	}
	if dvd.VideoFormat != VfPAL {
		t.Errorf("NewDVD().VideoFormat = %v, want %v", dvd.VideoFormat, VfPAL)
	}
	if dvd.AudioFormat != AfMP2 {
		t.Errorf("NewDVD().AudioFormat = %v, want %v", dvd.AudioFormat, AfMP2)
	}
	if dvd.AspectRatio != Ar16_9 {
		t.Errorf("NewDVD().AspectRatio = %v, want %v", dvd.AspectRatio, Ar16_9)
	}
	if dvd.TitlesetCount() != 0 {
		t.Errorf("NewDVD().TitlesetCount() = %d, want 0", dvd.TitlesetCount())
	}
}

func TestDVDAddTitleset(t *testing.T) {
	dvd := NewDVD()

	tsi := dvd.AddTitleset()
	if tsi != 0 {
		t.Errorf("AddTitleset() = %d, want 0", tsi)
	}
	if dvd.TitlesetCount() != 1 {
		t.Errorf("TitlesetCount() = %d, want 1", dvd.TitlesetCount())
	}

	tsi2 := dvd.AddTitleset()
	if tsi2 != 1 {
		t.Errorf("AddTitleset() = %d, want 1", tsi2)
	}
	if dvd.TitlesetCount() != 2 {
		t.Errorf("TitlesetCount() = %d, want 2", dvd.TitlesetCount())
	}
}

func TestDVDAddMenu(t *testing.T) {
	dvd := NewDVD()

	// Add VMGM menu
	pgci := dvd.AddMenu(-1)
	if pgci != 0 {
		t.Errorf("AddMenu(-1) = %d, want 0", pgci)
	}
	if dvd.Vmgm.PgcCount() != 1 {
		t.Errorf("Vmgm.PgcCount() = %d, want 1", dvd.Vmgm.PgcCount())
	}

	// Add titleset menu
	tsi := dvd.AddTitleset()
	pgci2 := dvd.AddMenu(tsi)
	if pgci2 != 0 {
		t.Errorf("AddMenu(%d) = %d, want 0", tsi, pgci2)
	}
	ts := dvd.GetTitleset(tsi)
	if ts.MenuCount() != 1 {
		t.Errorf("MenuCount() = %d, want 1", ts.MenuCount())
	}
}

func TestNewTitleset(t *testing.T) {
	ts := NewTitleset(0)

	if ts.Index != 0 {
		t.Errorf("NewTitleset(0).Index = %d, want 0", ts.Index)
	}
	if ts.MenuCount() != 0 {
		t.Errorf("MenuCount() = %d, want 0", ts.MenuCount())
	}
	if ts.TitleCount() != 0 {
		t.Errorf("TitleCount() = %d, want 0", ts.TitleCount())
	}
}

func TestTitlesetAddMenu(t *testing.T) {
	ts := NewTitleset(0)
	menu := NewMenuPgc()
	ts.AddMenu(menu)

	if ts.MenuCount() != 1 {
		t.Errorf("MenuCount() = %d, want 1", ts.MenuCount())
	}
	if !ts.GetMenu(0).IsMenu {
		t.Error("GetMenu(0).IsMenu = false, want true")
	}
}

func TestTitlesetAddTitle(t *testing.T) {
	ts := NewTitleset(0)
	title := NewTitlePgc()
	ts.AddTitle(title)

	if ts.TitleCount() != 1 {
		t.Errorf("TitleCount() = %d, want 1", ts.TitleCount())
	}
	if ts.GetTitle(0).IsMenu {
		t.Error("GetTitle(0).IsMenu = true, want false")
	}
}

func TestNewPgc(t *testing.T) {
	pgc := NewPgc()

	if pgc.VobCount() != 0 {
		t.Errorf("VobCount() = %d, want 0", pgc.VobCount())
	}
	if pgc.IsMenu {
		t.Error("IsMenu = true, want false")
	}
}

func TestPgcAddVob(t *testing.T) {
	pgc := NewPgc()
	vob := NewVob("test.mpg")
	pgc.AddVob(vob)

	if pgc.VobCount() != 1 {
		t.Errorf("VobCount() = %d, want 1", pgc.VobCount())
	}
}

func TestNewVob(t *testing.T) {
	vob := NewVob("test.mpg")

	if vob.Filename != "test.mpg" {
		t.Errorf("Filename = %q, want %q", vob.Filename, "test.mpg")
	}
	if !vob.KeepAspectRatio {
		t.Error("KeepAspectRatio = false, want true")
	}
	if vob.IsMenu() {
		t.Error("IsMenu() = true, want false")
	}
	if vob.IsSlideshow() {
		t.Error("IsSlideshow() = true, want false")
	}
	if !vob.IsVideo() {
		t.Error("IsVideo() = false, want true")
	}
}

func TestNewMenuVob(t *testing.T) {
	menu := NewMenu()
	vob := NewMenuVob(menu)

	if vob.MenuRef != menu {
		t.Error("MenuRef != menu")
	}
	if !vob.IsMenu() {
		t.Error("IsMenu() = false, want true")
	}
	if vob.IsVideo() {
		t.Error("IsVideo() = true, want false")
	}
}

func TestVobAddCell(t *testing.T) {
	vob := NewVob("test.mpg")
	cell := NewCell(0, 120000)
	vob.AddCell(cell)

	if vob.CellCount() != 1 {
		t.Errorf("CellCount() = %d, want 1", vob.CellCount())
	}
	if vob.GetCell(0) != cell {
		t.Error("GetCell(0) != cell")
	}
}

func TestNewCell(t *testing.T) {
	cell := NewCell(0, 120000)

	if cell.Start != 0 {
		t.Errorf("Start = %d, want 0", cell.Start)
	}
	if cell.End != 120000 {
		t.Errorf("End = %d, want 120000", cell.End)
	}
	if cell.Duration() != 120000 {
		t.Errorf("Duration() = %d, want 120000", cell.Duration())
	}
}

func TestNewStream(t *testing.T) {
	video := NewVideoStream()
	if video.Type != StVIDEO {
		t.Errorf("NewVideoStream().Type = %v, want %v", video.Type, StVIDEO)
	}

	audio := NewAudioStream()
	if audio.Type != StAUDIO {
		t.Errorf("NewAudioStream().Type = %v, want %v", audio.Type, StAUDIO)
	}
	if audio.AudioFormat != AfMP2 {
		t.Errorf("NewAudioStream().AudioFormat = %v, want %v", audio.AudioFormat, AfMP2)
	}

	subtitle := NewSubtitleStream()
	if subtitle.Type != StSUBTITLE {
		t.Errorf("NewSubtitleStream().Type = %v, want %v", subtitle.Type, StSUBTITLE)
	}
}

func TestNewDVDAction(t *testing.T) {
	action := NewDVDAction()

	if action.TargetTitleset != -1 {
		t.Errorf("TargetTitleset = %d, want -1", action.TargetTitleset)
	}
	if !action.IsEmpty() {
		t.Error("IsEmpty() = false, want true (default action is empty)")
	}
}

func TestNewJumpAction(t *testing.T) {
	action := NewJumpAction(1, 2, 3, false)

	if action.TargetTitleset != 1 {
		t.Errorf("TargetTitleset = %d, want 1", action.TargetTitleset)
	}
	if action.TargetPgc != 2 {
		t.Errorf("TargetPgc = %d, want 2", action.TargetPgc)
	}
	if action.TargetChapter != 3 {
		t.Errorf("TargetChapter = %d, want 3", action.TargetChapter)
	}
	if action.IsMenu {
		t.Error("IsMenu = true, want false")
	}
}

func TestNewMenuObject(t *testing.T) {
	image := NewImageObject(10, 20, 100, 50, "test.jpg")
	if image.Type != MotIMAGE {
		t.Errorf("Type = %v, want %v", image.Type, MotIMAGE)
	}
	if image.Bounds.Min.X != 10 || image.Bounds.Min.Y != 20 {
		t.Errorf("Bounds.Min = %v, want (10, 20)", image.Bounds.Min)
	}
	if image.Bounds.Dx() != 100 || image.Bounds.Dy() != 50 {
		t.Errorf("Bounds size = %dx%d, want 100x50", image.Bounds.Dx(), image.Bounds.Dy())
	}

	text := NewTextObject(10, 20, 100, 50, "Hello")
	if text.Type != MotTEXT {
		t.Errorf("Type = %v, want %v", text.Type, MotTEXT)
	}
	if text.Text != "Hello" {
		t.Errorf("Text = %q, want %q", text.Text, "Hello")
	}

	button := NewButtonObject(10, 20, 100, 50, NewDVDAction())
	if button.Type != MotBUTTON {
		t.Errorf("Type = %v, want %v", button.Type, MotBUTTON)
	}
}

func TestNewMenu(t *testing.T) {
	menu := NewMenu()

	if menu.VideoFormat != VfPAL {
		t.Errorf("VideoFormat = %v, want %v", menu.VideoFormat, VfPAL)
	}
	if menu.AspectRatio != Ar16_9 {
		t.Errorf("AspectRatio = %v, want %v", menu.AspectRatio, Ar16_9)
	}
	if menu.Width != 720 {
		t.Errorf("Width = %d, want 720", menu.Width)
	}
	if menu.Height != 576 {
		t.Errorf("Height = %d, want 576", menu.Height)
	}
}

func TestMenuAddObject(t *testing.T) {
	menu := NewMenu()
	obj := NewImageObject(0, 0, 100, 100, "test.jpg")
	menu.AddObject(obj)

	if menu.ObjectCount() != 1 {
		t.Errorf("ObjectCount() = %d, want 1", menu.ObjectCount())
	}
}

func TestNewSlideshow(t *testing.T) {
	ss := NewSlideshow()

	if ss.Duration != 5000 {
		t.Errorf("Duration = %d, want 5000", ss.Duration)
	}
	if ss.TransitionType != "fade" {
		t.Errorf("TransitionType = %q, want %q", ss.TransitionType, "fade")
	}
	if ss.VideoFormat != VfPAL {
		t.Errorf("VideoFormat = %v, want %v", ss.VideoFormat, VfPAL)
	}
}

func TestSlideshowAddSlide(t *testing.T) {
	ss := NewSlideshow()
	slide := NewSlide("test.jpg")
	ss.AddSlide(slide)

	if ss.SlideCount() != 1 {
		t.Errorf("SlideCount() = %d, want 1", ss.SlideCount())
	}
}

func TestClone(t *testing.T) {
	dvd := NewDVD()
	dvd.Label = "Test DVD"
	tsi := dvd.AddTitleset()
	ts := dvd.GetTitleset(tsi)
	title := NewTitlePgc()
	vob := NewVob("test.mpg")
	title.AddVob(vob)
	ts.AddTitle(title)

	clone := dvd.Clone()
	clone.Label = "Cloned DVD"

	if dvd.Label != "Test DVD" {
		t.Errorf("Original label changed to %q", dvd.Label)
	}
	if clone.Label != "Cloned DVD" {
		t.Errorf("Clone label = %q, want %q", clone.Label, "Cloned DVD")
	}
}
