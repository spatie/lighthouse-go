---
title: Configuring a run
weight: 2
---

Pass options directly to `Run`. Here's an example where we set a custom user agent.

```go
func audit(ctx context.Context) error {
    result, err := lighthouse.Run(ctx, "https://example.com", lighthouse.UserAgent("my-custom-user-agent"))
    if err != nil {
        return err
    }
    fmt.Println(result.Scores())
    return nil
}
```

Import `context`, `fmt` and `github.com/spatie/lighthouse-go`. Pass options between the URL and the closing parenthesis of `Run`.

## Only run audits in certain categories

By default, Lighthouse will run audits of all categories. To only run the audits of certain categories, pass one or more categories you are interested in.

```go
result, err := lighthouse.Run(ctx, "https://example.com",
    lighthouse.Categories(lighthouse.BestPractices, lighthouse.SEO),
)
if err != nil {
    return err
}
fmt.Println(result.Scores())
```

The other categories are `Performance` and `Accessibility`.

## Skip certain audits

To lower Lighthouse's execution time, you can opt to skip audits by passing their names to `SkipAudits`.

```go
lighthouse.SkipAudits("is-on-https", "unused-javascript")
```

## Only run specific audits

You can opt to run only specific audits using `OnlyAudits`.

```go
lighthouse.OnlyAudits("is-on-https", "document-title")
```

You cannot use `SkipAudits` and `OnlyAudits` at the same time. Lighthouse validates this combination.

If you want to run a specific audit and an entire other category, call `Categories` after `OnlyAudits`.

```go
result, err := lighthouse.Run(ctx, "https://example.com",
    lighthouse.OnlyAudits("is-on-https"),
    lighthouse.Categories(lighthouse.SEO),
)
if err != nil {
    return err
}
fmt.Println(result.Audits())
```

## Customizing the user agent

To use a custom user agent, pass `lighthouse.UserAgent("my-custom-user-agent")`.

## Setting extra headers

You can specify headers that will be sent along with all requests.

```go
lighthouse.Headers(map[string]string{"MyExtraHeader": "value of the header"})
```


## Specifying the form factor

By default, Lighthouse will use a desktop profile to run audits. You can change this to mobile using `WithFormFactor`.

```go
result, err := lighthouse.Run(ctx, "https://example.com",
    lighthouse.WithFormFactor(lighthouse.Mobile),
    lighthouse.ScreenEmulation(lighthouse.Screen{
        Mobile: true, Width: 390, Height: 844, DeviceScaleFactor: 2,
    }),
)
if err != nil {
    return err
}
fmt.Println(result.Scores())
```

Screen emulation is disabled by default. Use `ScreenEmulation` alongside the mobile form factor to set the viewport.

## Enable throttling

By default, Lighthouse will not throttle CPU and connection speed. To enable throttling, use these options.

```go
lighthouse.ThrottleCPU(true, 4)
lighthouse.ThrottleNetwork(true)
```

The higher the CPU multiplier, the more throttling is applied. You'll find more information [in the Lighthouse docs](https://github.com/GoogleChrome/lighthouse/blob/main/docs/throttling.md#cpu-throttling). For precise control over modern Lighthouse throttling, set `throttlingMethod` in the full configuration below.

## Customize the Lighthouse configuration

To have fine-grained control of which options will be sent to Lighthouse, pass a map to `WithConfig`.

```go
config := lighthouse.DefaultLighthouseConfig()
config["settings"].(map[string]any)["locale"] = "nl"
result, err := lighthouse.Run(ctx, "https://example.com", lighthouse.WithConfig(config))
if err != nil {
    return err
}
fmt.Println(result.Scores())
```

`WithConfig` replaces the entire configuration. To start with the default options, call `DefaultLighthouseConfig()` as in the example above.

The defaults extend `lighthouse:default`, use all four categories, desktop form factor, JSON and HTML output, and no throttling or screen emulation.

## Customize the Chrome options

Under the hood, Lighthouse will run an instance of Chrome to run the audits. Customize the options given to chrome-launcher using `WithChromeOptions`.

```go
chrome := lighthouse.DefaultChromeOptions()
chrome["chromePath"] = "/path/to/chrome"
result, err := lighthouse.Run(ctx, "https://example.com", lighthouse.WithChromeOptions(chrome))
if err != nil {
    return err
}
fmt.Println(result.Scores())
```

`WithChromeOptions` replaces the entire options object. The default Chrome flags are `["--headless"]`. Unlike the PHP defaults, sandboxing stays enabled.

## Setting a timeout

By default, if Lighthouse takes more than 60 seconds it will be aborted. Adjust this with `Timeout`, using Go durations.

```go
result, err := lighthouse.Run(ctx, "https://example.com",
    lighthouse.Timeout(120*time.Second),
    lighthouse.MaxWaitForLoad(5*time.Second),
)
if err != nil {
    return err
}
fmt.Println(result.Scores())
```

`Timeout` covers the entire execution. `MaxWaitForLoad` controls only the page-load wait. Context cancellation also stops a run and returns the context error.
