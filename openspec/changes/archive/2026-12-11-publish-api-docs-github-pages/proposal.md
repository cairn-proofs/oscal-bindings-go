# Proposal

## Why

The public API of `oscal/v1` is documented in godoc only. To read it, a reader must clone the
repository or use a Go tool. The package now has the parse, serialize, validity, element and
facade operations, so a published reference is useful. Issue [#40] asks for this reference on
GitHub Pages.

The workflow publishes the reference from the `main` branch. The reference of a release is not in
this change. Thus a reader can see a reference that differs from the release that the reader uses.
Each page must show the branch and the commit, and must state that it is not the reference of a
release.

## What Changes

1. A new GitHub Actions workflow generates the API reference of the package `oscal/v1` from its
   godoc comments on each push to `main`, and publishes it on GitHub Pages. The reference shows
   each exported identifier and the examples of `oscal/v1/example_test.go`. A link inside the
   godoc, such as `[Parse]`, goes to its identifier.
2. Each page of the reference shows the label `main branch, commit <short hash>, not a release`.
3. The workflow fails, and publishes nothing, when one of these is true:
   1. The reference does not build.
   2. A doc link in a godoc comment, such as `[Prase]`, names no identifier.
   3. An in-page link has no target.
   4. A page has no label.

   The site that GitHub Pages serves then stays as it was.
4. The generated reference is not in the repository. `.gitignore` excludes the output directory.
5. `README.md` links to the published reference, and the link text states that the reference
   shows the `main` branch. `DEVELOPING.md` gives the command that builds the reference on a
   developer machine.

## Capabilities

### New Capabilities

1. `api-reference`: the published API reference of `oscal/v1`. It covers the content of the
   reference, the label on each page, and the result of a failed build.

### Modified Capabilities

None.

## Impact

1. New files `.github/workflows/docs.yml` and `.github/scripts/check-api-reference.sh`. The
   workflow uses the GitHub Pages actions and runs the tool `doc2go` at a pinned version with
   `go run`. The script checks the label and the links of the output. `go.mod` gets no new
   dependency.
2. `README.md`, `DEVELOPING.md`, `.gitignore`, the section "Binding notes" of `AGENTS.md`, and
   `.agents/summary/workflows.md` change.
3. The public API of `oscal/v1` does not change. `openspec/traceability.json` gets no entry,
   because the change adds no exported identifier.
4. A repository administrator must set the GitHub Pages source of the repository to GitHub Actions
   once. Before that, the deploy step of the workflow fails.
5. The published URL is `https://cairn-proofs.github.io/oscal-bindings-go/`.

[#40]: https://github.com/cairn-proofs/oscal-bindings-go/issues/40
