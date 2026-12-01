# BeepBoop

BeepBoop is two tiny cross-platform command-line tools that convert between text and binary. `t2b` turns text into its binary representation; `b2t` turns a binary string back into text. Both share one Go package.

## Requirements

Go 1.27 or newer.

## Install

Run `make build` to put `t2b` and `b2t` into `bin/`. On systems without make, run:

```
go build -o bin/t2b ./cmd/t2b
go build -o bin/b2t ./cmd/b2t
```

With Go 1.27 or newer, install the latest release directly:

```
go install github.com/hyrmn/BeepBoop/cmd/t2b@latest
go install github.com/hyrmn/BeepBoop/cmd/b2t@latest
```

The binaries land in the directory reported by `go env GOBIN` (or `$GOPATH/bin`). Note that `go install` is the modern form of the old `go get`: since Go 1.18, `go get` only manages dependencies and can no longer install binaries.

Prebuilt binaries for Linux, macOS, and Windows (amd64 and arm64) are attached to GitHub Releases whenever a `v*` tag is pushed.

## Usage

```
$ t2b Hi
01001000 01101001
```

```
$ t2b Hello World
01001000 01100101 01101100 01101100 01101111 00100000 01010111 01101111 01110010 01101100 01100100
```

```
$ b2t 01001000 01100101 01101100 01101100 01101111
Hello
```

```
$ b2t 0100100001100101011011000110110001101111
Hello
```

Notes:

- `b2t` accepts bits with or without spaces: all whitespace is stripped before decoding, and an encoded space (`00100000`) still decodes to a real space character.
- `t2b` encodes every byte, so multi-byte UTF-8 characters span several 8-bit groups, and `b2t` decodes bytes back exactly without UTF-8 validation.
- Both commands read stdin when called with no arguments: `echo Hello | t2b` prints `01001000 01100101 01101100 01101100 01101111`, and `echo 01001000 01101001 | b2t` prints `Hi`.
- `b2t` exits with code 1 and prints an error to stderr when the input contains characters other than 0/1 or when the bit count is not a multiple of 8.

## Development

The Makefile provides these targets: `build`, `test`, `fmt`, `vet`, and `clean`. Run `go test ./...` to execute the unit tests. CI runs the suite on every push and cross-compiles for linux, darwin, and windows on amd64 and arm64.

## License

Unlicense — released into the public domain. See <https://unlicense.org>.
