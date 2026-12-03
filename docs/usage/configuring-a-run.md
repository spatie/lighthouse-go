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

Import `context`, `fmt` and `github.com/spatie/lighthouse-go`. The following examples belong inside a function returning `error`. Options apply in order. Application maps are copied before execution.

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

The other categories are `Performance` and `Accessibility`. Unknown category values return an error. Use `lighthouse.Category(value)` to convert a string before passing it to `Categories`.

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

Headers and report data can contain credentials. Do not log reports, configuration or Node diagnostics indiscriminately. Input is passed over stdin, not in process arguments or a shell command.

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

Form factor and screen emulation are separate. Emulation is disabled by default. `ScreenEmulation` replaces its settings. Zero dimensions leave Lighthouse's defaults in place. `DeviceScaleFactor` uses Lighthouse's actual setting name, correcting the PHP `deviceScaleRatio` spelling.

## Enable throttling

By default, Lighthouse will not throttle CPU and connection speed. To enable throttling, use these options.

```go
lighthouse.ThrottleCPU(true, 4)
lighthouse.ThrottleNetwork(true)
```

The higher the CPU multiplier, the more throttling is applied. Pass zero to leave the multiplier unchanged. You'll find more information [in the Lighthouse docs](https://github.com/GoogleChrome/lighthouse/blob/main/docs/throttling.md#cpu-throttling).

Pass `false` to disable either flag. Enabling CPU throttling selects `throttlingMethod: "simulate"`. Disabling it does not reset that method. Network throttling changes only the flag, matching PHP. Modern Lighthouse uses `throttlingMethod` for actual behavior. Use full configuration for exact simulation control.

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

This replaces the entire configuration, not just settings. Defaults extend `lighthouse:default`, select the four categories, desktop form factor, JSON and HTML output, no throttling, `throttlingMethod: "provided"` and disabled screen emulation. `DefaultLighthouseConfig()` returns a fresh map.

Configuration must be JSON-serializable and settings must be an object. Lighthouse validates its own schema. The wrapper returns both JSON and HTML even when your custom `output` omits JSON or reorders formats.

You can also write an `Option`, a `func(*lighthouse.Config) error`, to supply application-specific configuration. There are no fixed profile classes or global registrations to replace.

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

This replaces the entire options object. Defaults are `{"chromeFlags": ["--headless"]}`. Sandboxing is not disabled automatically.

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

`Timeout` covers the entire execution. `MaxWaitForLoad` controls only Lighthouse's page-load wait. Zero uses its default. Context cancellation also stops a run. Use `errors.Is(err, context.DeadlineExceeded)` and `errors.Is(err, context.Canceled)` to distinguish these outcomes.

On Unix the runner gets SIGTERM and has up to two seconds to close Chrome before Go kills Node. Windows falls back to terminating Node, so detached Chrome may require external cleanup. A hung Node or interrupted Chrome startup can also leave detached Chrome processes. Run audits in isolated workers when cleanup must be guaranteed. This package is not an SSRF filter. Restrict reachable destinations when auditing untrusted URLs.

## Handling errors

`Run` returns validation and option errors, context errors, `*ProcessError` with the original launch or exit error and stderr, JSON decoding errors, or `*RuntimeError` with Lighthouse's code and message. Use `errors.As` for typed failures. `Parse` also validates saved envelopes and reports runtime errors.

## Reusing a configuration

Use `New` when you need to audit the same URL more than once with the same options. Check its validation error once, then call the configured run's `Run(ctx)` method for each audit. Configured runs are immutable and safe for concurrent calls. Use the package-level `Run` for a single audit.

Set `NodeBinary("/path/to/node")` to replace the Node executable and `WorkingDirectory("/path/to/app")` to select Node module resolution and relative Chrome paths.
