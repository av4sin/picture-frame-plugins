package plugins

import "github.com/MateEke/picture-frame/internal/config"

func init() {
	MustRegister(Definition{
		Descriptor: Descriptor{
			ID:          IDHistory,
			Name:        "Temperature history",
			Category:    "Charts",
			Description: "Compare sensor and internet temperature and humidity in separate or combined admin charts, with an optional temperature chart on the frame.",
		},
		Settings: func(cfg config.Config) PluginDTO {
			return PluginDTO{
				RetentionDays: cfg.Plugins.History.RetentionDays,
				ShowOnFrame:   boolPointer(cfg.Plugins.History.ShowOnFrame),
			}
		},
		Update: updateHistorySettings,
	})
}

func updateHistorySettings(c *config.Config, input PluginSettingsDTO) error {
	if input.RetentionDays != 0 {
		c.Plugins.History.RetentionDays = input.RetentionDays
	}
	if input.ShowOnFrame != nil {
		c.Plugins.History.ShowOnFrame = *input.ShowOnFrame
	}
	return nil
}

func boolPointer(value bool) *bool { return &value }
