---
title: Saving an HTML report
weight: 4
---

Lighthouse can generate a nicely formatted HTML report with the scores and results of all audits.

```go
result, err := run.Run(ctx)
if err != nil {
    return err
}
if err := result.SaveHTML("report.html"); err != nil {
    return err
}
```

This is how that report looks in the browser. The screenshot is from the original PHP documentation, and current Lighthouse versions may look different.

![Lighthouse HTML report](/docs/lighthouse-go/v1/images/report.jpg)

To get the HTML without saving it to a file, call `result.HTML()`.

`SaveHTML` overwrites the file and returns filesystem errors. It does not create missing parent directories. New files use owner-only permissions on systems that support them because reports can contain private page content.
