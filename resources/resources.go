// Package resources embeds the assets the trainer ships with: step and king
// icons, and the XS telemetry script. Build orders stay on disk in this folder.
package resources

import "embed"

const (
	// KingPortrait is the portrait shown in the king badge of the hint.
	KingPortrait = "icons/king-east-asian.png"
	// TelemetryScript is the XS script the installer copies into the game.
	TelemetryScript = "xs/xsdata.xs"
)

// StepIcons maps the icon names used in build orders to files in Files. Wood,
// Food, Gold, and Stone have no entry: the resource strip already labels those.
var StepIcons = map[string]string{
	"Archer":          "icons/objects/4.png",
	"Archery Range":   "icons/objects/10.png",
	"Barracks":        "icons/objects/12.png",
	"Battering Ram":   "icons/objects/35.png",
	"Blacksmith":      "icons/objects/18.png",
	"Bloodlines":      "icons/technologies/435.png",
	"Boar":            "icons/objects/48.png",
	"Bodkin Arrow":    "icons/technologies/200.png",
	"Bow Saw":         "icons/technologies/203.png",
	"Castle":          "icons/objects/82.png",
	"Castle Age":      "icons/technologies/102.png",
	"Cavalry Archer":  "icons/objects/39.png",
	"Crossbowman":     "icons/objects/24.png",
	"Deer":            "icons/objects/65.png",
	"Double-Bit Axe":  "icons/technologies/202.png",
	"Farm":            "icons/objects/50.png",
	"Feudal Age":      "icons/technologies/101.png",
	"Fishing":         "icons/objects/13.png",
	"Fletching":       "icons/technologies/199.png",
	"Hand Cannoneer":  "icons/objects/5.png",
	"Horse Collar":    "icons/technologies/14.png",
	"House":           "icons/objects/70.png",
	"Imperial Age":    "icons/technologies/103.png",
	"Knight":          "icons/objects/38.png",
	"Loom":            "icons/technologies/22.png",
	"Lumber Camp":     "icons/objects/562.png",
	"Man-at-Arms":     "icons/objects/75.png",
	"Market":          "icons/objects/84.png",
	"Militia":         "icons/objects/74.png",
	"Mill":            "icons/objects/68.png",
	"Mill on berries": "icons/objects/68.png",
	"Mining Camp":     "icons/objects/584.png",
	"Monastery":       "icons/objects/30.png",
	"Monk":            "icons/objects/125.png",
	"Organ Gun":       "icons/objects/1001.png",
	"Palisade Wall":   "icons/objects/72.png",
	"Scorpion":        "icons/objects/279.png",
	"Scout Cavalry":   "icons/objects/448.png",
	"Sheep":           "icons/objects/594.png",
	"Siege Workshop":  "icons/objects/49.png",
	"Skirmisher":      "icons/objects/7.png",
	"Spearman":        "icons/objects/93.png",
	"Stable":          "icons/objects/86.png",
	"Town Center":     "icons/objects/71.png",
	"Villager":        "icons/objects/83.png",
	"Watch Tower":     "icons/objects/79.png",
	"Wheelbarrow":     "icons/technologies/213.png",
	"town_center":     "icons/objects/71.png",
}

// Files holds the embedded assets. Paths are slash-separated, such as
// "icons/king-east-asian.png" or "xs/xsdata.xs".
//
//go:embed icons xs sounds *.json
var Files embed.FS
