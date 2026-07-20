package model

// Titleset represents a set of menus and titles
type Titleset struct {
	// Titleset menus
	Menus []*Pgc

	// Titles (each title is a PGC)
	Titles []*Pgc

	// Index of this titleset
	Index int
}

// NewTitleset creates a new titleset
func NewTitleset(index int) *Titleset {
	return &Titleset{
		Menus:  make([]*Pgc, 0),
		Titles: make([]*Pgc, 0),
		Index:  index,
	}
}

// AddMenu adds a menu PGC to the titleset
func (ts *Titleset) AddMenu(menu *Pgc) {
	menu.IsMenu = true
	menu.Index = len(ts.Menus)
	ts.Menus = append(ts.Menus, menu)
}

// GetMenu returns the menu PGC at the given index
func (ts *Titleset) GetMenu(index int) *Pgc {
	if index >= 0 && index < len(ts.Menus) {
		return ts.Menus[index]
	}
	return nil
}

// MenuCount returns the number of menus
func (ts *Titleset) MenuCount() int {
	return len(ts.Menus)
}

// AddTitle adds a title PGC to the titleset
func (ts *Titleset) AddTitle(title *Pgc) {
	title.IsMenu = false
	title.Index = len(ts.Titles)
	ts.Titles = append(ts.Titles, title)
}

// GetTitle returns the title PGC at the given index
func (ts *Titleset) GetTitle(index int) *Pgc {
	if index >= 0 && index < len(ts.Titles) {
		return ts.Titles[index]
	}
	return nil
}

// TitleCount returns the number of titles
func (ts *Titleset) TitleCount() int {
	return len(ts.Titles)
}

// GetFirstMenu returns the first menu PGC (if any)
func (ts *Titleset) GetFirstMenu() *Pgc {
	if len(ts.Menus) > 0 {
		return ts.Menus[0]
	}
	return nil
}

// GetRootMenu returns the menu with root entry (if any)
func (ts *Titleset) GetRootMenu() *Pgc {
	for _, menu := range ts.Menus {
		if _, ok := menu.GetEntry(ENTRY_ROOT); ok {
			return menu
		}
	}
	// If no root entry, return first menu
	return ts.GetFirstMenu()
}

// Clone creates a copy of the titleset
func (ts *Titleset) Clone() *Titleset {
	newTS := *ts
	newTS.Menus = make([]*Pgc, len(ts.Menus))
	for i, menu := range ts.Menus {
		newTS.Menus[i] = menu.Clone()
	}
	newTS.Titles = make([]*Pgc, len(ts.Titles))
	for i, title := range ts.Titles {
		newTS.Titles[i] = title.Clone()
	}
	return &newTS
}
