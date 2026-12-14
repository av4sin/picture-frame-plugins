package plugins

import "github.com/MateEke/picture-frame/internal/config"

type PluginDTO struct {
	Descriptor
	Position      string                     `json:"position,omitempty"`
	Items         *config.LayoutItemsConfig  `json:"items,omitempty"`
	Styles        *config.LayoutVisualStyles `json:"styles,omitempty"`
	URL           string                     `json:"url,omitempty"`
	JSONPath      string                     `json:"json_path,omitempty"`
	Refresh       string                     `json:"refresh,omitempty"`
	FontFamily    string                     `json:"font_family,omitempty"`
	Color         string                     `json:"color,omitempty"`
	FontSize      float64                    `json:"font_size,omitempty"`
	QuotePosition *config.ElementPosition    `json:"quote_position,omitempty"`
	RetentionDays int                        `json:"retention_days,omitempty"`
	ShowOnFrame   *bool                      `json:"show_on_frame,omitempty"`
	Tone          string                     `json:"tone,omitempty"`
	Shadow        string                     `json:"shadow,omitempty"`
	Values        map[string]any             `json:"values,omitempty"`
}

type PluginSettingsDTO struct {
	Position      string                     `json:"position,omitempty" enum:"bottom,top,left,custom,cinematic,gallery,minimal"`
	Items         *config.LayoutItemsConfig  `json:"items,omitempty"`
	Styles        *config.LayoutVisualStyles `json:"styles,omitempty"`
	URL           string                     `json:"url,omitempty"`
	JSONPath      string                     `json:"json_path,omitempty"`
	Refresh       string                     `json:"refresh,omitempty"`
	FontFamily    string                     `json:"font_family,omitempty" enum:"sans,serif,monospace,google-sans,schibsted,rounded,classic,condensed"`
	Color         string                     `json:"color,omitempty" pattern:"^#[0-9a-fA-F]{6}$"`
	FontSize      *float64                   `json:"font_size,omitempty" minimum:"0.75" maximum:"4"`
	QuotePosition *config.ElementPosition    `json:"quote_position,omitempty"`
	RetentionDays int                        `json:"retention_days,omitempty" minimum:"1" maximum:"30"`
	ShowOnFrame   *bool                      `json:"show_on_frame,omitempty"`
	Tone          string                     `json:"tone,omitempty" enum:"none,dark,light,warm,cool"`
	Shadow        string                     `json:"shadow,omitempty" enum:"none,soft,strong"`
	Values        map[string]any             `json:"values,omitempty"`
}
