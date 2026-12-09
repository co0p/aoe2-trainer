package hint

import (
	"bytes"
	"image"
	"image/png"

	"github.com/co0p/aoe2-trainer/resources"
)

// stepIconFiles maps the icon names used in build orders to the Definitive
// Edition icons embedded from resources/icons. Wood and Gold have no entry:
// the resource strip already labels those.
var stepIconFiles = map[string]string{
	"Archer":          "icons/objects/4.png",
	"Archery Range":   "icons/objects/10.png",
	"Barracks":        "icons/objects/12.png",
	"Blacksmith":      "icons/objects/18.png",
	"Bloodlines":      "icons/technologies/435.png",
	"Boar":            "icons/objects/48.png",
	"Castle Age":      "icons/technologies/102.png",
	"Deer":            "icons/objects/65.png",
	"Double-Bit Axe":  "icons/technologies/202.png",
	"Farm":            "icons/objects/50.png",
	"Feudal Age":      "icons/technologies/101.png",
	"Fletching":       "icons/technologies/199.png",
	"Horse Collar":    "icons/technologies/14.png",
	"House":           "icons/objects/70.png",
	"Imperial Age":    "icons/technologies/103.png",
	"Loom":            "icons/technologies/22.png",
	"Lumber Camp":     "icons/objects/562.png",
	"Man-at-Arms":     "icons/objects/75.png",
	"Militia":         "icons/objects/74.png",
	"Mill on berries": "icons/objects/68.png",
	"Mining Camp":     "icons/objects/584.png",
	"Palisade Wall":   "icons/objects/72.png",
	"Scout Cavalry":   "icons/objects/448.png",
	"Sheep":           "icons/objects/594.png",
	"Spearman":        "icons/objects/93.png",
	"Villager":        "icons/objects/83.png",
}

var stepIcons map[string]image.Image

func init() {
	stepIcons = make(map[string]image.Image, len(stepIconFiles))
	for name, file := range stepIconFiles {
		data, err := resources.Icons.ReadFile(file)
		if err != nil {
			panic("hint: read icon " + name + ": " + err.Error())
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			panic("hint: decode icon " + name + ": " + err.Error())
		}
		stepIcons[name] = img
	}
}

// stepIconImage returns the icon for an action name, if one is embedded.
func stepIconImage(name string) (image.Image, bool) {
	img, ok := stepIcons[name]
	return img, ok
}
