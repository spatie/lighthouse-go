# Changelog

## v0.1.1

- Add `Run(ctx, url, options...)` to validate configuration and run an audit in one call.
- Keep `New` for reusable configurations and simplify the documentation examples.

## v0.1.0

- Port Lighthouse's run configuration, scores, audits, performance metrics, saved reports, HTML export and legacy budgets to Go.
- Preserve full Lighthouse and Chrome configuration overrides with ordered options and application-defined configuration callbacks.
- Add context cancellation, typed process and runtime errors, stdin configuration and Chrome cleanup.
- Document PHP compatibility and upstream version differences, with the PHP documentation hierarchy and original report fixture.
