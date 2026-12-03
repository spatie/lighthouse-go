---
title: Installation & setup
weight: 4
---

You can install the package via Go modules.

```sh
go get github.com/spatie/lighthouse-go@v0.1.1
```

This package relies on the `lighthouse` and `chrome-launcher` JavaScript packages being available on your system. Install them in your application directory.

```sh
npm install lighthouse@13 chrome-launcher@1
```

Chrome or Chromium should also be available on the server. Set `CHROME_PATH` to its executable when chrome-launcher cannot find it, or pass `chromePath` in `WithChromeOptions`.

Node resolves packages from the process working directory by default. Use `lighthouse.WorkingDirectory("/path/to/app")` when running your Go binary from elsewhere. Installing this Go module does not install Node dependencies or Chrome. Global npm packages are not automatically resolved.

Chrome sandboxing stays enabled. If an isolated CI container requires `--no-sandbox`, add it explicitly through `WithChromeOptions`. Do not disable sandboxing for untrusted pages on a shared host.
