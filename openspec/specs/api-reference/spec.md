# api-reference Specification

## Purpose

Defines the API reference of the package `oscal/v1` that the repository publishes on GitHub Pages:
its content, the label that names its source, and the result of a failed build.

## Requirements

### Requirement: APR-001 The repository publishes the API reference of oscal/v1 from main

On each push to the branch `main`, the repository SHALL publish an API reference of the package
`oscal/v1` at `https://cairn-proofs.github.io/oscal-bindings-go/`. The reference SHALL show:

1. The godoc of the package.
2. The godoc of each exported identifier, at an anchor with the name of the identifier.
3. Each example of the package, with its output.

The repository SHALL NOT contain a file of the generated reference.

#### Scenario: APR-001.01 Each exported identifier has an anchor

- **WHEN** the reference of a commit of `main` is published
- **THEN** each exported identifier of `oscal/v1` at that commit has an anchor with its name, and
  the godoc of the identifier is at that anchor

#### Scenario: APR-001.02 The reference shows the examples

- **WHEN** the reference of a commit of `main` is published
- **THEN** each example function of `oscal/v1` at that commit, such as `ExampleParse`, is in the
  reference with its code and its output

#### Scenario: APR-001.03 A local build adds no file to the repository

- **WHEN** a developer builds the reference with the command in `DEVELOPING.md`
- **THEN** `git status` shows no new file and no changed file

### Requirement: APR-002 Each doc link resolves, and each link to an identifier has its anchor

The reference SHALL meet these rules:

1. Each doc link in a godoc comment of `oscal/v1` to an identifier of `oscal/v1`, such as `[Parse]`
   or `[Element.Method]`, names an identifier that exists, and the reference shows it as a link. A doc
   link to another package, such as `[errors.Is]`, is not checked.
2. Each link of the reference to an identifier of `oscal/v1` goes to the anchor of that identifier.
   This includes a doc link, a link of the index, and a link from a declaration to a type.

#### Scenario: APR-002.01 A link in a godoc comment goes to its identifier

- **WHEN** the godoc comment of the package contains `[Parse]`
- **THEN** the reference shows `Parse` as a link to the anchor `Parse`, and that anchor exists

#### Scenario: APR-002.02 A link from a declaration goes to its type

- **WHEN** a field of a struct type has the type `Metadata`
- **THEN** the declaration in the reference links to the anchor `Metadata`, and that anchor exists

#### Scenario: APR-002.03 A doc link that names no identifier breaks the rule

- **WHEN** a godoc comment contains `[Prase]`, and `oscal/v1` has no identifier `Prase`
- **THEN** the reference does not meet rule 1

### Requirement: APR-003 Each page of the reference names its source

Each page of the reference SHALL show the text `main branch, commit <hash>, not a release`.
`<hash>` is the first 7 characters of the hash of the commit that the reference shows.

#### Scenario: APR-003.01 The label names the commit

- **WHEN** the reference of the commit `3c73a03…` is published
- **THEN** each page shows `main branch, commit 3c73a03, not a release`

### Requirement: APR-004 A failed build does not change the published reference

A publication of [APR-001] SHALL fail, and SHALL NOT change the published reference, when one of
these conditions is true:

1. The generation of the reference fails.
2. The reference does not meet a rule of [APR-002].
3. A page does not show the label of [APR-003].

#### Scenario: APR-004.01 The generation fails

- **WHEN** the generation of the reference stops with an error
- **THEN** the publication fails, and the published reference stays as it was

#### Scenario: APR-004.02 A link has no anchor

- **WHEN** the generated reference contains a link to an anchor that no page has
- **THEN** the publication fails, names the anchor, and the published reference stays as it was

#### Scenario: APR-004.03 A doc link names no identifier

- **WHEN** a godoc comment contains `[Prase]`, and `oscal/v1` has no identifier `Prase`
- **THEN** the publication fails, names `[Prase]`, and the published reference stays as it was

#### Scenario: APR-004.04 A page has no label

- **WHEN** a page of the generated reference does not show the label of [APR-003]
- **THEN** the publication fails, names the page, and the published reference stays as it was
