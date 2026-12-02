---
title: Working with results
weight: 3
---

Running Lighthouse returns a `*lighthouse.Result`. On this page, we'll cover the methods you can call on it.

## Getting the category scores

You can use `Scores()` to get scores of the four categories Lighthouse runs audits for. Use `Score(category)` for one category.

```go
scores := result.Scores()
accessibility, available := result.Score(lighthouse.Accessibility)
```

Scores are integer percentages truncated like PHP, not rounded like the Rust port. Real zero scores are retained. Missing and null scores are omitted from the map, and return `available == false` from `Score`.

## Getting audit results

Lighthouse will run various audits on your website. You can learn more about the meaning of each audit in [the Lighthouse docs](https://developer.chrome.com/docs/lighthouse/overview).

```go
names := result.AuditNames()
audit, err := result.Audit("first-contentful-paint")
audits := result.Audits()
```

`Audit` returns a `map[string]any`, or an error wrapping `lighthouse.ErrAuditNotFound` for a missing or null audit. `AuditNames` sorts identifiers alphabetically. `Audits` returns nil if no audits are present.

## Performance metrics convenience methods

There are a few convenience methods to get the most interesting performance metrics. Those ending in `InMs` return milliseconds.

- `FirstContentfulPaintInMs()`
- `LargestContentfulPaintInMs()`
- `SpeedIndexInMs()`
- `TotalBlockingTimeInMs()`
- `TimeToInteractiveInMs()`
- `CumulativeLayoutShift()`
- `TotalPageSizeInBytes()`

Some have equivalents returning a formatted string such as `1.3 s`.

- `FormattedFirstContentfulPaint()`
- `FormattedLargestContentfulPaint()`
- `FormattedSpeedIndex()`
- `FormattedTotalBlockingTime()`
- `FormattedTimeToInteractive()`
- `FormattedCumulativeLayoutShift()`

Numeric methods return `(*float64, error)` and formatted methods return `(*string, error)`. A missing audit returns an error. An existing audit without the value returns nil without an error. A pointer to zero is a real measurement. Cumulative layout shift is unitless, and its formatted value is the original string. Time to interactive is a legacy, unscored audit whose availability depends on your Lighthouse version.

```go
milliseconds, err := result.FirstContentfulPaintInMs()
if err != nil {
    return err
}
if milliseconds != nil {
    fmt.Println(*milliseconds)
}
```

`Metric(name)` and `FormattedMetric(name)` offer the same behavior for any audit.

## Getting the configuration used to generate the result

The result contains the settings used to run Lighthouse. Use dot notation for nested values.

```go
settings := result.ConfigSettings("")
width := result.ConfigSettings("screenEmulation.width")
```

There are also convenience methods for interesting settings.

- `FormFactor()` returns `Desktop`, `Mobile` or the recorded custom value
- `UserAgent()` returns the recorded string, or an empty string
- `Headers()` returns recorded extra headers
- `NetworkThrottlingWasEnabled()` returns a boolean
- `CPUThrottlingWasEnabled()` returns a boolean

Absent disable flags count as enabled, matching PHP. The flags reflect submitted configuration, not independently measured throttling behavior.

## Getting the raw results

To get everything returned by the wrapper, use `RawResults()`. Successful live runs return `report: [json, html]` and `runtimeError: null`.

```go
raw := result.RawResults()
version := result.RawResult("report.0.lighthouseVersion")
score := result.Get("categories.accessibility.score")
jsonReport := result.JSONReport()
```

`Get`, `RawResult` and `ConfigSettings` accept an empty path for the entire corresponding value. Paths support objects and array indexes, with exact object keys taking precedence. Missing paths and JSON null both return nil. For a presence distinction, inspect the corresponding map with Go's two-value lookup.

Reports use standard JSON types, including float64 numbers. Returned maps and slices belong to the result. Mutations change it, so do not mutate them concurrently with reads or replace the envelope's report slots with incompatible types.

## Getting the benchmark index

Lighthouse computes a benchmark index as a rough approximation of the host device's CPU performance. `BenchmarkIndex()` returns `(float64, bool)` so fractional values are preserved and absent values are distinguishable. `LighthouseVersion()` returns the engine version.

## Restoring saved reports

`Parse(data)` accepts a serialized runner envelope, including older PHP envelopes with extra fields and JSON strings in `report[0]`. `FromReports(jsonReport, htmlReport)` accepts separately stored reports. Both validate the report shape and return runtime errors recorded in it.

Use `SetJSONReport(report)` and `SetHTMLReport(html)` to replace stored reports. The JSON setter returns an error and leaves the result unchanged when validation fails. Construct a result with `FromReports(map[string]any{}, "")` rather than a zero-value `Result`.
