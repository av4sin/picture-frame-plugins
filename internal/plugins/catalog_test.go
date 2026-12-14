package plugins

import (
	"testing"

	"github.com/MateEke/picture-frame/internal/config"
)

func TestDefinitionsHaveUniqueIDsAndSettingsHooks(t *testing.T) {
	seen := make(map[string]bool)
	for _, definition := range Definitions() {
		id := definition.Descriptor.ID
		if id == "" || seen[id] {
			t.Fatalf("plugin ID must be unique and non-empty, got %q", id)
		}
		seen[id] = true
		if definition.Descriptor.Name == "" || definition.Descriptor.Category == "" ||
			definition.Settings == nil || definition.Update == nil {
			t.Fatalf("plugin %q is missing registry metadata or settings hooks", id)
		}
	}
	if len(seen) == 0 {
		t.Fatal("plugin registry must not be empty")
	}
}

func TestCatalogReadsLifecycleFromGenericModuleState(t *testing.T) {
	cfg := config.PluginsConfig{}
	cfg.SetModule(IDLayout, config.PluginModuleConfig{Installed: true, Enabled: true})
	cfg.SetModule(IDHistory, config.PluginModuleConfig{Installed: true})

	catalog := Catalog(cfg)
	if len(catalog) != len(Definitions()) {
		t.Fatalf("catalog has %d plugins, want %d", len(catalog), len(Definitions()))
	}
	for _, descriptor := range catalog {
		switch descriptor.ID {
		case IDLayout:
			if !descriptor.Installed || !descriptor.Enabled {
				t.Fatalf("layout lifecycle not reflected: %+v", descriptor)
			}
		case IDHistory:
			if !descriptor.Installed || descriptor.Enabled {
				t.Fatalf("history lifecycle not reflected: %+v", descriptor)
			}
		}
	}
}

func TestRegistryAcceptsIndependentExtensionModules(t *testing.T) {
	registry := NewRegistry()
	definition := Definition{
		Descriptor: Descriptor{ID: "example", Name: "Example", Category: "Content"},
		Settings: func(cfg config.Config) PluginDTO {
			return PluginDTO{Values: cfg.Plugins.Module("example").Settings}
		},
		Update: func(cfg *config.Config, input PluginSettingsDTO) error {
			module := cfg.Plugins.Module("example")
			module.Settings = input.Values
			cfg.Plugins.SetModule("example", module)
			return nil
		},
	}
	if err := registry.Register(definition); err != nil {
		t.Fatal(err)
	}

	cfg := config.PluginsConfig{}
	cfg.SetModule("example", config.PluginModuleConfig{
		Installed: true,
		Enabled:   true,
		Settings:  map[string]any{"endpoint": "https://example.test/data"},
	})
	catalog := registry.Catalog(cfg)
	if len(catalog) != 1 || catalog[0].ID != "example" || !catalog[0].Enabled {
		t.Fatalf("registered extension missing from catalog: %+v", catalog)
	}
}
