# Changelog entries

`shiplog` builds `CHANGELOG.md` and the release notes from one YAML file per change in `.shiplog/`. The `changelog` check runs on each PR from a branch of this repo. The full guide is [RELEASE.md](../../RELEASE.md).

- **Add an entry when users can see the change.** Copy `.shiplog/TEMPLATE.yaml` to `.shiplog/<short-name>.yaml` in the same PR and fill it in. One entry for each change, so one PR can add several. Stage each new entry file with `git add`, because `git commit -a` leaves out new files.
- **The title does not decide it.** The check lets a `chore`, `ci`, `test`, `docs`, `refactor`, `style` or `build` title pass without an entry. A `chore(codegen)` spec sync that adds, removes or renames an attribute, or changes an enum value, still needs an entry for each such change.
- **Write the note for the person who runs `terraform plan`.** One sentence about what they see, in other words than the PR title. Name the resource and the attribute in full, in backticks, and quote a note that starts with a backtick.
- **A breaking change** needs `!` before the colon of the PR title (`chore(codegen)!: ...`), `change_type: breaking` and `breaking_steps`.
- **Leave `prs` empty.** The release PR fills it in.
- **Never edit `CHANGELOG.md`.** The release PR writes it.
- **Do not add the `skip-changelog` label yourself.** A maintainer adds it when a `feat` or `fix` PR changes nothing that users can see.
