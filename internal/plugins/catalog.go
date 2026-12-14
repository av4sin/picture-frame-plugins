package plugins

import (
	"fmt"
	"sort"
	"sync"

	"github.com/MateEke/picture-frame/internal/config"
	"github.com/danielgtaylor/huma/v2"
)

const (
	IDLayout  = config.PluginLayoutID
	IDQuote   = config.PluginQuoteID
	IDHistory = config.PluginHistoryID
)

type Descriptor struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Installed   bool   `json:"installed"`
	Enabled     bool   `json:"enabled"`
}

type Definition struct {
	Descriptor     Descriptor
	Settings       func(config.Config) PluginDTO
	Update         func(*config.Config, PluginSettingsDTO) error
	RegisterRoutes func(huma.API)
}

type Registry struct {
	mu          sync.RWMutex
	definitions map[string]Definition
}

func NewRegistry() *Registry {
	return &Registry{definitions: make(map[string]Definition)}
}

func (r *Registry) Register(definition Definition) error {
	if definition.Descriptor.ID == "" {
		return fmt.Errorf("plugin definition must have an ID")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.definitions[definition.Descriptor.ID]; exists {
		return fmt.Errorf("plugin %q is already registered", definition.Descriptor.ID)
	}
	r.definitions[definition.Descriptor.ID] = definition
	return nil
}

func (r *Registry) MustRegister(definition Definition) {
	if err := r.Register(definition); err != nil {
		panic(err)
	}
}

func (r *Registry) Definitions() []Definition {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Definition, 0, len(r.definitions))
	for _, definition := range r.definitions {
		out = append(out, definition)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Descriptor.ID < out[j].Descriptor.ID
	})
	return out
}

func (r *Registry) Find(id string) (Definition, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	definition, ok := r.definitions[id]
	return definition, ok
}

func (r *Registry) Catalog(cfg config.PluginsConfig) []Descriptor {
	definitions := r.Definitions()
	out := make([]Descriptor, 0, len(definitions))
	for _, definition := range definitions {
		descriptor := definition.Descriptor
		module := cfg.Module(descriptor.ID)
		descriptor.Installed = module.Installed
		descriptor.Enabled = module.Enabled
		out = append(out, descriptor)
	}
	return out
}

var defaultRegistry = NewRegistry()

func Register(definition Definition) error {
	return defaultRegistry.Register(definition)
}

func DefaultRegistry() *Registry {
	return defaultRegistry
}

func MustRegister(definition Definition) {
	defaultRegistry.MustRegister(definition)
}

func Definitions() []Definition {
	return defaultRegistry.Definitions()
}

func Find(id string) (Definition, bool) {
	return defaultRegistry.Find(id)
}

func Catalog(cfg config.PluginsConfig) []Descriptor {
	return defaultRegistry.Catalog(cfg)
}
