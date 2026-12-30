package icons

// Name identifies an icon by its role in the app.
//
// Roles backed by github.com/kubai087/kubai-icons/packages/mygo are
// listed in kubaiSpecs; roles backed by vector-exported Jelly 0.3.0 motion
// tracks are embedded from jelly/*.svg and jelly.json.gz.
type Name string

const (
	// Kubai icons (32 roles) imported directly from kubai-icons/packages/mygo.
	Arrow        Name = "Arrow"        // line.ArrowRight (Outline)
	Broom        Name = "Broom"        // line.BroomSparkles (Outline)
	CacheBroom   Name = "CacheBroom"   // kubai.Broom
	Info         Name = "Info"         // line.BadgeInfo (Fill)
	InfoActive   Name = "InfoActive"   // line.BadgeInfo (Fill)
	Document     Name = "Document"     // line.FileText (Outline)
	ExpandLog    Name = "ExpandLog"    // line.History (Outline)
	Venue        Name = "Venue"        // line.MapPinned (Fill)
	Tour         Name = "Tour"         // line.MusicPlayer (Fill)
	Notes        Name = "Notes"        // line.BadgeInfo (Fill)
	GeneralSale  Name = "GeneralSale"  // line.Ticket (Fill)
	RSS          Name = "RSS"          // line.Radio (Fill)
	Announcement Name = "Announcement" // line.Megaphone (Fill)
	NextShow     Name = "NextShow"     // line.Megaphone (Outline)
	Sync         Name = "Sync"         // line.CloudSync (Fill)

	ToolSynced         Name = "ToolSynced"         // line.CloudCheck (Fill)
	ToolSyncFailed     Name = "ToolSyncFailed"     // line.CloudX (Fill)
	FooterSuspended    Name = "FooterSuspended"    // line.CircleMinus (Fill)
	Suspended          Name = "Suspended"          // line.Ban (Fill)
	Empty              Name = "Empty"              // line.FileX (Fill)
	PurchaseTicket     Name = "PurchaseTicket"     // line.Ticket (Outline)
	StageSync          Name = "StageSync"          // line.Sync (Outline)
	StageOpen          Name = "StageOpen"          // line.SquareArrowUpRight (Outline)
	StageDelete        Name = "StageDelete"        // line.Trash (Outline)
	StageRSS           Name = "StageRSS"           // line.RSS (Outline)
	StageDemo          Name = "StageDemo"          // line.Flask (Outline)
	SettingsGeneral    Name = "SettingsGeneral"    // line.Sliders (Outline)
	SettingsAppearance Name = "SettingsAppearance" // line.SwatchBook (Outline)
	SettingsArtists    Name = "SettingsArtists"    // line.Disc (Outline)
	SettingsData       Name = "SettingsData"       // line.RadioTower (Outline)
	SettingsShortcuts  Name = "SettingsShortcuts"  // line.Command (Outline)
	SettingsCredits    Name = "SettingsCredits"    // line.Flower (Outline)

	// Jelly icons (39 roles) exported as dynamic currentColor vector SVGs.
	Calendar    Name = "Calendar"
	List        Name = "List"
	MapJapan    Name = "MapJapan"
	Live        Name = "Live"
	SourcesNav  Name = "SourcesNav"
	SettingsNav Name = "SettingsNav"

	SidebarLeft Name = "SidebarLeft"
	Previous    Name = "Previous"
	Next        Name = "Next"

	Search      Name = "Search"
	Filter      Name = "Filter"
	More        Name = "More"
	Down        Name = "Down"
	SettingDown Name = "SettingDown"
	Fold        Name = "Fold"

	Checked  Name = "Checked"
	Time     Name = "Time"
	ShowTime Name = "ShowTime"
	Review   Name = "Review"
	Result   Name = "Result"

	Link             Name = "Link"
	Copy             Name = "Copy"
	OpenAnnouncement Name = "OpenAnnouncement"

	UpdateLog    Name = "UpdateLog"
	ZoomIn       Name = "ZoomIn"
	ZoomOut      Name = "ZoomOut"
	Pin          Name = "Pin"
	PinActive    Name = "PinActive"
	View         Name = "View"
	ViewDisabled Name = "ViewDisabled"

	SourceSite Name = "SourceSite"
	API        Name = "API"

	Clear Name = "Clear"

	Synced     Name = "Synced"
	SyncFailed Name = "SyncFailed"
	RowRetry   Name = "RowRetry"
	RowCheck   Name = "RowCheck"
	Filtered   Name = "Filtered"
	Add        Name = "Add"

	ParseError Name = Review
)

// NavName maps a sidebar navigation item ID to its Jelly icon role.
func NavName(id string) Name {
	switch id {
	case "calendar":
		return Calendar
	case "list":
		return List
	case "map":
		return MapJapan
	case "artists":
		return Live
	case "sources":
		return SourcesNav
	case "settings":
		return SettingsNav
	}
	return ""
}
