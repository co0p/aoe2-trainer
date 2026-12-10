package hint

import (
	"bytes"
	"image"
	"image/png"

	"github.com/co0p/aoe2-trainer/resources"
)

var stepIcons map[string]image.Image

func init() {
	stepIcons = make(map[string]image.Image, len(resources.StepIcons))
	for name, file := range resources.StepIcons {
		data, err := resources.Files.ReadFile(file)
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
