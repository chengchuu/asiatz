# AsiaTZ

AsiaTZ is a dependency-free Go package for converting fixed-offset Asian local times to UTC.
Inputs and outputs use 24-hour `HH:mm` strings.

AsiaTZ performs clock-time arithmetic with documented fixed offsets. It does not use dates,
daylight-saving rules, or the IANA time-zone database.

## Installation

```bash
go get github.com/chengchuu/asiatz
```

AsiaTZ supports Go 1.19 and later.

## Usage

```go
package main

import (
	"fmt"
	"log"

	"github.com/chengchuu/asiatz"
)

func main() {
	utcTime, err := asiatz.ShanghaiToUTC("08:00")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(utcTime) // 00:00
}
```

Use `ToUTC` for another fixed offset, including offsets with whole-minute fractions:

```go
utcTime, err := asiatz.ToUTC(5.5, "05:30")
```

## Named conversions

| Location | Fixed offset | Function |
| --- | ---: | --- |
| Shanghai | UTC+08:00 | `ShanghaiToUTC` |
| Tokyo | UTC+09:00 | `TokyoToUTC` |
| Hong Kong | UTC+08:00 | `HongKongToUTC` |
| Singapore | UTC+08:00 | `SingaporeToUTC` |
| Taipei | UTC+08:00 | `TaipeiToUTC` |
| Seoul | UTC+09:00 | `SeoulToUTC` |
| Beijing | UTC+08:00 | `BeijingToUTC` |
| Dubai | UTC+04:00 | `DubaiToUTC` |
| Delhi | UTC+05:30 | `DelhiToUTC` |
| Jakarta | UTC+07:00 | `JakartaToUTC` |
| Bangkok | UTC+07:00 | `BangkokToUTC` |
| Pyongyang | UTC+09:00 | `PyongyangToUTC` |

Malformed times, out-of-range hours or minutes, and offsets that do not resolve to whole minutes
return an error. Valid conversions wrap across midnight and return only a UTC clock time; they do
not return a date.

## Documentation

- [Public website](https://chengchuu.github.io/asiatz/)
- [Executable examples](https://chengchuu.github.io/asiatz/examples/)
- [Generated API reference](https://chengchuu.github.io/asiatz/api/)
- [Go package documentation](https://pkg.go.dev/github.com/chengchuu/asiatz)

## Development

```bash
gofmt -w .
go mod tidy
go test ./...
go test -race ./...
go vet ./...
go build ./...
go run ./examples/basic
go run ./cmd/sitegen build
go run ./cmd/sitegen validate
go run ./cmd/sitegen preview
```

The generated GitHub Pages artifact is written to `dist/pages`, ignored by Git, and rebuilt in CI.
Do not edit generated Pages files by hand.

Project-maintenance conventions are documented in [AGENTS.md](AGENTS.md). The template-derived
identity checklist is retained in [guides/CUSTOMIZE.md](guides/CUSTOMIZE.md).

## Contributing

Bug reports and focused pull requests are welcome through the
[GitHub repository](https://github.com/chengchuu/asiatz).

## License

AsiaTZ is available under the [MIT License](LICENSE). Vendored website dependencies are documented
in [guides/THIRD_PARTY_NOTICES.md](guides/THIRD_PARTY_NOTICES.md).
