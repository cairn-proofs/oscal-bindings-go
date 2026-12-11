# Design

## Context

Issue [#40] asks for the API reference of `oscal/v1` on GitHub Pages. See
[proposal.md](proposal.md#why) for the motivation. The specs are in
[specs/api-reference/spec.md](specs/api-reference/spec.md).

The current state:

1. `.github/workflows/build.yml` runs `go vet`, `go test` and `gen -check` on push to `main` and
   on each pull request. It has the permission `contents: read` only. The job `generated` reads the
   Go version from `mise.toml` with `sed`. The new workflow uses the same step.
2. The repository has no GitHub Pages site and no tag.
3. The package `oscal/v1` has 8 example functions, all in `oscal/v1/example_test.go`. The godoc of
   the package uses doc links such as `[Parse]` and `[errors.Is]`.
4. `go.mod` has two dependencies. `README.md` names this number as a feature.

The issue says "a page for each exported identifier". This design reads it as the form of
pkg.go.dev: one page for the package, with one section and one anchor for each exported
identifier. [APR-001] states that form. A separate HTML file for each identifier is not a form
that a Go reader expects, and the issue gives no reason for it.

## Goals / Non-Goals

**Goals:**

1. Publish the reference of `main` with no generated file in the repository.
2. Make the label and the links checks of the workflow, so that a later version of the tool cannot
   remove them with no failure.

**Non-Goals:**

1. A reference for each release. The label of [APR-003] tells the reader that the reference is
   not that of a release.
2. A build of the reference on pull requests. Issue [#40] scopes the workflow to push to `main`.
3. A check of the links to other sites, such as `https://pkg.go.dev/errors#Is`. That check needs
   network access to other sites, and a failure there does not come from this repository.
4. The internal packages. The reference shows `oscal/v1` only.

## Decisions

### 1. The tool is doc2go v0.12.2

[doc2go](https://github.com/abhinav/doc2go) writes a static HTML site from the godoc of Go
packages. A probe on commit `3c73a03` gave these results:

1. The site is one file `index.html` for the package, and static files in `_/`. All links to the
   static files are relative, so the site works under the path `/oscal-bindings-go/`.
2. Each exported identifier has an anchor with its name. A field has the anchor `Type.Field`.
3. The 8 examples are in the page, each with its code and its output.
4. All 493 distinct in-page links have an anchor. `[Parse]` is a link to `#Parse`, and
   `[errors.Is]` is a link to `https://pkg.go.dev/errors#Is`.
5. A doc link that names no identifier, such as `[Prase]`, stays as the text `[Prase]`. doc2go
   does not report it.
6. A syntax error in a source file stops doc2go with exit status 1. A type error does not stop it.
7. The option `-pkg-version TEXT` writes TEXT in the navigation bar at the top of each page.

Other tools that this design does not use:

1. `pkgsite` gives the pages from a local server only. A static site needs a crawl of that server,
   and the crawl depends on the URL form of the server.
2. The Go team deprecated `godoc` (`golang.org/x/tools/cmd/godoc`), and it has no static output.
3. A generator of our own on `go/doc` and `go/doc/comment` gives full control, but it adds code
   that this repository must keep for a function that doc2go already does.

### 2. The workflow runs doc2go with `go run` at a pinned version

The workflow runs `go run go.abhg.dev/doc2go@${DOC2GO_VERSION}`, with `DOC2GO_VERSION: v0.12.2`
in the `env` of the workflow. The Go checksum database checks the module. `go.mod` does not
change.

Other ways to install the tool that this design does not use:

1. A `tool` line in `go.mod` adds the modules of doc2go to the module graph of `go.mod`. That
   breaks the statement "two dependencies" of `README.md`.
2. An entry in `mise.toml` pins the tool for developers, but CI does not use mise. The version is
   then in two files that can differ.

`DEVELOPING.md` gives the local command, and tells the reader to use the version of
`DOC2GO_VERSION` in `.github/workflows/docs.yml`. A pin move of doc2go is then a change of one
line in the workflow, and of the command in `DEVELOPING.md`.

### 3. The command

The build job runs this command in the root of the repository:

```sh
go run "go.abhg.dev/doc2go@${DOC2GO_VERSION}" \
  -out _site \
  -home github.com/cairn-proofs/oscal-bindings-go/oscal/v1 \
  -pagefind=false \
  -pkg-version "$LABEL" \
  ./oscal/v1
```

1. `-home` makes the page of `oscal/v1` the root page `_site/index.html`. Without it, the root page
   is a list of directories down to the package.
2. `-pagefind=false` turns the search off. The default `auto` turns it on when the program
   `pagefind` is on the path. The explicit value makes the output the same on each machine.
3. `_site` is the default output of doc2go, and the default input of
   `actions/upload-pages-artifact`.

Before the command, the job runs `go build ./oscal/v1`. doc2go does not stop for a type error
(decision 1, item 6). Thus without this step, the workflow can publish the reference of a package
that does not compile.

### 4. The label is the option `-pkg-version`

The label is `main branch, commit <hash>, not a release` ([APR-003]). A step computes it in bash
from `${GITHUB_SHA::7}`, and writes it to `$GITHUB_OUTPUT`. The next steps read it from `env`, not
from an expression inside the script text. The workflow runs on push to `main` only, so the text
`main branch` is always true.

Other places for the label that this design does not use:

1. A banner that a script writes into the HTML after doc2go. The script depends on the markup of
   doc2go, and the markup can change in a new version.
2. A sentence in the package comment of `oscal/v1`. pkg.go.dev shows the same comment for a
   release, and the sentence is then false.
3. A site generator around the `-embed` output of doc2go. It adds a second tool and templates for
   one line of text.

The link in `README.md` also states that the reference shows the `main` branch
([decision 7](#7-the-documents)).

### 5. The check script `.github/scripts/check-api-reference.sh`

A POSIX `sh` script checks the output of decision 3. It takes two arguments: the output
directory and the label. The workflow and a developer run the same script.

Input validation:

1. The script needs exactly two arguments, and the second is not empty. Otherwise it prints
   `usage: check-api-reference.sh DIR LABEL` to stderr and exits with status 2.
2. DIR must contain at least one file `*.html`. Otherwise it prints
   `check-api-reference: no HTML page in DIR` and exits with status 1.

For each file `*.html` under DIR, the script does these checks. It does all checks on all pages
before it exits, so one run names all failures.

1. The label: `grep -F` finds the label in the page. Otherwise the script prints
   `<page>: no label "<label>"` ([APR-004.04]).
2. The anchors: the script collects each value of `href="#..."` and each value of `id="..."` in the
   page, sorts both with `LC_ALL=C sort -u`, and compares them with `comm -23`. For each link with
   no anchor, it prints `<page>: link #<name> has no anchor` ([APR-004.02]). doc2go writes one page
   for the one package, so each link to an identifier is an in-page link.
3. The doc links: the script removes the HTML tags with `sed`, and searches the text with
   `grep -E` for the forms `[Name]` and `[Name.Method]`. `Name`
   starts with an upper-case letter. For each match it prints
   `<page>: doc link <match> names no identifier` ([APR-004.03]). doc2go converts each doc link that
   resolves into a link, so the text that is left is a doc link that does not resolve.

The script exits with status 1 when a check fails, and with status 0 otherwise. Its messages go to
stdout, and the Actions log shows them.

The doc link check covers only doc links to an identifier of `oscal/v1`. It does not check a doc
link to another package, such as `[errors.Is]` or `[encoding/json]`: doc2go writes a pkg.go.dev link
for an unresolved target, so no text is left to find. That form has
no upper-case letter, and a location such as `$[0][i]` in the godoc has the same form. The godoc
of `oscal/v1` has no package doc link today.

### 6. The workflow `.github/workflows/docs.yml`

The workflow has two jobs, in the form that GitHub documents for a custom Pages workflow.

1. Trigger: `push` to the branch `main`. No other trigger.
2. Permissions: `contents: read` at the top. The job `deploy` adds `pages: write` and
   `id-token: write`. No job can write to the repository, so no job can commit the reference.
3. Concurrency: group `pages`, with `cancel-in-progress: false`. A deployment that started then
   ends. GitHub replaces a waiting run with a newer one, so the last push to `main` wins.
4. The job `build`, on `ubuntu-latest`:
   1. `actions/checkout@v7`.
   2. Read the Go version of `mise.toml`, with the step of the job `generated` of `build.yml`.
   3. `actions/setup-go@v7` with that version.
   4. Compute the label (decision 4).
   5. `go build ./oscal/v1`.
   6. The command of decision 3.
   7. `sh .github/scripts/check-api-reference.sh _site "$LABEL"`.
   8. `actions/upload-pages-artifact@v5` with `path: _site`.
5. The job `deploy`, on `ubuntu-latest`, with `needs: build` and the environment `github-pages`
   with `url: ${{ steps.deployment.outputs.page_url }}`. It has one step:
   `actions/deploy-pages@v5` with `id: deployment`.

The job `build` does not use the archive cache of `build.yml`. doc2go and `go build ./oscal/v1`
read the source files and the embedded copies in the repository, not the archive.

A deployment from an artifact does not run Jekyll. Thus GitHub Pages serves the directory `_/` of
doc2go, and the site needs no file `.nojekyll`.

### 7. The documents

1. `README.md`: the first item of the section "Documentation" is
   `[API reference](https://cairn-proofs.github.io/oscal-bindings-go/): the godoc of oscal/v1 on
   the main branch. It is not the reference of a release, and it can differ from the release that
   you use.`
2. `DEVELOPING.md`: a new item in the section "Commands" gives the command of decision 3 with the
   label `local build, not a release`, the script of decision 5, and the note on the version of
   decision 2. It states that the output is in `_site/`, and that `.gitignore` excludes it.
3. `.gitignore`: a new line `/_site/` under a comment that names the API reference
   ([APR-001.03]).
4. `AGENTS.md`, section "Binding notes": item 4 and gotcha 6 state that CI runs the Go checks
   only. Both add that `docs.yml` builds and publishes the API reference on push to `main`. The
   section "Binding notes" belongs to this binding, so a pin move keeps the change.
5. `.agents/summary/workflows.md`: the section on CI adds the workflow `docs.yml`.

### 8. Error handling

Each failure below stops the job `build` or the job `deploy`. A failed job `build` skips the job
`deploy` through `needs`, so the published site stays as it was ([APR-004]). Each failure is in the
Actions log, and GitHub sends its default notice of a failed run to the author of the push. A
push with a fix, or a new run of the failed job, recovers each one.

| Operation | Failure condition | Result |
|---|---|---|
| `go build ./oscal/v1` | The package does not compile. | The compiler errors are in the log. |
| `go run doc2go@…` | The module proxy or the checksum database is not available. | The `go` error is in the log. Run the job again. |
| doc2go | A source file has a syntax error, or doc2go fails. | doc2go prints the error and exits with status 1. |
| Check script | A label, an anchor or a doc link check fails. | One line for each failure, then exit status 1. |
| Check script | Wrong arguments, or no page. | The usage text and status 2, or the message and status 1. |
| Upload | The artifact upload fails. | The action error is in the log. |
| Deploy | The Pages source is not "GitHub Actions", or the environment rule blocks the branch. | The action error is in the log. An administrator sets the Pages source, then runs the job again. |

### 9. The owner of each invariant

1. No generated file in the repository: the workflow has no write permission (decision 6, item
   2), and `.gitignore` excludes the local output. The workflow owns it for the published site,
   because it is the only writer there.
2. The label and the links: the check script owns them. A new version of doc2go can change its
   output, and the script then fails before the deploy.
3. No deploy after a failure: the dependency `needs: build` owns it. GitHub enforces it, so no
   step can skip it.

### 10. Tests

The change adds no Go code, so it adds no Go test.

1. `actionlint` checks `.github/workflows/docs.yml`, as `DEVELOPING.md` states for each workflow.
2. A local run of the command of `DEVELOPING.md` and of the check script passes on the current
   package.
3. Negative runs of the check script, on a copy of the output in a temporary directory, show each
   failure of decision 5: a page with no label, a link `#NoSuchAnchor`, and a comment with
   `[Prase]`. These runs are manual, and the change does not commit their files.
4. After the merge, the first run of `docs.yml` publishes the site. A reader opens the URL and
   sees the label, the examples and a working link `[Parse]`.

## Risks / Trade-offs

1. [The label is small text in the navigation bar, not a banner] → The label is on each page at
   the top, and the link text in `README.md` says the same. A banner needs a change to the HTML of
   doc2go (decision 4).
2. [The workflow finds a broken reference only after the merge] → `build.yml` already compiles
   and vets the package on each pull request. The check script runs locally with the command of
   `DEVELOPING.md`. The published site stays as it was until a fix.
3. [The doc link check can match a text in brackets that is not a doc link, such as `[A]` in a
   code example] → The script names the match, and the author changes the text. The current
   package has no such text.
4. [A new version of doc2go changes the anchors or the place of `-pkg-version`] → The version is
   pinned. A pin move runs the check script, which fails for a lost label or a lost anchor.
5. [The reader of a release sees code from `main`] → The label of [APR-003]. A reference for each
   release is a separate change.

## Migration Plan

1. Before the merge, a repository administrator sets Settings → Pages → Source to "GitHub
   Actions". GitHub then makes the environment `github-pages`, with a rule that allows the branch
   `main`. If the merge comes first, the job `deploy` fails. Run it again after this step.
2. Merge the change. The push to `main` starts `docs.yml`.
3. Open the URL, and check the label, the examples and the link `[Parse]`.

Rollback: remove `.github/workflows/docs.yml`, and set the Pages source to "None". The site is not
in the repository, so no other file changes.

[#40]: https://github.com/cairn-proofs/oscal-bindings-go/issues/40
