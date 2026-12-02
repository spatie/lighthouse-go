---
title: Introduction
weight: 1
---

[Google Lighthouse](https://developer.chrome.com/docs/lighthouse/overview/) is an open-source, automated tool for improving the quality of web pages. It has audits for performance, accessibility, best practices, SEO and more.

This package makes it easy to run Lighthouse using Go. Here's how to get the scores of the four categories of audits that current Lighthouse offers.

```go
run, err := lighthouse.New("https://example.com")
if err != nil {
    return err
}
result, err := run.Run(ctx)
if err != nil {
    return err
}
scores := result.Scores()
// Example: map[accessibility:92 best-practices:100 performance:100 seo:91]
```

Import `github.com/spatie/lighthouse-go` as `lighthouse`. Examples inside a function use a `context.Context` named `ctx` and return errors to the caller.

It's easy to configure various options.

```go
run, err := lighthouse.New("https://example.com",
    lighthouse.UserAgent("My user agent"),
    lighthouse.Headers(map[string]string{"MyExtraHeader": "HeaderValue"}),
    lighthouse.Categories(lighthouse.Performance, lighthouse.Accessibility),
    lighthouse.ThrottleCPU(true, 4),
)
```

Here's how you can get the results of an audit.

```go
audit, err := result.Audit("first-contentful-paint")
// Includes id, title, score, numericValue, numericUnit and displayValue.
```

You can also write a full HTML report to disk with `result.SaveHTML("report.html")`.

Start with [requirements](requirements.md) and [installation and setup](installation-setup.md), then [generate your first report](usage/generating-your-first-report.md). The [Go differences](go-differences.md) page describes deliberate differences from PHP and upstream version constraints.
