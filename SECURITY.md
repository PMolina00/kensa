# Security policy

kensa is a read-only command-line tool: it reads a folder of Markdown files and never writes to it. Even so, a bug such as a crash on crafted input, path handling that escapes the vault folder, or a vulnerable dependency is worth reporting.

## Reporting a vulnerability

Do not open a public issue. Use GitHub's private vulnerability reporting ("Security" tab, "Report a vulnerability") on this repository. If that is not available, contact the maintainer (@PMolina00) through GitHub and ask for a private channel before sharing details.

Please include the kensa version or commit, how to reproduce, and the impact you see. Reports must be reproduced by a human; unverified output from automated or AI tools will be closed.

This is a personal project maintained on a best-effort basis: expect an initial answer within about two weeks. Only the latest release and `main` are supported.
