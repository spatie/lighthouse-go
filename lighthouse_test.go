package lighthouse_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/spatie/lighthouse-go"
)

func TestRun(t *testing.T) {
	optionErr := errors.New("application option failed")
	result, err := lighthouse.Run(context.Background(), "https://example.com", func(*lighthouse.Config) error {
		return optionErr
	})
	if result != nil || !errors.Is(err, optionErr) {
		t.Fatalf("option error = %v, %v", result, err)
	}
	if result, err := lighthouse.Run(context.Background(), "invalid"); result != nil || err == nil {
		t.Fatalf("invalid URL = %v, %v", result, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if result, err := lighthouse.Run(ctx, "https://example.com"); result != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation = %v, %v", result, err)
	}
	_, err = lighthouse.Run(context.Background(), "https://example.com", lighthouse.NodeBinary("spatie-node-does-not-exist"))
	var process *lighthouse.ProcessError
	if !errors.As(err, &process) {
		t.Fatalf("process error = %v", err)
	}
}

func TestInvalidConfiguration(t *testing.T) {
	for _, address := range []string{"invalid", "file:///etc/passwd", "https://", "ftp://example.com"} {
		if _, err := lighthouse.New(address); err == nil {
			t.Fatalf("accepted URL %q", address)
		}
	}
	for _, option := range []lighthouse.Option{
		lighthouse.Timeout(0), lighthouse.Timeout(-time.Second),
		lighthouse.MaxWaitForLoad(-time.Second), lighthouse.Categories("invalid"), lighthouse.WithFormFactor("tablet"),
		lighthouse.WithConfig(nil), lighthouse.WithConfig(map[string]any{"settings": true}),
		lighthouse.WithChromeOptions(nil), lighthouse.WithConfig(map[string]any{"invalid": make(chan int)}),
	} {
		if _, err := lighthouse.New("https://example.com", option); err == nil {
			t.Fatal("accepted invalid configuration")
		}
	}
}

func TestProcessErrors(t *testing.T) {
	run, err := lighthouse.New("https://example.com", lighthouse.NodeBinary("spatie-node-does-not-exist"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = run.Run(context.Background())
	var process *lighthouse.ProcessError
	var executable *exec.Error
	if !errors.As(err, &process) || !errors.As(err, &executable) {
		t.Fatalf("lost start error: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := run.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation = %v", err)
	}
}

func TestOptionComposition(t *testing.T) {
	c := lighthouse.Config{Lighthouse: lighthouse.DefaultLighthouseConfig(), Chrome: lighthouse.DefaultChromeOptions()}
	options := []lighthouse.Option{
		lighthouse.OnlyAudits("is-on-https"), lighthouse.Categories(lighthouse.SEO), lighthouse.SkipAudits("unused-javascript"),
		lighthouse.UserAgent("custom"), lighthouse.Headers(map[string]string{"X-Test": "yes"}),
		lighthouse.WithFormFactor(lighthouse.Mobile), lighthouse.ScreenEmulation(lighthouse.Screen{Mobile: true, Width: 390, Height: 844, DeviceScaleFactor: 2}),
		lighthouse.ThrottleNetwork(true), lighthouse.ThrottleCPU(true, 3), lighthouse.ThrottleCPU(false, 0),
		lighthouse.Budgets([]map[string]any{{"timings": []any{map[string]any{"metric": "interactive", "budget": 5000}}}}),
	}
	for _, option := range options {
		if err := option(&c); err != nil {
			t.Fatal(err)
		}
	}
	s := c.Lighthouse["settings"].(map[string]any)
	if !reflect.DeepEqual(s["onlyCategories"], []lighthouse.Category{lighthouse.SEO}) || s["throttlingMethod"] != "simulate" || s["disableCpuThrottling"] != true || s["disableNetworkThrottling"] != false {
		t.Fatalf("settings = %v", s)
	}
	if err := lighthouse.OnlyAudits("document-title")(&c); err != nil {
		t.Fatal(err)
	}
	if _, exists := s["onlyCategories"]; exists {
		t.Fatal("OnlyAudits retained categories")
	}
	if err := lighthouse.WithConfig(map[string]any{"custom": true})(&c); err != nil {
		t.Fatal(err)
	}
	if len(c.Lighthouse) != 1 || c.Lighthouse["custom"] != true {
		t.Fatal("WithConfig merged defaults")
	}
}

func liveOptions(t *testing.T) []lighthouse.Option {
	t.Helper()
	dir := os.Getenv("LIGHTHOUSE_NODE_DIR")
	if dir == "" {
		t.Skip("set LIGHTHOUSE_NODE_DIR to a directory with lighthouse and chrome-launcher installed")
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	chrome := lighthouse.DefaultChromeOptions()
	if path := os.Getenv("CHROME_PATH"); path != "" {
		chrome["chromePath"] = path
	}
	if os.Getenv("LIGHTHOUSE_NO_SANDBOX") == "1" {
		chrome["chromeFlags"] = []string{"--headless", "--no-sandbox"}
	}
	return []lighthouse.Option{lighthouse.WorkingDirectory(dir), lighthouse.WithChromeOptions(chrome)}
}

func TestLiveRun(t *testing.T) {
	options := liveOptions(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		if r.Header.Get("X-Lighthouse-Test") != "custom-header" || !strings.Contains(r.UserAgent(), "Spatie-Go") {
			http.Error(w, "missing configured headers", http.StatusForbidden)
			return
		}
		_, _ = w.Write([]byte(`<!doctype html><html lang="en"><head><title>Spatie Go Lighthouse</title><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="description" content="A local integration test"></head><body><main><h1>Spatie Go Lighthouse</h1></main></body></html>`))
	}))
	defer server.Close()
	config := lighthouse.DefaultLighthouseConfig()
	config["settings"].(map[string]any)["output"] = []string{"html"}
	options = append(options, lighthouse.WithConfig(config), lighthouse.OnlyAudits("document-title"), lighthouse.UserAgent("Spatie-Go"), lighthouse.Headers(map[string]string{"X-Lighthouse-Test": "custom-header"}), lighthouse.MaxWaitForLoad(5*time.Second))
	options = append(options, func(c *lighthouse.Config) error {
		c.Lighthouse["settings"].(map[string]any)["locale"] = "en-GB"
		return nil
	})
	run, err := lighthouse.New(server.URL, options...)
	if err != nil {
		t.Fatal(err)
	}
	// Constructor takes ownership of a copy, not the application's mutable map.
	config["settings"].(map[string]any)["onlyAudits"] = []string{"spatie-invalid-audit"}
	r, err := run.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	audit, err := r.Audit("document-title")
	if err != nil || audit["score"] != float64(1) {
		t.Fatalf("configured run = %v, %v", audit, err)
	}
	if !strings.Contains(strings.ToLower(r.HTML()), "<!doctype html") || !strings.Contains(r.HTML(), server.URL) || r.LighthouseVersion() == "" {
		t.Fatal("missing JSON or HTML report")
	}
	if r.UserAgent() != "Spatie-Go" || r.Headers()["X-Lighthouse-Test"] != "custom-header" {
		t.Fatal("custom configuration not recorded")
	}
	if r.ConfigSettings("locale") != "en-GB" {
		t.Fatal("application option was not applied")
	}
	t.Logf("Lighthouse %s, document-title score %v, HTML %d bytes", r.LighthouseVersion(), audit["score"], len(r.HTML()))

	t.Run("one-call audit", func(t *testing.T) {
		result, err := lighthouse.Run(context.Background(), server.URL, options...)
		if err != nil {
			t.Fatal(err)
		}
		audit, err := result.Audit("document-title")
		if err != nil || audit["score"] != float64(1) || result.ConfigSettings("locale") != "en-GB" || result.HTML() == "" {
			t.Fatalf("one-call result = %v, %v", audit, err)
		}
	})

	if strings.HasPrefix(r.LighthouseVersion(), "11.") {
		t.Run("legacy budgets", func(t *testing.T) {
			budgetOptions := append(options,
				lighthouse.OnlyAudits("performance-budget", "timing-budget"),
				lighthouse.Budgets([]map[string]any{{
					"resourceSizes": []any{map[string]any{"resourceType": "total", "budget": 0}},
					"timings":       []any{map[string]any{"metric": "interactive", "budget": 5000}},
				}}),
			)
			run, err := lighthouse.New(server.URL, budgetOptions...)
			if err != nil {
				t.Fatal(err)
			}
			result, err := run.Run(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if len(result.BudgetResults()) != 2 {
				t.Fatalf("budget audits = %v", result.BudgetResults())
			}
			over, ok := result.Get("audits.performance-budget.details.items.0.sizeOverBudget").(float64)
			if !ok || over <= 0 {
				t.Fatalf("expected over-budget page: %v", result.BudgetResults())
			}
			t.Logf("actual resource budget exceeded by %v bytes", over)
		})
	}

	t.Run("runtime error", func(t *testing.T) {
		closed := httptest.NewServer(http.NotFoundHandler())
		address := closed.URL
		closed.Close()
		run, err := lighthouse.New(address, options...)
		if err != nil {
			t.Fatal(err)
		}
		_, err = run.Run(context.Background())
		var runtime *lighthouse.RuntimeError
		if !errors.As(err, &runtime) || runtime.Code == "" {
			t.Fatalf("runtime error = %v", err)
		}
	})
	t.Run("deadline", func(t *testing.T) {
		run, err := lighthouse.New(server.URL, append(options, lighthouse.Timeout(500*time.Millisecond))...)
		if err != nil {
			t.Fatal(err)
		}
		_, err = run.Run(context.Background())
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("deadline = %v", err)
		}
	})
	t.Run("invalid Lighthouse config", func(t *testing.T) {
		run, err := lighthouse.New(server.URL, append(options, lighthouse.WithConfig(map[string]any{"extends": "spatie-nonexistent-config"}))...)
		if err != nil {
			t.Fatal(err)
		}
		_, err = run.Run(context.Background())
		var process *lighthouse.ProcessError
		if !errors.As(err, &process) || process.Stderr == "" {
			t.Fatalf("process error = %v", err)
		}
	})
}
