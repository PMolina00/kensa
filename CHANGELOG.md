# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.1.0] - 2026-12-09

First public release. kensa is a read-only command-line linter for an Obsidian
vault: it scans a folder of Markdown notes and reports problems in frontmatter,
wikilinks, note names, dates and tasks with 11 independent rules, in text or
JSON, without ever writing to the vault. It checks the layout of its author's
vault (see `docs/vault-conventions.md`); `--rule` selects the rules to run.

### Added

- 11 rules: `enlace-roto`, `estado-invalido`, `fecha-formato`,
  `frontmatter-ausente`, `nombre-duplicado`, `nombre-invalido`,
  `nota-huerfana`, `nota-vacia`, `propiedades-por-tipo`, `tarea-formato` and
  `tipo-invalido`.
- Text and JSON output, `--summary`, `--rule` and repeatable `--folder`
  filters, and exit codes 0 (clean), 1 (warnings) and 2 (usage or read error).
- `-h`/`--help` prints the full help (flags, exit codes) to stdout and exits 0.
- `--version`; release binaries report the tag, `go install` reports the
  module version.
- English aliases `--format`, `--rule`, `--folder` and `--summary` for the
  Spanish flags, which keep working unchanged; `text` is accepted as an alias
  of the `texto` format value.
- Demo vault in `examples/vault` and a recorded demo GIF.
- Release workflow: pushing a `v*` tag runs the tests, builds static binaries
  for linux, darwin and windows (amd64, arm64), and publishes a GitHub release
  with archives and a `SHA256SUMS` file.
- `staticcheck` in CI; issue templates.

### Changed

- The total line uses the singular for one warning (`Total: 1 warning`).
- A vault path that does not exist or is not a folder gives a clear English
  message that names the path (exit code 2), instead of the raw OS error.
- An empty note is reported only by `nota-vacia`; `frontmatter-ausente` and
  `nota-huerfana` no longer repeat the same problem.

[Unreleased]: https://github.com/PMolina00/kensa/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/PMolina00/kensa/releases/tag/v0.1.0
