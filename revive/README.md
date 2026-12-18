# `revive` adapter

Adapts the [`revive`](https://revive.run) linter for `vetconfig` suites. Configuration is compiled in, source files are
read through [`analysis.Pass.ReadFile`](https://pkg.go.dev/golang.org/x/tools/go/analysis#Pass.ReadFile) and the Go
version comes from the package's module, so it works hermetically with `GOEXPERIMENT=vetfiles`.

## Configuration

Add to `vetconfig.yaml`:

```yaml
analyzers:
  revive:
    pkg: fillmore-labs.com/vetconfig/adapters/revive
    settings:
      rules:
        atomic:
        dot-imports:
          exclude: [TEST]
        early-return:
          arguments:
            - allow-jump: true
        argument-limit:
          severity: error
          arguments: [4]
```

Then run `go generate` (the `-get` flag of `vetconfig` fetches the adapter module).

| Setting                   | Description                                                                  |
| ------------------------- | ---------------------------------------------------------------------------- |
| `rules`                   | Map of rule name to optional `arguments`, `severity`, `disabled`, `exclude`. |
| `enable-all-rules`        | Enable all rules. Not combinable with `enable-default-rules`.                |
| `enable-default-rules`    | Enable revive's default rules in addition to `rules`.                        |
| `confidence`              | Minimum confidence of reported failures (default `0.8`).                     |
| `severity`                | Default severity, `warning` or `error`.                                      |
| `ignore-generated-header` | Also lint files with a `Code generated` header.                              |
| `go-version`              | Override the Go language version of the module.                              |
| `directives`              | Map of directive name to `severity`.                                         |

Without `rules` and `enable-all-rules`, revive's default rule set is used. Rule `arguments` are those documented in
[revive's rule descriptions](https://revive.run/r/); integral numbers are passed as integers.

## Unsupported rules

Revive type-checks packages itself using the default importer, which reads compiled export data from `GOROOT` and the
build cache. That violates the hermetic execution required by `GOEXPERIMENT=vetfiles` (`-debug-vethermetic`). The
following rules are therefore not available:

`context-keys-type`, `epoch-naming`, `errorf`, `inefficient-map-lookup`, `modifies-value-receiver`, `range-val-address`,
`string-of-int`, `time-equal`, `time-naming`, `unexported-return`, `unhandled-error`, `var-declaration`.

Configuring one of them (unless `disabled: true`) fails with an `UnsupportedRuleError`; they are silently left out of
`enable-all-rules` and `enable-default-rules`. Many of them are covered by
[`staticcheck`](https://pkg.go.dev/fillmore-labs.com/vetconfig/adapters/staticcheck) (for example `ST1003`, `SA1015`) or
[`errortype`](https://pkg.go.dev/fillmore-labs.com/errortype#readme-vetconfig).

## Enabling

```text
// go.vet
enable ./... example.com/myrepo/internal/vet.Suite[*]
```

The analyzer is named `revive` and runs all configured rules; individual rules cannot be toggled through `go.vet`.

> [!NOTE]
>
> Revive rule instances are process-global. Use one `revive` entry per suite package.
