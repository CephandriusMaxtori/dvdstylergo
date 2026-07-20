package main

import (
	"fmt"
	"os"

	"github.com/dvdstyler/dvdstyler-go/internal/model"
)

func main() {
	// Create a new DVD project
	dvd := model.NewDVD()
	dvd.Label = "My DVD"
	dvd.VideoFormat = model.VfPAL
	dvd.AudioFormat = model.AfMP2
	dvd.AspectRatio = model.Ar16_9

	// Add a titleset
	tsi := dvd.AddTitleset()
	ts := dvd.GetTitleset(tsi)

	// Create a title PGC with a video VOB
	titlePgc := model.NewTitlePgc()
	vob := model.NewVob("/path/to/video.mpg")
	vob.AddCell(model.NewCell(0, 120000)) // 2 minutes
	titlePgc.AddVob(vob)
	ts.AddTitle(titlePgc)

	// Create a menu
	menu := model.NewTitlesetMenu(tsi, 0)
	addObject := model.NewButtonObject(100, 100, 200, 50, model.NewJumpAction(tsi, 0, 0, false))
	menu.AddObject(addObject)

	// Add menu to titleset
	menuPgc := model.NewMenuPgc()
	menuVob := model.NewMenuVob(menu)
	menuPgc.AddVob(menuVob)
	ts.AddMenu(menuPgc)

	fmt.Println("DVD project created successfully!")
	fmt.Printf("Label: %s\n", dvd.Label)
	fmt.Printf("Video Format: %s\n", dvd.VideoFormat)
	fmt.Printf("Titlesets: %d\n", dvd.TitlesetCount())
	fmt.Printf("Has Menus: %v\n", dvd.HasMenus())

	os.Exit(0)
}
