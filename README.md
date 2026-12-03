# Run Google Lighthouse using Go

[![Latest version](https://img.shields.io/github/v/release/spatie/lighthouse-go?style=flat-square)](https://github.com/spatie/lighthouse-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/lighthouse-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/lighthouse-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/lighthouse-go.svg)](https://pkg.go.dev/github.com/spatie/lighthouse-go)

[Google Lighthouse](https://developer.chrome.com/docs/lighthouse/overview/) audits the performance, accessibility, best practices and SEO of web pages. This package lets you run it from Go, read scores and audit results, and save HTML reports.

## Support us

[<img src="https://spatie.be/github-ad-image/lighthouse-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/lighthouse-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27+, Node.js 22.19+ and Chrome or Chromium.

```sh
go get github.com/spatie/lighthouse-go@v0.1.0
npm install lighthouse@13 chrome-launcher@1
```

Install the Node dependencies in your application's working directory, or set `lighthouse.WorkingDirectory(path)`.

## Usage

```go
import (
    "context"
    "log"

    "github.com/spatie/lighthouse-go"
)

func main() {
    run, err := lighthouse.New("https://example.com",
        lighthouse.Categories(lighthouse.Performance, lighthouse.Accessibility),
    )
    if err != nil {
        log.Fatal(err)
    }
    result, err := run.Run(context.Background())
    if err != nil {
        log.Fatal(err)
    }
    log.Println(result.Scores())
    if err := result.SaveHTML("report.html"); err != nil {
        log.Fatal(err)
    }
}
```

## Documentation

All documentation is available [on our documentation site](https://spatie.be/docs/lighthouse-go/v1/introduction).

## Testing

```sh
go test -race ./...
```

The suite includes the PHP package's saved report and optional real-browser tests. Run `go vet ./...` and `staticcheck ./...` for static checks. See [testing](docs/testing.md) for tool installation and running Lighthouse locally. CI tests Linux, macOS and Windows, plus real Lighthouse 13 and Lighthouse 11 budget audits on Linux.

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/lighthouse-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
