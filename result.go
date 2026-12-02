package lighthouse

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

// RuntimeError means Lighthouse could not audit the page.
type RuntimeError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *RuntimeError) Error() string { return fmt.Sprintf("lighthouse: %s: %s", e.Code, e.Message) }

// ErrAuditNotFound identifies a missing or null audit.
var ErrAuditNotFound = errors.New("lighthouse: audit does not exist")

// Result contains a normalized runner envelope. Returned maps belong to the result.
// Do not mutate them concurrently with reads.
type Result struct{ raw map[string]any }

// Parse restores a JSON runner envelope, accepting an object or JSON string in report[0].
func Parse(data []byte) (*Result, error) {
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("lighthouse: decode runner output: %w", err)
	}
	if e, ok := raw["runtimeError"].(map[string]any); ok {
		return nil, runtimeError(e)
	}
	reports, ok := raw["report"].([]any)
	if !ok || len(reports) < 2 {
		return nil, errors.New("lighthouse: expected JSON and HTML reports")
	}
	if text, ok := reports[0].(string); ok {
		if err := json.Unmarshal([]byte(text), &reports[0]); err != nil {
			return nil, fmt.Errorf("lighthouse: decode JSON report: %w", err)
		}
	}
	report, ok := reports[0].(map[string]any)
	if !ok || report == nil {
		return nil, errors.New("lighthouse: JSON report must be an object")
	}
	if _, ok := reports[1].(string); !ok {
		return nil, errors.New("lighthouse: HTML report must be a string")
	}
	if e, ok := report["runtimeError"].(map[string]any); ok {
		return nil, runtimeError(e)
	}
	return &Result{raw: raw}, nil
}

func runtimeError(value map[string]any) error {
	code, _ := value["code"].(string)
	message, _ := value["message"].(string)
	return &RuntimeError{Code: code, Message: message}
}

// FromReports restores separately saved JSON and HTML reports.
func FromReports(report map[string]any, html string) (*Result, error) {
	data, err := json.Marshal(map[string]any{"report": []any{report, html}, "runtimeError": nil})
	if err != nil {
		return nil, err
	}
	return Parse(data)
}

// SetJSONReport replaces the JSON report, validating it before changing the result.
func (r *Result) SetJSONReport(report map[string]any) error {
	next, err := FromReports(report, r.HTML())
	if err != nil {
		return err
	}
	r.raw["report"].([]any)[0] = next.JSONReport()
	return nil
}

// SetHTMLReport replaces the HTML report.
func (r *Result) SetHTMLReport(html string) { r.raw["report"].([]any)[1] = html }

// JSONReport returns the full JSON report.
func (r *Result) JSONReport() map[string]any { return r.raw["report"].([]any)[0].(map[string]any) }

// RawResults returns the full normalized runner envelope, including any extra fields.
func (r *Result) RawResults() map[string]any { return r.raw }

// Get reads a report property with dot notation. An empty path returns the report.
func (r *Result) Get(path string) any { return get(r.JSONReport(), path) }

// RawResult reads a runner-envelope property with dot notation.
func (r *Result) RawResult(path string) any { return get(r.raw, path) }

// ConfigSettings reads recorded settings. An empty path returns all settings.
func (r *Result) ConfigSettings(path string) any { return get(r.Get("configSettings"), path) }

// HTML returns the HTML report.
func (r *Result) HTML() string { return r.raw["report"].([]any)[1].(string) }

// SaveHTML overwrites a file without creating its parent directories.
func (r *Result) SaveHTML(path string) error { return os.WriteFile(path, []byte(r.HTML()), 0600) }

func get(value any, path string) any {
	if path == "" {
		return value
	}
	if object, ok := value.(map[string]any); ok {
		if v, exists := object[path]; exists {
			return v
		}
	}
	part, rest, more := strings.Cut(path, ".")
	var next any
	switch current := value.(type) {
	case map[string]any:
		next = current[part]
	case []any:
		index, err := strconv.Atoi(part)
		if err != nil || index < 0 || index >= len(current) {
			return nil
		}
		next = current[index]
	default:
		return nil
	}
	if more {
		return get(next, rest)
	}
	return next
}

// Score returns a percentage truncated like PHP, and false for missing/null scores.
func (r *Result) Score(category Category) (int, bool) {
	value, ok := r.Get("categories." + string(category) + ".score").(float64)
	return int(value * 100), ok
}

// Scores returns known categories with non-null scores, retaining real zeroes.
func (r *Result) Scores() map[Category]int {
	scores := map[Category]int{}
	for _, c := range []Category{Performance, Accessibility, BestPractices, SEO} {
		if value, ok := r.Score(c); ok {
			scores[c] = value
		}
	}
	return scores
}

// Audits returns all audit results.
func (r *Result) Audits() map[string]any { v, _ := r.Get("audits").(map[string]any); return v }

// Audit returns one audit or an error wrapping ErrAuditNotFound.
func (r *Result) Audit(name string) (map[string]any, error) {
	v, ok := r.Audits()[name].(map[string]any)
	if !ok || v == nil {
		return nil, fmt.Errorf("%w: %s", ErrAuditNotFound, name)
	}
	return v, nil
}

// AuditNames returns audit identifiers in sorted order.
func (r *Result) AuditNames() []string {
	names := make([]string, 0, len(r.Audits()))
	for name := range r.Audits() {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// BudgetResults returns audits whose identifiers end in -budget.
func (r *Result) BudgetResults() map[string]any {
	values := map[string]any{}
	for name, audit := range r.Audits() {
		if strings.HasSuffix(name, "-budget") {
			values[name] = audit
		}
	}
	return values
}

// Metric returns an audit's numeric value, nil when absent, or a missing-audit error.
func (r *Result) Metric(name string) (*float64, error) {
	audit, err := r.Audit(name)
	if err != nil {
		return nil, err
	}
	v, ok := audit["numericValue"].(float64)
	if !ok {
		return nil, nil
	}
	return &v, nil
}

// FormattedMetric returns the original display value, nil when absent, or an audit error.
func (r *Result) FormattedMetric(name string) (*string, error) {
	audit, err := r.Audit(name)
	if err != nil {
		return nil, err
	}
	v, ok := audit["displayValue"].(string)
	if !ok {
		return nil, nil
	}
	return &v, nil
}

// NetworkThrottlingWasEnabled reports the submitted flag, not a measurement.
func (r *Result) NetworkThrottlingWasEnabled() bool {
	return r.ConfigSettings("disableNetworkThrottling") != true
}

// CPUThrottlingWasEnabled reports the submitted flag, not a measurement.
func (r *Result) CPUThrottlingWasEnabled() bool {
	return r.ConfigSettings("disableCpuThrottling") != true
}

// FormFactor returns the recorded form factor.
func (r *Result) FormFactor() FormFactor {
	v, _ := r.ConfigSettings("formFactor").(string)
	return FormFactor(v)
}

// UserAgent returns the recorded user agent, or an empty string if absent.
func (r *Result) UserAgent() string { v, _ := r.ConfigSettings("emulatedUserAgent").(string); return v }

// Headers returns the recorded extra headers.
func (r *Result) Headers() map[string]any {
	v, _ := r.ConfigSettings("extraHeaders").(map[string]any)
	return v
}

// LighthouseVersion returns the engine version, or an empty string if absent.
func (r *Result) LighthouseVersion() string { v, _ := r.Get("lighthouseVersion").(string); return v }

// BenchmarkIndex returns the host CPU benchmark, preserving fractional values.
func (r *Result) BenchmarkIndex() (float64, bool) {
	v, ok := r.Get("environment.benchmarkIndex").(float64)
	return v, ok
}

// FirstContentfulPaintInMs returns first contentful paint in milliseconds.
func (r *Result) FirstContentfulPaintInMs() (*float64, error) {
	return r.Metric("first-contentful-paint")
}

// LargestContentfulPaintInMs returns largest contentful paint in milliseconds.
func (r *Result) LargestContentfulPaintInMs() (*float64, error) {
	return r.Metric("largest-contentful-paint")
}

// SpeedIndexInMs returns speed index in milliseconds.
func (r *Result) SpeedIndexInMs() (*float64, error) { return r.Metric("speed-index") }

// TotalBlockingTimeInMs returns total blocking time in milliseconds.
func (r *Result) TotalBlockingTimeInMs() (*float64, error) { return r.Metric("total-blocking-time") }

// TimeToInteractiveInMs returns the legacy interactive audit in milliseconds.
func (r *Result) TimeToInteractiveInMs() (*float64, error) { return r.Metric("interactive") }

// CumulativeLayoutShift returns the unitless layout shift metric.
func (r *Result) CumulativeLayoutShift() (*float64, error) {
	return r.Metric("cumulative-layout-shift")
}

// TotalPageSizeInBytes returns the total transferred size in bytes.
func (r *Result) TotalPageSizeInBytes() (*float64, error) { return r.Metric("total-byte-weight") }

// FormattedFirstContentfulPaint returns the display value for first contentful paint.
func (r *Result) FormattedFirstContentfulPaint() (*string, error) {
	return r.FormattedMetric("first-contentful-paint")
}

// FormattedLargestContentfulPaint returns the display value for largest contentful paint.
func (r *Result) FormattedLargestContentfulPaint() (*string, error) {
	return r.FormattedMetric("largest-contentful-paint")
}

// FormattedSpeedIndex returns the speed index display value.
func (r *Result) FormattedSpeedIndex() (*string, error) { return r.FormattedMetric("speed-index") }

// FormattedTotalBlockingTime returns the total blocking time display value.
func (r *Result) FormattedTotalBlockingTime() (*string, error) {
	return r.FormattedMetric("total-blocking-time")
}

// FormattedTimeToInteractive returns the legacy interactive display value.
func (r *Result) FormattedTimeToInteractive() (*string, error) {
	return r.FormattedMetric("interactive")
}

// FormattedCumulativeLayoutShift returns the original layout shift display string.
func (r *Result) FormattedCumulativeLayoutShift() (*string, error) {
	return r.FormattedMetric("cumulative-layout-shift")
}
