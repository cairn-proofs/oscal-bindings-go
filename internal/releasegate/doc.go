// Package releasegate holds the test that checks the release pipeline of this repository [SRF-022]. It has no code of
// its own: the test reads .github/workflows/release.yml and .github/workflows/build.yml as text and checks that the
// pipeline publishes an artifact only after a conformance run of the pinned corpus on the tagged commit.
package releasegate
