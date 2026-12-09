# Writing a rule

Mandatory for anyone (human or agent) who adds or changes a rule.

1. A new rule is three new entries and no existing file modified: `internal/reglas/<id>.go`, `internal/reglas/<id>_test.go` and, if the test needs files, `internal/reglas/testdata/<id>/`.
2. The rule id matches the file name (`<id>.go`) and the testdata folder.
3. Copy the pattern of `internal/reglas/nota-vacia.go` and its test. Tests use `revisarEjemplo` (testdata folder) or `revisarNotas` (temporary vault) with a short table: one case per behaviour, nothing more.
4. Unless there is a reason not to, skip notes under `08 Sistema/` and `10 Fuentes/` with `excluida(n)`, and report the file line of the problem (1 when it applies to the whole note; `lineaPropiedad` finds a frontmatter key).
5. Follow the contract in [`architecture.md`](architecture.md): deterministic, read-only, no global state except the registry.
6. Messages in English, short and actionable. Frontmatter property names and values stay as they appear in the vault.
7. No unrelated refactors and no new dependencies (neither `go.mod` nor `go.sum`).
8. Do not change `internal/reglas/registro.go`, `internal/boveda` or `internal/informe` unless the change is about them.
9. Before opening a PR: `gofmt -l .` prints nothing, and `go vet ./...` and `go test ./...` pass.
