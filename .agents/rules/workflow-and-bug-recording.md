---
trigger: always_on
---

# Workspace Workflow & Bug-Recording Rules

1. **Commit on Current Branch**: When resolving an issue or completing a verified change, commit cleanly on the current working branch (`master` or active branch) once tests and build pass—do not leave verified fixes uncommitted. (Only push to remote when explicitly requested.)
2. **Record Every Fixed Bug**: For every bug fixed, do both of the following (and never write bug notes into `AGENT.MD`):
   - Add or update an automated regression test covering the failure mode.
   - Append a concise entry to `docs/bug-lessons.md` documenting the root cause, the enforceable constraint/guideline for future development, and the regression test name.
3. **Consult Before Changing Related Code**: Before modifying URL routing, preset auto-selection, CLI/config builders for `yt-dlp` or `gallery-dl`, or `mygo` scrollbar/theme behavior, check `docs/bug-lessons.md` so known pitfalls are not reintroduced.
