---
trigger: always_on
---

# Workspace Workflow & Bug-Recording Rules

1. **Atomic Single-Purpose Commits on Current Branch**:
   - Separate distinct features/improvements and distinct bug fixes into individual, atomic commits—never bundle unrelated fixes or improvements into a single commit.
   - Keep each commit self-contained (implementation + its unit/regression tests + its `docs/bug-lessons.md` entry for bug fixes), verified with `go test ./...` and `go build ./...`.
   - Commit cleanly on the current working branch (`master` or active branch) once verified—do not leave verified changes uncommitted. (Only push to remote when explicitly requested.)
2. **Record Every Fixed Bug**: For every bug fixed, do both of the following (and never write bug notes into `AGENT.MD`):
   - Add or update an automated regression test covering the failure mode.
   - Append a concise entry to `docs/bug-lessons.md` documenting the root cause, the enforceable constraint/guideline for future development, and the regression test name.
3. **Consult Before Changing Related Code**: Before modifying URL routing, preset auto-selection, CLI/config builders for `yt-dlp` or `gallery-dl`, or `mygo` scrollbar/theme behavior, check `docs/bug-lessons.md` so known pitfalls are not reintroduced.
