## What and why

<!-- One change per PR. Link the issue if there is one. -->

## AI usage declaration (required)

- [ ] None: no AI tools were used.
- [ ] Assisted: AI helped with suggestions, review or small snippets that I rewrote.
- [ ] Generated: substantial parts were produced by AI and then reviewed and edited by me.

If Assisted or Generated, tool and model, and which parts: <!-- e.g. Claude Code (model X): tests and README wording -->

## Checklist

- [ ] I understand every line of this change and can explain it in review.
- [ ] I ran `gofmt -l .` (empty), `go vet ./...` and `go test ./...` locally and they pass.
- [ ] New logic and bug fixes include tests (a bug fix has a regression test that failed before).
- [ ] Scope: only what the issue needs. No drive-by refactors, no new dependencies (or each one is justified above).
- [ ] No secrets, personal data or content from a real vault in code, tests or fixtures.
- [ ] Every commit is signed off (`git commit -s`, DCO).
