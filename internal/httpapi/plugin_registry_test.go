package httpapi

import (
	"testing"

	"github.com/MateEke/picture-frame/internal/plugins"
)

func TestEveryPluginDefinitionHasAPIHandlers(t *testing.T) {
	definitions := plugins.Definitions()
	if len(definitions) == 0 {
		t.Fatal("plugin registry must not be empty")
	}
	for _, definition := range definitions {
		if definition.Settings == nil || definition.Update == nil {
			t.Errorf("plugin %q must register settings and update handlers", definition.Descriptor.ID)
		}
	}
}
