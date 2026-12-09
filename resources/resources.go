// Package resources embeds the image assets used by the trainer.
package resources

import "embed"

// Icons holds the Definitive Edition unit, building, and technology icons.
//
//go:embed icons
var Icons embed.FS
