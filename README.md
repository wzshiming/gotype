# gotype

Golang source code parsing, usage like reflect package

[![Build](https://github.com/wzshiming/gotype/actions/workflows/go.yml/badge.svg)](https://github.com/wzshiming/gotype/actions/workflows/go.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/wzshiming/gotype.svg)](https://pkg.go.dev/github.com/wzshiming/gotype)
[![GitHub license](https://img.shields.io/github/license/wzshiming/gotype.svg)](https://github.com/wzshiming/gotype/blob/master/LICENSE)

- [English](https://github.com/wzshiming/gotype/blob/master/README.md)
- [简体中文](https://github.com/wzshiming/gotype/blob/master/README_cn.md)

## Usage

``` golang
imp := gotype.NewImporter()

// Import a package by its import path ...
scope, err := imp.Import("encoding/json", "")
if err != nil {
	panic(err)
}

// ... or parse source code directly.
// scope, err := imp.ImportSource("example.com/demo", src)

marshal, _ := scope.ChildByName("Marshal")
fmt.Println(marshal.Declaration()) // func(v) (_, _)

decoder, _ := scope.ChildByName("Decoder")
decode, _ := decoder.MethodByName("Decode")
fmt.Println(decoder.Kind(), decode.Declaration()) // Struct func(v) (_)
```

[API Documentation](https://pkg.go.dev/github.com/wzshiming/gotype)

More examples:

- [example_test.go](https://github.com/wzshiming/gotype/blob/master/example_test.go)
- [cmd/pkgimport](https://github.com/wzshiming/gotype/blob/master/cmd/pkgimport/main.go), a command that generates a package re-exporting another one

## Development

``` shell
# Run the tests
go test ./...

# Run the benchmarks
go test -run '^$' -bench . -benchmem
```

Most tests are driven by the doc comments in [testdata](https://github.com/wzshiming/gotype/tree/master/testdata):
each comment line made of `Key:"value"` pairs is an assertion about the declaration it documents.
See [testdata_test.go](https://github.com/wzshiming/gotype/blob/master/testdata_test.go) for the supported keys.

## License

Licensed under the MIT License. See [LICENSE](https://github.com/wzshiming/gotype/blob/master/LICENSE) for the full license text.
