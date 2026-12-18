# `vetconfig` adapters

Adapters that make linters usable in [`vetconfig`](https://pkg.go.dev/fillmore-labs.com/vetconfig) suites with
compiled-in configuration. Each adapter is a separate Go module:

- Staticcheck ([staticcheck.dev](https://staticcheck.dev)): [`staticcheck`](staticcheck/README.md) (`SA*`, `S1*`, `ST*`,
  `QF*`).
- `revive` ([revive.run](https://revive.run)): [`revive`](revive/README.md)
- NilAway ([`uber-go/nilaway`](https://github.com/uber-go/nilaway)): [`nilaway`](nilaway/README.md)

## Links

- [`vetconfig`](https://pkg.go.dev/fillmore-labs.com/vetconfig)
- [Introductory blog post](https://blog.fillmore-labs.com/posts/static-analysis-1/)

## License

Licensed under the Apache License 2.0. See [LICENSE](LICENSE) for details.
