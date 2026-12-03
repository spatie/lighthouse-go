---
title: Differences from PHP
weight: 80
---

The PHP implementation is the behavior reference. The Rust port supplied lessons about current Lighthouse versions and process errors. The Go port keeps every PHP run setting and report operation, with these deliberate differences.

- `Run(ctx, url, options...)` validates configuration and runs the audit in one call. Use `New(url, options...)` followed by its `Run(ctx)` method to reuse a configuration. Fallible operations return errors. Durations replace integer seconds and milliseconds.
- Full Lighthouse and Chrome maps remain replaceable. Application-specific options use `func(*Config) error`. The PHP package has no models, jobs or profile classes requiring additional extension contracts.
- URLs must use HTTP or HTTPS. This does not protect against SSRF or access to private networks.
- Scores retain true zero values instead of PHP's accidental filtering. They truncate percentages like PHP, unlike Rust's rounding.
- Audit names are sorted because Go maps have no insertion order. Dot paths return nil for both absent and null values.
- Missing audits return `ErrAuditNotFound`. Missing numeric or display values within an existing audit return nil without an error. Formatted layout shift returns the original string. Benchmarks preserve fractional values.
- Screen emulation uses the correct Lighthouse `deviceScaleFactor` key, not PHP's `deviceScaleRatio` spelling. Current Lighthouse has four categories, not the five shown in older PHP docs.
- Node modules resolve from the application's working directory or `WorkingDirectory`, not from a package installation directory. Configuration is sent over stdin rather than process arguments.
- Both reports are generated from `lhr`, so custom output order does not lose JSON or HTML. Parse accepts saved PHP envelopes and JSON-string reports.
- Chrome cleanup runs on success and errors, with cooperative Unix cancellation and a two-second hard-kill grace period. Detached browser cleanup is not guaranteed on Windows or after forced termination. Use isolated workers for untrusted workloads.
- Legacy performance budgets require Lighthouse 11.7.1. The wrapper cannot restore audits removed by newer upstream versions.

Source references are [lighthouse-php](https://github.com/spatie/lighthouse-php) and [lighthouse-rust](https://github.com/spatie/lighthouse-rust). `testdata/example-com.json` is the original PHP example.com fixture and is covered by its MIT license.
