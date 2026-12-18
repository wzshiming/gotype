# gotype

Golang 源代码解析，像反射包一样使用

[![Build](https://github.com/wzshiming/gotype/actions/workflows/go.yml/badge.svg)](https://github.com/wzshiming/gotype/actions/workflows/go.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/wzshiming/gotype)](https://goreportcard.com/report/github.com/wzshiming/gotype)
[![Go Reference](https://pkg.go.dev/badge/github.com/wzshiming/gotype.svg)](https://pkg.go.dev/github.com/wzshiming/gotype)
[![GitHub license](https://img.shields.io/github/license/wzshiming/gotype.svg)](https://github.com/wzshiming/gotype/blob/master/LICENSE)

- [English](https://github.com/wzshiming/gotype/blob/master/README.md)
- [简体中文](https://github.com/wzshiming/gotype/blob/master/README_cn.md)

## 用法

``` golang
imp := gotype.NewImporter()

// 通过导入路径导入包 ...
scope, err := imp.Import("encoding/json", "")
if err != nil {
	panic(err)
}

// ... 或者直接解析源代码。
// scope, err := imp.ImportSource("example.com/demo", src)

marshal, _ := scope.ChildByName("Marshal")
fmt.Println(marshal.Declaration()) // func(v) (_, _)

decoder, _ := scope.ChildByName("Decoder")
decode, _ := decoder.MethodByName("Decode")
fmt.Println(decoder.Kind(), decode.Declaration()) // Struct func(v) (_)
```

[API 文档](https://pkg.go.dev/github.com/wzshiming/gotype)

更多示例：

- [example_test.go](https://github.com/wzshiming/gotype/blob/master/example_test.go)
- [cmd/pkgimport](https://github.com/wzshiming/gotype/blob/master/cmd/pkgimport/main.go)，生成一个重新导出另一个包的包的命令

## 开发

``` shell
# 运行测试
go test ./...

# 运行基准测试
go test -run '^$' -bench . -benchmem
```

大部分测试由 [testdata](https://github.com/wzshiming/gotype/tree/master/testdata) 中的文档注释驱动：
每一行由 `Key:"value"` 组成的注释，都是对其所描述的声明的断言。
支持的键请参阅 [testdata_test.go](https://github.com/wzshiming/gotype/blob/master/testdata_test.go)。

## 许可证

软件包根据MIT License。有关完整的许可证文本，请参阅[LICENSE](https://github.com/wzshiming/gotype/blob/master/LICENSE)。
