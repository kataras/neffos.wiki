Neffos is a cross-platform package.

The only requirement is the [Go Programming Language](https://golang.org/dl), version 1.13 and above.

```bash
$ go get github.com/kataras/neffos@latest
```

Or inside your `go.mod` file:

```bash
module your_project_name

go 1.13

require (
    github.com/kataras/neffos v0.0.14
)
```

## Troubleshooting

If you get a network error during installation please make sure you set a valid [GOPROXY environment variable](https://github.com/golang/go/wiki/Modules#are-there-always-on-module-repositories-and-enterprise-proxies).

```sh
go env -w GOPROXY=https://goproxy.cn,https://gocenter.io,https://goproxy.io,direct
```

## How to update

Here is the go-get command to get the latest and greatest neffos version. Master branch is usually stable enough.

```bash
$ go get github.com/kataras/neffos@master
```

Continue by reading our [[Getting Started]] tutorial.
