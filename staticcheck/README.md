# Staticcheck adapter

Adapts [Staticcheck](https://staticcheck.dev) (`SA*`, `S1*`, `ST*`, `QF*`) for `vetconfig` suites. Configuration is
compiled in instead of being read from `staticcheck.conf`, so it works hermetically with `GOEXPERIMENT=vetfiles`.
`unused` (U1000) is not included.

## Configuration

Add to `vetconfig.yaml`:

```yaml
analyzers:
  staticcheck:
    pkg: fillmore-labs.com/vetconfig/adapters/staticcheck
    settings:
      checks:
        - all
        - -ST1000
        - -ST1012
      initialisms: [ID, URL, K8S]
      dot-import-whitelist: [fmt]
      http-status-code-whitelist: ["200", "400"]
```

Then run `go generate` (the `-get` flag of `vetconfig` fetches the adapter module).

| Setting                      | Description                                       |
| ---------------------------- | ------------------------------------------------- |
| `checks`                     | Ordered check patterns, default `inherit`.        |
| `initialisms`                | Initialisms accepted by `ST1003`.                 |
| `dot-import-whitelist`       | Packages allowed to be dot-imported (`ST1001`).   |
| `http-status-code-whitelist` | HTTP status codes allowed as literals (`ST1013`). |

### Check patterns

Patterns are applied in order:

- `all` – every check; `default` / `inherit` – the checks Staticcheck enables by default.
- `SA*` – prefix match; `ST1003` – a single check.
- A leading `-` removes the matching checks, for example `-ST1000`.

A pattern matching nothing fails with an `UnknownCheckError`.

## Enabling

```text
// go.vet
enable ./... example.com/myrepo/internal/vet.Suite[*]
```

Single checks can be disabled with `disable ./... example.com/myrepo/internal/vet.Suite[ST1003]`.

> [!NOTE]
>
> The adapter updates a process-global Staticcheck configuration. Use one `staticcheck` entry per suite package.
