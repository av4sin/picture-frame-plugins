package plugins

import (
	"github.com/MateEke/picture-frame/internal/config"
)

func init() {
	MustRegister(Definition{
		Descriptor: Descriptor{
			ID:          IDLayout,
			Name:        "Display layout",
			Category:    "Design",
			Description: "Choose where the clock and readings appear on the frame.",
		},
		Settings: func(cfg config.Config) PluginDTO {
			return PluginDTO{
				Position: cfg.Plugins.Layout.Position,
				Items:    &cfg.Plugins.Layout.Items,
				Styles:   &cfg.Plugins.Layout.Styles,
			}
		},
		Update: updateLayoutSettings,
	})
}

func updateLayoutSettings(c *config.Config, input PluginSettingsDTO) error {
	if input.Position != "" {
		c.Plugins.Layout.Position = input.Position
	}
	if input.Items != nil {
		c.Plugins.Layout.Items = *input.Items
	}
	if input.Styles != nil {
		c.Plugins.Layout.Styles = *input.Styles
	}
	return nil
}
