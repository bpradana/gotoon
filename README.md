# TOON (Token-Oriented Object Notation)

TOON is a compact, human-friendly serialization format designed for Large Language Model (LLM) workflows. Compared to JSON it can reduce token usage by 30–60% for tabular data, while still round-tripping standard JSON types with deterministic semantics.

## Features

- Full encoder/decoder with strict-mode validation
- Lossless normalization of JSON-compatible data (including big integers)
- Support for TOON struct tags (`toon:"field,omitempty"`)
- Delimiter-aware tabular arrays (comma, pipe, or tab delimiters)
- Extensive test suite covering primitives, arrays, nested scopes, and struct handling

## Installation

```bash
go get github.com/bpradana/gotoon
```

## Quick Start

### Encoding

```go
package main

import (
    "fmt"

    "github.com/bpradana/gotoon"
)

type User struct {
    ID     int    `toon:"id"`
    Name   string `toon:"name"`
    Active bool   `toon:"active"`
}

func main() {
    payload := struct {
        Users []User `toon:"users"`
        Count int    `toon:"count"`
    }{
        Users: []User{{ID: 1, Name: "Ada", Active: true}},
        Count: 1,
    }

    doc, err := gotoon.MarshalString(payload, gotoon.WithLengthMarkers(true))
    if err != nil {
        panic(err)
    }

    fmt.Println(doc)
}
```

Output:

```
users[#1]{id,name,active}:
  1,Ada,true
count: 1
```

### Decoding

```go
var result struct {
    Users []User `toon:"users"`
    Count int    `toon:"count"`
}

if err := gotoon.UnmarshalString(doc, &result); err != nil {
    panic(err)
}

fmt.Println(result.Count)
```

## API Overview

The public API is intentionally small:

- **Encoding**: `gotoon.Marshal`, `gotoon.MarshalString`, with options `WithIndent`, `WithArrayDelimiter`, `WithDocumentDelimiter`, `WithLengthMarkers`, `WithTimeFormatter`.
- **Decoding**: `gotoon.Decode`, `gotoon.DecodeString`, `gotoon.Unmarshal`, `gotoon.UnmarshalString`, with options `WithStrictMode`, `WithDecoderIndent`, `WithDecoderDocumentDelimiter`.
- **Helpers**: `gotoon.Object`, `gotoon.Field`, `gotoon.NewObject` for ordered mappings when you need explicit control over field order.

See the examples directory for runnable samples covering mixed arrays, delimiter overrides, strict mode diagnostics, and normalization.

## Specification Alignment

Behaviour is aligned with the working draft stored in [`docs/SPEC.md`](docs/SPEC.md). Notable rules implemented:

- **Normalization**: NaN, +-Inf → `null`, `-0` → `0`, Date → ISO 8601, integers beyond IEEE-754 safe range emit quoted decimal strings.
- **Strings**: only `\`, `"`, `\n`, `\r`, `\t` escapes are valid; unsafe delimiters force quoting.
- **Tabular arrays**: `key[N]{fields}` layout, enforcing row width/length in strict mode.
- **List arrays**: `key[N]:` followed by `-` items, supporting nested objects/arrays with indentation-based scope.

## Testing

All tests must pass before changes are merged:

```bash
go test ./...
go test -cover ./...
```

The suite is grouped by feature (`primitive_test.go`, `array_test.go`, `struct_test.go`) and covers regressions such as precision of large integers, nested delimiter scopes, and object list items whose first field is an array.

## Project Layout

- `encoder.go`, `decoder.go` – main encode/decode logic
- `normalize.go`, `model.go` – normalization pipeline types
- `internal/format`, `internal/parse` – shared quoting and parsing utilities
- `structmeta.go` – reflection metadata/cache for struct support
- `errors.go` – consistent, line-aware diagnostic helpers
- `examples/` – runnable examples demonstrating API usage

## License

MIT License © 2025
