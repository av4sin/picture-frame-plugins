package plugins

import (
	"fmt"
	"time"

	"github.com/MateEke/picture-frame/internal/config"
)

func init() {
	MustRegister(Definition{
		Descriptor: Descriptor{
			ID:          IDQuote,
			Name:        "Daily quote",
			Category:    "Content",
			Description: "Show a quote fetched from a configurable HTTP(S) JSON or text endpoint.",
		},
		Settings: func(cfg config.Config) PluginDTO {
			quote := cfg.Plugins.Quote
			return PluginDTO{
				URL:           quote.URL,
				JSONPath:      quote.JSONPath,
				Refresh:       quote.Refresh.String(),
				FontFamily:    quote.FontFamily,
				Color:         quote.Color,
				FontSize:      quote.FontSize,
				QuotePosition: &quote.Position,
				Tone:          quote.Tone,
				Shadow:        quote.Shadow,
			}
		},
		Update: updateQuoteSettings,
	})
}

func updateQuoteSettings(c *config.Config, input PluginSettingsDTO) error {
	quote := &c.Plugins.Quote
	if input.URL != "" {
		quote.URL = input.URL
	}
	if input.JSONPath != "" || input.URL != "" {
		quote.JSONPath = input.JSONPath
	}
	if input.Refresh != "" {
		refresh, err := time.ParseDuration(input.Refresh)
		if err != nil {
			return fmt.Errorf("plugins.daily_quote.refresh: %w", err)
		}
		quote.Refresh = config.Duration{Duration: refresh}
	}
	if input.FontFamily != "" {
		quote.FontFamily = input.FontFamily
	}
	if input.Color != "" {
		quote.Color = input.Color
	}
	if input.FontSize != nil {
		quote.FontSize = *input.FontSize
	}
	if input.QuotePosition != nil {
		quote.Position = *input.QuotePosition
	}
	if input.Tone != "" {
		quote.Tone = input.Tone
	}
	if input.Shadow != "" {
		quote.Shadow = input.Shadow
	}
	return nil
}
