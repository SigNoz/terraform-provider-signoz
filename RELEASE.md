# Release

This repo uses `shiplog` to release a new version of the provider. `shiplog` is the SigNoz changelog tool. It builds `CHANGELOG.md` and the GitHub release notes from one YAML file per change. The shared workflows in `SigNoz/primus.workflows` run it.

## How a release works

1. Open a PR with your change. The PR title follows Conventional Commits, such as `fix(dashboard): ...`.
2. If users can see the change, add a changelog entry to the PR. See [Changelog entries](#changelog-entries).
3. Merge the PR into `main`. The merge does not release anything.
4. When `main` has enough changes for a release, go to Actions → prereleaser → Run workflow. Leave the version empty.
5. The workflow opens a release PR with the title `chore(release): vX.Y.Z`. The PR writes the new section of `CHANGELOG.md` and deletes the entry files.
6. Read the notes in the release PR. To change a note, edit its entry file in a PR on `main`. The release PR rebuilds when that PR merges.
7. Add the `safe-to-integrate` label to the release PR, so that the `integration` checks run. Then approve it.
8. Merge it with "Squash and merge", and keep `chore(release): vX.Y.Z` as the commit title. The draft step reads that title.
9. A draft GitHub release appears with the notes of the version. Publish it. GitHub creates the tag `vX.Y.Z`, and the `build` workflow runs goreleaser and uploads the provider archives, the checksums and their signature to the release.

Do not push a tag by hand, and do not create the release yourself. The draft then stays unpublished.

Each entry that merges into `main` rebuilds the open release PR. Approve the release PR again after a rebuild. A PR without an entry does not rebuild it. If the release PR falls behind `main`, select "Update branch" and approve it again.

## Changelog entries

A changelog entry is a small YAML file in `.shiplog/`. It holds the note that users read in `CHANGELOG.md` and in the GitHub release.

A PR needs an entry, unless the type in its title is `chore`, `ci`, `test`, `docs`, `refactor`, `style` or `build`, as in `chore(codegen): ...`. A `!` before the colon, as in `feat(rule)!: ...`, marks a breaking change. Such a PR always needs an entry with `change_type: breaking`. The `changelog` check tests this rule on each PR from a branch of this repo.

The title rule is only the default. If users can see the change, add an entry, whatever the title says. A `chore(codegen)` PR that adds, removes or renames an attribute of a resource is such a change.

To add an entry:

1. Copy `.shiplog/TEMPLATE.yaml` to a new file in `.shiplog/`, such as `.shiplog/notification-channel.yaml`.
2. Fill in the fields. The comments in the template explain each one.
3. Commit the file in the same PR as the change.

Example:

```yaml
change_type: feature
component: notification_channel
note: "`signoz_notification_channel` is a new resource and data source for notification channels."
```

- `change_type` is one of `breaking`, `deprecation`, `feature`, `improvement` or `fix`. A `breaking` entry also needs `breaking_steps`, which tells users how to upgrade.
- `component` is the resource or data source that changes, without the `signoz_` prefix, or `provider`. For a PR on one resource, it is the scope of the PR title.
- `note` is one sentence about what users see. Do not copy the PR title: the check fails when the two differ only in case or punctuation. Quote the note if it starts with a backtick.
- Leave `prs` empty. The release PR fills in the PR that added the entry file.
- One PR can add more than one entry, one for each change.

Do not edit `CHANGELOG.md`. The release PR writes it, and the check fails on a hand edit.

If a `feat` or `fix` PR changes nothing that users can see, a maintainer adds the `skip-changelog` label to it. The label turns off every rule of the check for that PR.

The check does not run on PRs from forks, Dependabot or Renovate. If a fork PR needs a note, a maintainer adds the entry in a follow-up PR and sets `prs` to the fork PR, such as `prs: ["#123"]`.

## Versioning

`shiplog` picks the next version from the pending entries. The provider is before 1.0, so the bumps are smaller than plain semver:

| Highest pending entry                             | Bump  | Example         |
| ------------------------------------------------- | ----- | --------------- |
| `fix`, `improvement`, `deprecation` or `feature`  | patch | `0.1.7 → 0.1.8` |
| `breaking`                                        | minor | `0.1.7 → 0.2.0` |

`pre_1_feature_bump: patch` in `.shiplog/config.yaml` sets the feature rule. After `1.0.0`, a feature gives a minor and a breaking change gives a major.

To release a different version, type it in the `version` field when you run the prereleaser, such as `v0.2.0`. It cannot be lower than the version that the entries give.

## Pitfalls

- The prereleaser stops when a release PR is open. Merge or close the open release PR first.
- The prereleaser stops when `main` has no pending entry. Type a version to release anyway.
- The prereleaser stops while the newest section of `CHANGELOG.md` has no tag. Publish the draft of that version first.
- No draft appears if the commit title of the merged release PR does not start with `chore(release): `, for example after "Create a merge commit". Go to Actions → release-draft → Run workflow, and type the version.
- The draft release points at the commit of the release PR. A PR that merges after the release PR is not in that release, even if you publish the draft later.
