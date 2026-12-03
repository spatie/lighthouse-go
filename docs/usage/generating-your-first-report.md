---
title: Generating your first report
weight: 1
---

With the package installed, this is how you can run Lighthouse.

```go
func audit(ctx context.Context) error {
    result, err := lighthouse.Run(ctx, "https://example.com")
    if err != nil {
        return err
    }
    fmt.Println(result.Scores())
    return nil
}
```

Import `context`, `fmt` and `github.com/spatie/lighthouse-go`. `Run` validates the URL and options, runs Lighthouse and returns either the result or an error.

You can use `result.Scores()` to get scores of the four categories Lighthouse runs audits for. It returns a `map[lighthouse.Category]int` with percentages, such as performance 100, accessibility 92, best-practices 100 and SEO 91. Scores depend on the page, browser and machine.

Here's how you can get the results of an audit.

```go
audit, err := result.Audit("first-contentful-paint")
if err != nil {
    return err
}
fmt.Println(audit["numericValue"], audit["displayValue"])
```

To get the results of all audits, call `result.Audits()`. Use `result.AuditNames()` for their sorted identifiers.
