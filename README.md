![Laravel Go LGPD Records](banners/laravel-go-lgpd-records.png)

# Laravel Go LGPD Records

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-lgpd-records?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-lgpd-records/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-lgpd-records/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-lgpd-records/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-lgpd-records?style=flat-square)](LICENSE.md)

LGPD records of processing activities (art. 37) for [Laravel for Go](https://go.laravel.com): the controller, the DPO (art. 41) and each processing activity, joined with the personal data declared on the [laravel-go-lgpd](https://github.com/jeffersongoncalves/laravel-go-lgpd) models it processes. `lgpd:ropa` prints or exports them, and `PrivacyPolicy` renders a privacy policy page from them (English or Portuguese).

Go port of [jeffersongoncalves/laravel-lgpd-records](https://github.com/jeffersongoncalves/laravel-lgpd-records).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-lgpd-records
```

```go
laravel.Options{
	Packages: []laravel.Package{
		lgpd.New(func(cfg *privacy.Config) { cfg.Models = ... }),
		lgpdrecords.New(), // lgpd_processing_activities migration + lgpd:ropa
	},
}
```

| Env | Default |
|---|---|
| `LGPD_CONTROLLER_NAME` | `APP_NAME` |
| `LGPD_CONTROLLER_DOCUMENT`, `LGPD_CONTROLLER_CONTACT` | |
| `LGPD_DPO_NAME`, `LGPD_DPO_EMAIL`, `LGPD_DPO_PHONE` | |

## Usage

```go
records := lgpdrecords.From(r)

records.Add(r, lgpdrecords.Activity{
	Name: "Customer support", Purpose: "Answer tickets", LegalBasis: lgpd.Contract,
	DataSubjects: []string{"Customers"},
	Models:       []string{"Customer"}, // its declared columns join the record
	Recipients:   []lgpdrecords.Recipient{{Name: "Zendesk", Role: "processor"}},
	InternationalTransfers: []lgpdrecords.Transfer{{Country: "United States", Mechanism: "standard_clauses"}},
	Retention:    "5 years",
})

ropa, err := records.Export(r)                                     // controller, DPO, activities
html, err := records.PrivacyPolicy(r, lgpdrecords.PtBR, "/privacy/requests") // <article class="lgpd-privacy-policy">
```

Serve the policy from a route (`web.HTML(html)` or inside your layout). Without a rights URL, the page points to the DPO.

```bash
your-app lgpd:ropa          # one line per activity
your-app lgpd:ropa --json
```

Errors come back as `error` (query errors). Differences from the PHP package: no Blade view (the page is built HTML, escaped), and activities are stored with `Add` (no admin screen).

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
