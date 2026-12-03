---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Format code with `gofmt -w .`.

For additional static checks, install Staticcheck and run it from the module root:

```sh
go install honnef.co/go/tools/cmd/staticcheck@v0.8.2
staticcheck ./...
```

The default suite needs no browser or Node installation. It checks saved PHP reports, zero/null scores, metrics, error handling, option composition and report restoration.

For real integration tests, install Lighthouse and chrome-launcher, then set the dependency directory.

```sh
npm install lighthouse@13.7.0 chrome-launcher@1
LIGHTHOUSE_NODE_DIR="$PWD" go test -race -count=1 -v ./...
```

Set `CHROME_PATH` if Chrome is not detected. In an isolated Linux CI container that cannot use Chrome sandboxing, explicitly set `LIGHTHOUSE_NO_SANDBOX=1`. This is a test-only switch, not a production default.

The real tests audit a local HTTP server that requires the configured user agent and headers. They check JSON plus HTML with custom output settings, unreachable-page runtime errors, process failures and deadlines. The legacy run also checks actual budget audit results. CI runs Lighthouse 13.7.0 and 11.7.1 against a freshly installed Chrome.
