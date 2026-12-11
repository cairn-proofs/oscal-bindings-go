# Tasks

## 1. The local build and the check script ([APR-001], [APR-002], [APR-003], [APR-004])

- [x] 1.1 Add `/_site/` to `.gitignore`, as design decision 7 states. Check: run the command of
  design decision 3 with the label `local build, not a release`, then `git status --short` shows
  no path under `_site/` ([APR-001.03]).
- [x] 1.2 Add `.github/scripts/check-api-reference.sh` with the argument checks and the three page
  checks of design decision 5. Check: the script exits with status 0 on the output of task 1.1,
  and with status 2 and the usage text for one argument.
- [x] 1.3 Run the negative checks of design decision 10, item 3, on copies of the output in a
  temporary directory outside the repository. Check: the script exits with status 1 and prints one
  line for each of these: a page with no label, a link `#NoSuchAnchor`, and the text `[Prase]` in
  the godoc ([APR-004.02], [APR-004.03], [APR-004.04]).
- [x] 1.4 Check the output of task 1.1 by hand ([APR-001.01], [APR-001.02], [APR-002.01],
  [APR-002.02]). Each of the 8 examples of `oscal/v1/example_test.go` shows its code and its
  output. `[Parse]` in the package comment links to `#Parse`. The navigation bar shows the label.
- [x] 1.5 Add the item of design decision 7, item 2, to the section "Commands" of `DEVELOPING.md`.
  Check: the command and the script run as written, from the root of the repository.

## 2. The workflow ([APR-001], [APR-003], [APR-004])

- [x] 2.1 Add `.github/workflows/docs.yml` with the trigger, the permissions, the concurrency, the
  label step and the two jobs of design decisions 4 and 6, and `DOC2GO_VERSION: v0.12.2` in `env`.
  Check: `actionlint` reports no error.
- [x] 2.2 Check that the version in the command of `DEVELOPING.md` is the value of
  `DOC2GO_VERSION` in `docs.yml`.

## 3. The documents

- [x] 3.1 Add the link of design decision 7, item 1, as the first item of the section
  "Documentation" of `README.md`. Check: the link text says that the reference shows the `main`
  branch and is not the reference of a release.
- [x] 3.2 Update item 4 and gotcha 6 of the section "Binding notes" of `AGENTS.md`, and the
  section on CI of `.agents/summary/workflows.md`, as design decision 7, items 4 and 5, state.
  Check: no text in these files says that CI runs the Go checks only, with no mention of
  `docs.yml`.

## 4. Integration checks

- [x] 4.1 Run `go vet ./...`, `go test ./...`, `go run ./internal/cmd/gen -check` and
  `openspec validate --all --strict`. Check: all pass.

## Workflow follow-up

- Before the merge, a repository administrator sets Settings → Pages → Source to
  "GitHub Actions" (design, [Migration Plan](design.md#migration-plan)).
- Archive the change in the pull request that implements it. In the archive commit, add the prefix
  `APR` for the capability `api-reference` to `openspec/spec-ids.yaml` with `next: 5`, and run the
  binding checker.
- After the merge, check that the run of `docs.yml` publishes
  `https://cairn-proofs.github.io/oscal-bindings-go/`, and that the page shows the label of the
  merge commit, the examples and a working link `[Parse]`.
