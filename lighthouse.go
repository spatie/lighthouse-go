// Package lighthouse runs Google Lighthouse through Node.js and Chrome.
package lighthouse

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"syscall"
	"time"
)

// Category identifies a Lighthouse audit category.
type Category string

const (
	Performance   Category = "performance"
	Accessibility Category = "accessibility"
	BestPractices Category = "best-practices"
	SEO           Category = "seo"
)

// FormFactor is the browser profile, independently of screen emulation.
type FormFactor string

const (
	Desktop FormFactor = "desktop"
	Mobile  FormFactor = "mobile"
)

// Screen describes screen emulation. Zero dimensions retain Lighthouse defaults.
type Screen struct {
	Mobile            bool    `json:"mobile"`
	Disabled          bool    `json:"disabled"`
	Width             int     `json:"width,omitempty"`
	Height            int     `json:"height,omitempty"`
	DeviceScaleFactor float64 `json:"deviceScaleFactor,omitempty"`
}

// Option configures a run. Options apply from left to right.
type Option func(*Config) error

// Config holds the complete run configuration. New owns a JSON copy of its maps.
// Use a custom Option to configure settings not covered by convenience options.
type Config struct {
	Lighthouse       map[string]any
	Chrome           map[string]any
	Timeout          time.Duration
	MaxWaitForLoad   time.Duration
	NodeBinary       string
	WorkingDirectory string
}

// Lighthouse is an immutable configured run. Run may be called concurrently.
type Lighthouse struct {
	url    string
	config Config
}

// DefaultLighthouseConfig returns a fresh configuration matching the PHP defaults.
func DefaultLighthouseConfig() map[string]any {
	return map[string]any{"extends": "lighthouse:default", "settings": map[string]any{
		"onlyCategories": []string{"performance", "accessibility", "best-practices", "seo"},
		"formFactor":     "desktop", "output": []string{"json", "html"},
		"disableNetworkThrottling": true, "disableCpuThrottling": true,
		"throttlingMethod": "provided", "screenEmulation": map[string]any{"disabled": true},
	}}
}

// DefaultChromeOptions returns fresh chrome-launcher options. Sandboxing stays on.
func DefaultChromeOptions() map[string]any {
	return map[string]any{"chromeFlags": []string{"--headless"}}
}

// New validates an absolute HTTP(S) URL and applies the options.
func New(address string, options ...Option) (*Lighthouse, error) {
	u, err := url.Parse(address)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, errors.New("lighthouse: invalid HTTP(S) URL")
	}
	c := Config{Lighthouse: DefaultLighthouseConfig(), Chrome: DefaultChromeOptions(), Timeout: time.Minute, NodeBinary: "node"}
	for _, option := range options {
		if err := option(&c); err != nil {
			return nil, err
		}
	}
	if c.Timeout <= 0 {
		return nil, errors.New("lighthouse: timeout must be positive")
	}
	if c.MaxWaitForLoad < 0 {
		return nil, errors.New("lighthouse: maximum load wait cannot be negative")
	}
	if c.Lighthouse == nil || c.Chrome == nil {
		return nil, errors.New("lighthouse: configuration and Chrome options must be objects")
	}
	// Copy JSON values so later mutations by callers cannot change a configured run.
	for _, target := range []*map[string]any{&c.Lighthouse, &c.Chrome} {
		data, err := json.Marshal(*target)
		if err != nil {
			return nil, fmt.Errorf("lighthouse: encode configuration: %w", err)
		}
		*target = nil
		if err := json.Unmarshal(data, target); err != nil {
			return nil, err
		}
	}
	if _, err := settings(&c); err != nil {
		return nil, err
	}
	return &Lighthouse{url: address, config: c}, nil
}

// Run validates the URL and options, then executes Lighthouse.
// Use New to reuse a configuration for multiple runs.
func Run(ctx context.Context, address string, options ...Option) (*Result, error) {
	run, err := New(address, options...)
	if err != nil {
		return nil, err
	}
	return run.Run(ctx)
}

func settings(c *Config) (map[string]any, error) {
	if c.Lighthouse == nil {
		return nil, errors.New("lighthouse: configuration must be an object")
	}
	if c.Lighthouse["settings"] == nil {
		c.Lighthouse["settings"] = map[string]any{}
	}
	s, ok := c.Lighthouse["settings"].(map[string]any)
	if !ok {
		return nil, errors.New("lighthouse: settings must be an object")
	}
	return s, nil
}

func setting(key string, value any) Option {
	return func(c *Config) error {
		s, err := settings(c)
		if err != nil {
			return err
		}
		s[key] = value
		return nil
	}
}

// UserAgent sets the emulated user agent.
func UserAgent(value string) Option { return setting("emulatedUserAgent", value) }

// Headers sets extra headers for all requests, including subresources.
func Headers(value map[string]string) Option { return setting("extraHeaders", value) }

// Budgets sets Lighthouse 11 performance budgets. Lighthouse 12+ removed them.
func Budgets(value []map[string]any) Option { return setting("budgets", value) }

// Categories selects categories. Call after OnlyAudits to combine selections.
func Categories(values ...Category) Option {
	return func(c *Config) error {
		for _, value := range values {
			switch value {
			case Performance, Accessibility, BestPractices, SEO:
			default:
				return fmt.Errorf("lighthouse: invalid category %q", value)
			}
		}
		return setting("onlyCategories", values)(c)
	}
}

// OnlyAudits selects audits and removes the current category selection.
func OnlyAudits(values ...string) Option {
	return func(c *Config) error {
		s, err := settings(c)
		if err != nil {
			return err
		}
		delete(s, "onlyCategories")
		s["onlyAudits"] = values
		return nil
	}
}

// SkipAudits excludes audits. Lighthouse rejects combining this with OnlyAudits.
func SkipAudits(values ...string) Option { return setting("skipAudits", values) }

// WithFormFactor selects the desktop or mobile browser profile.
func WithFormFactor(value FormFactor) Option {
	return func(c *Config) error {
		if value != Desktop && value != Mobile {
			return fmt.Errorf("lighthouse: invalid form factor %q", value)
		}
		return setting("formFactor", value)(c)
	}
}

// ScreenEmulation replaces screen emulation settings.
func ScreenEmulation(value Screen) Option { return setting("screenEmulation", value) }

// ThrottleNetwork sets the recorded network throttling flag.
func ThrottleNetwork(enabled bool) Option { return setting("disableNetworkThrottling", !enabled) }

// ThrottleCPU sets the CPU flag and enables simulation when enabled.
// A zero multiplier leaves Lighthouse's default unchanged.
func ThrottleCPU(enabled bool, multiplier float64) Option {
	return func(c *Config) error {
		s, err := settings(c)
		if err != nil {
			return err
		}
		s["disableCpuThrottling"] = !enabled
		if enabled {
			s["throttlingMethod"] = "simulate"
			if multiplier != 0 {
				if multiplier < 0 {
					return errors.New("lighthouse: CPU multiplier must be positive")
				}
				if s["throttling"] == nil {
					s["throttling"] = map[string]any{}
				}
				t, ok := s["throttling"].(map[string]any)
				if !ok {
					return errors.New("lighthouse: throttling must be an object")
				}
				t["cpuSlowdownMultiplier"] = multiplier
			}
		}
		return nil
	}
}

// WithConfig replaces the entire Lighthouse configuration, not just settings.
func WithConfig(value map[string]any) Option {
	return func(c *Config) error {
		if value == nil {
			return errors.New("lighthouse: configuration must be an object")
		}
		data, err := json.Marshal(value)
		if err != nil {
			return err
		}
		c.Lighthouse = nil
		return json.Unmarshal(data, &c.Lighthouse)
	}
}

// WithChromeOptions replaces all chrome-launcher options.
func WithChromeOptions(value map[string]any) Option {
	return func(c *Config) error { c.Chrome = value; return nil }
}

// Timeout sets the overall execution deadline, including Chrome startup.
func Timeout(value time.Duration) Option {
	return func(c *Config) error { c.Timeout = value; return nil }
}

// MaxWaitForLoad sets only Lighthouse's page-load deadline. Zero uses its default.
func MaxWaitForLoad(value time.Duration) Option {
	return func(c *Config) error { c.MaxWaitForLoad = value; return nil }
}

// NodeBinary selects a Node.js executable instead of node on PATH.
func NodeBinary(value string) Option {
	return func(c *Config) error { c.NodeBinary = value; return nil }
}

// WorkingDirectory selects where Node resolves installed dependencies and relative paths.
func WorkingDirectory(value string) Option {
	return func(c *Config) error { c.WorkingDirectory = value; return nil }
}

//go:embed lighthouse.mjs
var runner string

// ProcessError retains the Node process error and its diagnostic output.
// Diagnostics can contain private URLs and headers.
type ProcessError struct {
	Err    error
	Stderr string
}

func (e *ProcessError) Error() string {
	return fmt.Sprintf("lighthouse: Node execution failed: %v\n%s", e.Err, e.Stderr)
}
func (e *ProcessError) Unwrap() error { return e.Err }

// Run executes Lighthouse without a shell and returns JSON and HTML reports.
// Context cancellation and deadlines are available through errors.Is.
func (l *Lighthouse) Run(ctx context.Context) (*Result, error) {
	ctx, cancel := context.WithTimeout(ctx, l.config.Timeout)
	defer cancel()
	var wait any
	if l.config.MaxWaitForLoad > 0 {
		wait = l.config.MaxWaitForLoad.Milliseconds()
	}
	input, err := json.Marshal(map[string]any{"url": l.url, "chromeOptions": l.config.Chrome, "lighthouseConfig": l.config.Lighthouse, "maxWaitForLoad": wait})
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, l.config.NodeBinary, "--input-type=module", "--eval", runner)
	cmd.Dir = l.config.WorkingDirectory
	cmd.Stdin = bytes.NewReader(input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.Cancel = func() error {
		if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
			return cmd.Process.Kill()
		}
		return nil
	}
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, &ProcessError{Err: err, Stderr: stderr.String()}
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return Parse(stdout.Bytes())
}
