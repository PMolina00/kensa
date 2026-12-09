# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- `-h`/`--help` prints the full help (flags, exit codes) to stdout and exits 0.
- `--version`.
- English aliases `--format`, `--rule`, `--folder` and `--summary` for the
  Spanish flags, which keep working unchanged; `text` is accepted as an alias
  of the `texto` format value.

### Changed

- The total line uses the singular for one warning (`Total: 1 warning`).
- A vault path that does not exist or is not a folder gives a clear English
  message that names the path (exit code 2), instead of the raw OS error.
- An empty note is reported only by `nota-vacia`; `frontmatter-ausente` and
  `nota-huerfana` no longer repeat the same problem.
