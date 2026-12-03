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

Install the Node dependencies in your application's working directory. Use `lighthouse.WorkingDirectory("/path/to/app")` if you run your Go binary from elsewhere.
