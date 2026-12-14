package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	xhtml "golang.org/x/net/html"

	"github.com/MateEke/picture-frame/internal/config"
	"github.com/MateEke/picture-frame/internal/plugins"
	"github.com/MateEke/picture-frame/internal/state"
)

type PluginDTO = plugins.PluginDTO
type PluginSettingsDTO = plugins.PluginSettingsDTO

type getPluginsOutput struct {
	Body []PluginDTO
}

type pluginActionInput struct {
	PluginID string `path:"pluginID"`
	Action   string `path:"action"`
}

type pluginSettingsInput struct {
	PluginID string `path:"pluginID"`
	Body     PluginSettingsDTO
}

type PluginDesignDTO struct {
	Position      string                    `json:"position" enum:"bottom,top,left,custom,cinematic,gallery,minimal"`
	Items         config.LayoutItemsConfig  `json:"items"`
	Styles        config.LayoutVisualStyles `json:"styles"`
	QuotePosition config.ElementPosition    `json:"quote_position"`
	QuoteStyle    config.ElementVisualStyle `json:"quote_style"`
}

type pluginDesignInput struct {
	Body PluginDesignDTO
}

type pluginMutationOutput struct {
	Body []PluginDTO
}

type historyInput struct {
	Hours int    `query:"hours" minimum:"1" maximum:"720"`
	Limit int    `query:"limit" required:"false" minimum:"0" maximum:"120"`
	Kind  string `query:"kind" required:"false" enum:"temperature,humidity"`
}

type historyOutput struct {
	Body []plugins.Sample
}

type quoteOutput struct {
	Body struct {
		Text string `json:"text"`
	}
}

type quoteCacheKey struct {
	url      string
	jsonPath string
	refresh  time.Duration
}

type cachedQuote struct {
	key       quoteCacheKey
	text      string
	expiresAt time.Time
}

type quoteCall struct {
	key  quoteCacheKey
	done chan struct{}
	text string
	err  error
}

type quoteCache struct {
	mu       sync.Mutex
	entry    *cachedQuote
	inFlight *quoteCall
}

func (c *quoteCache) get(ctx context.Context, key quoteCacheKey, fetch func(context.Context) (string, error)) (string, error) {
	for {
		c.mu.Lock()
		if c.entry != nil && c.entry.key == key && time.Now().Before(c.entry.expiresAt) {
			text := c.entry.text
			c.mu.Unlock()
			return text, nil
		}
		if c.inFlight != nil {
			call := c.inFlight
			c.mu.Unlock()
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-call.done:
				if call.key == key {
					return call.text, call.err
				}
			}
			continue
		}
		call := &quoteCall{key: key, done: make(chan struct{})}
		c.inFlight = call
		c.mu.Unlock()

		call.text, call.err = fetch(ctx)

		c.mu.Lock()
		if call.err == nil {
			c.entry = &cachedQuote{
				key:       key,
				text:      call.text,
				expiresAt: time.Now().Add(key.refresh),
			}
		}
		c.inFlight = nil
		close(call.done)
		c.mu.Unlock()
		return call.text, call.err
	}
}

func (s *server) registerPluginRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-plugins",
		Method:      http.MethodGet,
		Path:        "/api/plugins",
		Summary:     "List bundled plugins and their settings",
	}, func(_ context.Context, _ *struct{}) (*getPluginsOutput, error) {
		if s.store == nil {
			return nil, huma.Error503ServiceUnavailable("plugin management is not configured")
		}
		return &getPluginsOutput{Body: pluginDTOs(s.store.Snapshot(), s.pluginRegistry)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "manage-plugin",
		Method:        http.MethodPost,
		Path:          "/api/plugins/{pluginID}/{action}",
		Summary:       "Activate or deactivate a bundled plugin",
		DefaultStatus: http.StatusOK,
	}, func(_ context.Context, input *pluginActionInput) (*pluginMutationOutput, error) {
		return s.handlePluginAction(input)
	})

	huma.Register(api, huma.Operation{
		OperationID:  "update-plugin-design",
		Method:       http.MethodPut,
		Path:         "/api/plugins/design",
		Summary:      "Update kiosk element positions and visual styles",
		MaxBodyBytes: 16 * 1024,
	}, func(_ context.Context, input *pluginDesignInput) (*pluginMutationOutput, error) {
		return s.handlePluginDesign(input)
	})

	huma.Register(api, huma.Operation{
		OperationID:  "update-plugin-settings",
		Method:       http.MethodPut,
		Path:         "/api/plugins/{pluginID}",
		Summary:      "Update a bundled plugin's settings",
		MaxBodyBytes: 16 * 1024,
	}, func(_ context.Context, input *pluginSettingsInput) (*pluginMutationOutput, error) {
		return s.handlePluginSettings(input)
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-temperature-history",
		Method:      http.MethodGet,
		Path:        "/api/plugins/temperature-history/history",
		Summary:     "Get historical temperature and humidity samples",
	}, func(_ context.Context, input *historyInput) (*historyOutput, error) {
		if s.history == nil {
			return nil, huma.Error503ServiceUnavailable("temperature history is not available")
		}
		if s.store == nil {
			return nil, huma.Error503ServiceUnavailable("plugin management is not configured")
		}
		cfg := s.store.Snapshot()
		if module := cfg.Plugins.Module(plugins.IDHistory); !module.Installed || !module.Enabled {
			return nil, huma.Error409Conflict("temperature history plugin is not enabled")
		}
		if input.Hours < 1 || input.Hours > 720 {
			return nil, huma.Error422UnprocessableEntity("hours must be between 1 and 720")
		}
		if input.Limit < 0 || input.Limit > 120 {
			return nil, huma.Error422UnprocessableEntity("limit must be between 0 and 120")
		}
		return &historyOutput{Body: s.history.QueryKindDownsampled(
			time.Now().Add(-time.Duration(input.Hours)*time.Hour),
			input.Limit,
			input.Kind,
		)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-daily-quote",
		Method:      http.MethodGet,
		Path:        "/api/plugins/daily-quote/quote",
		Summary:     "Fetch the currently configured daily quote",
	}, func(ctx context.Context, _ *struct{}) (*quoteOutput, error) {
		return s.handleDailyQuote(ctx)
	})
	s.kioskExempt("/api/plugins/daily-quote/quote")
	s.kioskExempt("/api/plugins/temperature-history/history")

	for _, definition := range s.pluginRegistry.Definitions() {
		if definition.RegisterRoutes != nil {
			definition.RegisterRoutes(api)
		}
	}
}

func pluginDTOs(cfg config.Config, registry *plugins.Registry) []PluginDTO {
	descriptors := registry.Catalog(cfg.Plugins)
	out := make([]PluginDTO, 0, len(descriptors))
	for _, descriptor := range descriptors {
		dto := PluginDTO{Descriptor: descriptor}
		if definition, ok := registry.Find(descriptor.ID); ok && definition.Settings != nil {
			settings := definition.Settings(cfg)
			settings.Descriptor = descriptor
			dto = settings
		}
		out = append(out, dto)
	}
	return out
}

func (s *server) handlePluginAction(input *pluginActionInput) (*pluginMutationOutput, error) {
	if s.store == nil {
		return nil, huma.Error503ServiceUnavailable("plugin management is not configured")
	}
	var invalid error
	if err := s.store.Update(func(c *config.Config) error {
		if err := updatePluginLifecycle(&c.Plugins, input.PluginID, input.Action, s.pluginRegistry); err != nil {
			invalid = err
			return err
		}
		c.Normalize()
		if err := c.Validate(); err != nil {
			invalid = err
			return err
		}
		return nil
	}); err != nil {
		if invalid != nil {
			return nil, huma.Error422UnprocessableEntity(invalid.Error())
		}
		return nil, huma.Error500InternalServerError("failed to save plugin state: " + err.Error())
	}
	runtimeErr := s.applyPluginRuntimeState()
	s.publishKioskConfig()
	if runtimeErr != nil {
		return nil, huma.Error500InternalServerError("plugin state saved but history storage could not be updated: " + runtimeErr.Error())
	}
	return &pluginMutationOutput{Body: pluginDTOs(s.store.Snapshot(), s.pluginRegistry)}, nil
}

func (s *server) handlePluginSettings(input *pluginSettingsInput) (*pluginMutationOutput, error) {
	if s.store == nil {
		return nil, huma.Error503ServiceUnavailable("plugin management is not configured")
	}
	var invalid error
	if err := s.store.Update(func(c *config.Config) error {
		definition, ok := s.pluginRegistry.Find(input.PluginID)
		if !ok || definition.Update == nil {
			invalid = fmt.Errorf("unknown plugin %q", input.PluginID)
			return invalid
		}
		if err := definition.Update(c, input.Body); err != nil {
			invalid = err
			return err
		}
		c.Normalize()
		if err := c.Validate(); err != nil {
			invalid = err
			return err
		}
		return nil
	}); err != nil {
		if invalid != nil {
			return nil, huma.Error422UnprocessableEntity(invalid.Error())
		}
		return nil, huma.Error500InternalServerError("failed to save plugin settings: " + err.Error())
	}
	runtimeErr := s.applyPluginRuntimeState()
	s.publishKioskConfig()
	if runtimeErr != nil {
		return nil, huma.Error500InternalServerError("plugin settings saved but history storage could not be updated: " + runtimeErr.Error())
	}
	return &pluginMutationOutput{Body: pluginDTOs(s.store.Snapshot(), s.pluginRegistry)}, nil
}

func (s *server) handlePluginDesign(input *pluginDesignInput) (*pluginMutationOutput, error) {
	if s.store == nil {
		return nil, huma.Error503ServiceUnavailable("plugin management is not configured")
	}
	var invalid error
	if err := s.store.Update(func(c *config.Config) error {
		c.Plugins.Layout.Position = input.Body.Position
		c.Plugins.Layout.Items = input.Body.Items
		c.Plugins.Layout.Styles = input.Body.Styles
		c.Plugins.Quote.Position = input.Body.QuotePosition
		c.Plugins.Quote.Color = input.Body.QuoteStyle.Color
		c.Plugins.Quote.Tone = input.Body.QuoteStyle.Tone
		c.Plugins.Quote.Shadow = input.Body.QuoteStyle.Shadow
		c.Normalize()
		if err := c.Validate(); err != nil {
			invalid = err
			return err
		}
		return nil
	}); err != nil {
		if invalid != nil {
			return nil, huma.Error422UnprocessableEntity("invalid plugin design: " + invalid.Error())
		}
		return nil, huma.Error500InternalServerError("failed to save plugin design: " + err.Error())
	}
	if err := s.applyPluginRuntimeState(); err != nil {
		return nil, huma.Error500InternalServerError("design saved but history storage could not be updated: " + err.Error())
	}
	s.publishKioskConfig()
	return &pluginMutationOutput{Body: pluginDTOs(s.store.Snapshot(), s.pluginRegistry)}, nil
}

func updatePluginLifecycle(cfg *config.PluginsConfig, id, action string, registry *plugins.Registry) error {
	if _, ok := registry.Find(id); !ok {
		return fmt.Errorf("unknown plugin %q", id)
	}
	module := cfg.Module(id)
	switch action {
	case "activate":
		module.Installed, module.Enabled = true, true
	case "deactivate":
		module.Enabled = false
	case "install":
		module.Installed, module.Enabled = true, false
	case "uninstall":
		module.Installed, module.Enabled = false, false
	case "enable":
		if !module.Installed {
			return fmt.Errorf("plugin must be installed before it can be enabled")
		}
		module.Enabled = true
	case "disable":
		module.Enabled = false
	default:
		return fmt.Errorf("unknown plugin action %q", action)
	}
	cfg.SetModule(id, module)
	return nil
}

func (s *server) applyPluginRuntimeState() error {
	if s.history == nil || s.store == nil {
		return nil
	}
	cfg := s.store.Snapshot()
	module := cfg.Plugins.Module(plugins.IDHistory)
	if err := s.history.SetEnabled(module.Installed && module.Enabled); err != nil {
		s.log.Error("temperature history: failed to flush on deactivation", "err", err)
		return err
	}
	if err := s.history.SetRetention(cfg.Plugins.History.RetentionDays); err != nil {
		s.log.Error("temperature history: failed to apply retention", "err", err)
		return err
	}
	return nil
}

func (s *server) publishKioskConfig() {
	cfg := s.store.Snapshot()
	s.mu.Lock()
	if s.liveConfig != nil {
		s.liveConfig.ApplyLive(cfg)
	}
	s.running.Plugins = cfg.Plugins
	s.mu.Unlock()
	s.bus.Publish(state.Event{Kind: state.KindKiosk, Payload: KioskEventPayload(cfg, s.weatherActive)})
}

func (s *server) handleDailyQuote(ctx context.Context) (*quoteOutput, error) {
	if s.store == nil {
		return nil, huma.Error503ServiceUnavailable("plugin management is not configured")
	}
	config := s.store.Snapshot()
	cfg := config.Plugins.Quote
	module := config.Plugins.Module(plugins.IDQuote)
	if !module.Installed || !module.Enabled {
		return nil, huma.Error409Conflict("daily quote plugin is not enabled")
	}
	text, err := s.quoteCache.get(ctx, quoteCacheKey{
		url:      cfg.URL,
		jsonPath: cfg.JSONPath,
		refresh:  cfg.Refresh.Duration,
	}, s.fetchDailyQuote(cfg.URL, cfg.JSONPath))
	if err != nil {
		return nil, huma.Error502BadGateway(err.Error())
	}
	output := &quoteOutput{}
	output.Body.Text = text
	return output, nil
}

func (s *server) fetchDailyQuote(url, jsonPath string) func(context.Context) (string, error) {
	return func(ctx context.Context) (string, error) {
		text, err := s.fetchQuote(ctx, url, jsonPath)
		if err != nil {
			s.log.Warn("daily quote refresh failed", "err", err)
		}
		return text, err
	}
}

func (s *server) fetchQuote(ctx context.Context, url, jsonPath string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("invalid quote URL")
	}
	client := &http.Client{Timeout: 8 * time.Second}
	response, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("quote server request failed: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf("quote server returned HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 32*1024+1))
	if err != nil {
		return "", fmt.Errorf("failed to read quote response: %w", err)
	}
	if len(body) > 32*1024 {
		return "", fmt.Errorf("quote response exceeds 32 KiB")
	}
	text, err := extractQuote(body, jsonPath)
	if err != nil {
		return "", err
	}
	return text, nil
}

func extractQuote(body []byte, path string) (string, error) {
	var value any
	if err := json.Unmarshal(body, &value); err != nil {
		if path != "" {
			return "", fmt.Errorf("quote response is not valid JSON for configured path %q", path)
		}
		return validateQuoteText(string(body))
	}
	return extractJSONQuote(value, path)
}

func extractJSONQuote(value any, path string) (string, error) {
	if text, ok := value.(string); ok {
		return validateQuoteText(text)
	}
	if path == "" {
		path = "quote"
	}
	for _, part := range strings.Split(path, ".") {
		switch current := value.(type) {
		case map[string]any:
			next, ok := current[part]
			if !ok {
				return "", fmt.Errorf("quote JSON path %q was not found", path)
			}
			value = next
		case []any:
			index, err := strconv.Atoi(part)
			if err != nil || index < 0 || index >= len(current) {
				return "", fmt.Errorf("quote JSON path %q has an invalid array index %q", path, part)
			}
			value = current[index]
		default:
			return "", fmt.Errorf("quote JSON path %q does not resolve through an object or array", path)
		}
	}
	text, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("quote JSON path %q must resolve to text", path)
	}
	return validateQuoteText(text)
}

func validateQuoteText(text string) (string, error) {
	text = plainText(text)
	text = strings.TrimSpace(text)
	if text == "" || len(text) > 1000 {
		return "", fmt.Errorf("quote must contain between 1 and 1000 characters")
	}
	return text, nil
}

func plainText(markup string) string {
	tokenizer := xhtml.NewTokenizer(strings.NewReader(markup))
	var text strings.Builder
	for {
		switch tokenizer.Next() {
		case xhtml.TextToken:
			text.Write(tokenizer.Text())
		case xhtml.StartTagToken, xhtml.EndTagToken:
			tag, _ := tokenizer.TagName()
			switch string(tag) {
			case "br", "p", "div", "li", "tr", "h1", "h2", "h3":
				text.WriteByte(' ')
			}
		case xhtml.ErrorToken:
			if errors.Is(tokenizer.Err(), io.EOF) {
				return strings.Join(strings.Fields(text.String()), " ")
			}
			return strings.Join(strings.Fields(markup), " ")
		}
	}
}
