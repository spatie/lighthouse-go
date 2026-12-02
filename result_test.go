package lighthouse_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/spatie/lighthouse-go"
)

func fixture(t *testing.T) *lighthouse.Result {
	t.Helper()
	data, err := os.ReadFile("testdata/example-com.json")
	if err != nil {
		t.Fatal(err)
	}
	result, err := lighthouse.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestSavedPHPReport(t *testing.T) {
	r := fixture(t)
	want := map[lighthouse.Category]int{lighthouse.Performance: 100, lighthouse.Accessibility: 92, lighthouse.BestPractices: 100, lighthouse.SEO: 91}
	if !reflect.DeepEqual(r.Scores(), want) {
		t.Fatalf("scores = %v", r.Scores())
	}
	if len(r.Audits()) != 152 || len(r.BudgetResults()) != 2 {
		t.Fatal("lost audits or budgets")
	}
	if r.LighthouseVersion() != "9.6.8" || r.RawResult("lhr.lighthouseVersion") != "9.6.8" {
		t.Fatal("lost raw data")
	}
	if r.FormFactor() != lighthouse.Desktop || r.CPUThrottlingWasEnabled() || r.NetworkThrottlingWasEnabled() {
		t.Fatal("incorrect settings")
	}
	if r.ConfigSettings("screenEmulation.width") != float64(360) {
		t.Fatal("incorrect nested setting")
	}
	if value, ok := r.BenchmarkIndex(); !ok || value != 2670 {
		t.Fatalf("benchmark = %v, %v", value, ok)
	}
	for name, metric := range map[string]func() (*float64, error){
		"first-contentful-paint":   r.FirstContentfulPaintInMs,
		"largest-contentful-paint": r.LargestContentfulPaintInMs,
		"speed-index":              r.SpeedIndexInMs,
		"total-blocking-time":      r.TotalBlockingTimeInMs,
		"interactive":              r.TimeToInteractiveInMs,
		"cumulative-layout-shift":  r.CumulativeLayoutShift,
		"total-byte-weight":        r.TotalPageSizeInBytes,
	} {
		want := map[string]float64{"first-contentful-paint": 1262.95, "largest-contentful-paint": 1262.951, "speed-index": 1258, "total-blocking-time": 0, "interactive": 1262.9499999389648, "cumulative-layout-shift": 0, "total-byte-weight": 850}[name]
		got, err := metric()
		if err != nil || got == nil || *got != want {
			t.Fatalf("%s = %v, %v", name, got, err)
		}
	}
	formatted, err := r.FormattedFirstContentfulPaint()
	if err != nil || formatted == nil || *formatted != "1.3\u00a0s" {
		t.Fatalf("formatted = %v, %v", formatted, err)
	}
	if _, err := r.Audit("missing"); !errors.Is(err, lighthouse.ErrAuditNotFound) {
		t.Fatalf("missing audit = %v", err)
	}
	path := filepath.Join(t.TempDir(), "report.html")
	if err := r.SaveHTML(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != r.HTML() {
		t.Fatal("HTML was not saved intact")
	}
	if err := r.SaveHTML(filepath.Join(t.TempDir(), "missing", "report.html")); err == nil {
		t.Fatal("expected filesystem error")
	}
	if err := r.SetJSONReport(map[string]any{"changed": true}); err != nil {
		t.Fatal(err)
	}
	r.SetHTMLReport("replacement")
	if r.Get("changed") != true || r.Get("categories") != nil || r.HTML() != "replacement" {
		t.Fatal("reports were not replaced")
	}
}

func TestReportBoundaries(t *testing.T) {
	r, err := lighthouse.FromReports(map[string]any{
		"categories": map[string]any{"performance": map[string]any{"score": 0}, "seo": map[string]any{"score": 0.929}, "accessibility": map[string]any{"score": nil}},
		"audits":     map[string]any{"present": map[string]any{"numericValue": nil}, "null": nil},
		"a.b":        42, "a": map[string]any{"b": 10}, "items": []any{map[string]any{"name": "first"}},
		"environment": map[string]any{"benchmarkIndex": 123.75},
	}, "html")
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Scores(); !reflect.DeepEqual(got, map[lighthouse.Category]int{lighthouse.Performance: 0, lighthouse.SEO: 92}) {
		t.Fatalf("scores = %v", got)
	}
	if _, ok := r.Score(lighthouse.Accessibility); ok {
		t.Fatal("null became zero")
	}
	if r.Get("a.b") != float64(42) || r.Get("items.0.name") != "first" || r.Get("items.-1") != nil {
		t.Fatal("dot paths failed")
	}
	if value, _ := r.BenchmarkIndex(); value != 123.75 {
		t.Fatal("fractional benchmark lost")
	}
	if v, err := r.Metric("present"); err != nil || v != nil {
		t.Fatal("missing value should be nil")
	}
	if _, err := r.Metric("null"); !errors.Is(err, lighthouse.ErrAuditNotFound) {
		t.Fatal("null audit should be an error")
	}
	if !reflect.DeepEqual(r.AuditNames(), []string{"null", "present"}) {
		t.Fatal("audit names not sorted")
	}
	if err := r.SetJSONReport(nil); err == nil || r.Get("a.b") != float64(42) {
		t.Fatal("failed replacement changed result")
	}
}

func TestParseEnvelopes(t *testing.T) {
	for _, text := range []string{`null`, `{}`, `{"report":[null,""]}`, `{"report":[{},3]}`, `{"report":["bad",""]}`, `{broken`} {
		if _, err := lighthouse.Parse([]byte(text)); err == nil {
			t.Fatalf("accepted %s", text)
		}
	}
	for _, text := range []string{
		`{"runtimeError":{"code":"FAILED","message":"unreachable"}}`,
		`{"report":[{"runtimeError":{"code":"FAILED","message":"unreachable"}},""]}`,
	} {
		_, err := lighthouse.Parse([]byte(text))
		var runtime *lighthouse.RuntimeError
		if !errors.As(err, &runtime) || runtime.Code != "FAILED" || runtime.Message != "unreachable" {
			t.Fatalf("runtime error = %v", err)
		}
	}
	r, err := lighthouse.Parse([]byte(`{"report":["{\"lighthouseVersion\":\"13\"}","html"]}`))
	if err != nil || r.LighthouseVersion() != "13" {
		t.Fatalf("string report = %v", err)
	}
	if _, err := json.Marshal(r.RawResults()); err != nil {
		t.Fatal(err)
	}
}

func ExampleFromReports() {
	r, err := lighthouse.FromReports(map[string]any{
		"categories": map[string]any{"seo": map[string]any{"score": 0.92}},
	}, "<html>Saved report</html>")
	if err != nil {
		panic(err)
	}
	score, available := r.Score(lighthouse.SEO)
	fmt.Println(score, available)
	// Output: 92 true
}
