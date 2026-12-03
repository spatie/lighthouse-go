---
title: Using performance budgets
weight: 5
---

Lighthouse 11 has an interesting feature where you can specify so-called budgets. You can, for example, specify the maximum amount of time for the time-to-interactive metric, or the maximum amount, measured in KB, of JavaScript your page may contain.

Lighthouse 12 removed this feature. Install `lighthouse@11.7.1` instead of Lighthouse 13 when you need budget audits. Prefer current Lighthouse for applications that do not need this legacy feature.

You can learn more in [Use Lighthouse for performance budgets at web.dev](https://web.dev/articles/use-lighthouse-for-performance-budgets).

You can pass your performance budget as a list of JSON objects to `Budgets`.

```go
result, err := lighthouse.Run(ctx, "https://example.com",
    lighthouse.Budgets([]map[string]any{{
        "timings": []any{
            map[string]any{"metric": "interactive", "budget": 5000},
        },
        "resourceSizes": []any{
            map[string]any{"resourceType": "script", "budget": 170},
        },
    }}),
)
if err != nil {
    return err
}
fmt.Println(result.BudgetResults())
```

In the [HTML report](saving-an-html-report.md), you can see the results of your budget. The screenshot below comes from the PHP documentation.

![Lighthouse budget report](/docs/lighthouse-go/v1/images/budget.jpg)

Get the budget results by calling `result.BudgetResults()`. The map contains audits whose identifiers end with `-budget`, typically `performance-budget` and `timing-budget`. Each audit retains its full JSON fields, including `details`, `headings` and `items`. It is empty when there are no budget audits.
