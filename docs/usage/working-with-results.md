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

Scores are integer percentages. Missing and null scores are omitted. A zero score remains in the map.

## Getting audit results

Lighthouse will run various audits on your website. You can learn more about the meaning of each audit in [the Lighthouse docs](https://developer.chrome.com/docs/lighthouse/overview).

```go
names := result.AuditNames()
audit, err := result.Audit("first-contentful-paint")
audits := result.Audits()
```

`Audit` returns a map, or an error wrapping `lighthouse.ErrAuditNotFound` if the audit is missing. Use `AuditNames` for all audit names and `Audits` for all results.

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

Numeric methods return `(*float64, error)` and formatted methods return `(*string, error)`. A missing audit returns an error. An existing audit without a value returns nil. Time to interactive is only available in older Lighthouse versions.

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


## Getting the raw results

To get the raw results returned from Lighthouse, use `RawResults()`. Use `RawResult` with a dot-separated key to retrieve one value.

```go
raw := result.RawResults()
version := result.RawResult("report.0.lighthouseVersion")
score := result.Get("categories.accessibility.score")
jsonReport := result.JSONReport()
```


## Getting the benchmark index

Lighthouse computes a benchmark index as a rough approximation of the host device's CPU performance. `BenchmarkIndex()` returns the value and a boolean indicating whether it is available.
