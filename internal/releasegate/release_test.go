package releasegate

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

const (
	releaseFile = ".github/workflows/release.yml"
	buildFile   = ".github/workflows/build.yml"
	// testCommand is the run of the step that runs the whole test suite, which runs each case of the corpus.
	// TestConformance fails for a case that fails and is not an expected failure, and for a case that does not run
	// [CFR-002].
	testCommand = "go test ./..."
)

// job is one job of a workflow file. Its lines are the lines below the job name, with their indentation.
type job struct {
	lines []string
}

// step is one step of a job. The first line has the "- " of the step replaced by spaces, so each key of the step has
// the same indentation.
type step struct {
	lines []string
}

// jobHeader matches the line of a job name, which has two spaces of indentation.
var jobHeader = regexp.MustCompile(`^  ([A-Za-z0-9_-]+):\s*$`)

// readJobs reads the jobs of a workflow text by their indentation. It uses no YAML library, and it knows only the
// layout of the two files of this repository: the keys of a job have four spaces, the dash of a step has six.
func readJobs(text string) map[string]*job {
	jobs := map[string]*job{}
	var current *job
	inJobs := false
	for _, line := range strings.Split(text, "\n") {
		switch {
		case line == "jobs:":
			inJobs = true
		case !inJobs:
		case line != "" && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "#"):
			inJobs = false
			current = nil
		case jobHeader.MatchString(line):
			current = &job{}
			jobs[jobHeader.FindStringSubmatch(line)[1]] = current
		case current != nil:
			current.lines = append(current.lines, line)
		}
	}
	return jobs
}

// key returns the value of a key of the job at four spaces of indentation, and whether the job has the key.
func (j *job) key(name string) (string, bool) {
	return lineValue(j.lines, "    "+name+":")
}

// lineValue finds the first line that starts with prefix, and returns the rest of the line without its spaces.
func lineValue(lines []string, prefix string) (string, bool) {
	for _, line := range lines {
		if rest, ok := strings.CutPrefix(line, prefix); ok {
			return strings.TrimSpace(rest), true
		}
	}
	return "", false
}

// needs returns the jobs that the job needs. The value is one name or a flow list [a, b].
func (j *job) needs() []string {
	value, _ := j.key("needs")
	value = strings.Trim(value, "[]")
	var names []string
	for _, name := range strings.Split(value, ",") {
		if name = strings.TrimSpace(name); name != "" {
			names = append(names, name)
		}
	}
	return names
}

// steps returns the steps of the job.
func (j *job) steps() []step {
	var steps []step
	inSteps := false
	for _, line := range j.lines {
		switch {
		case line == "    steps:":
			inSteps = true
		case !inSteps:
		case strings.HasPrefix(line, "      - "):
			steps = append(steps, step{lines: []string{"        " + strings.TrimPrefix(line, "      - ")}})
		case strings.HasPrefix(line, "        ") && len(steps) > 0:
			last := &steps[len(steps)-1]
			last.lines = append(last.lines, line)
		case strings.HasPrefix(line, "    ") && !strings.HasPrefix(line, "     "):
			inSteps = false
		}
	}
	return steps
}

// key returns the value of a key of the step, and whether the step has the key.
func (s step) key(name string) (string, bool) {
	return lineValue(s.lines, "        "+name+":")
}

// with returns the lines of the value of a key of the member with of the step. A value that is the block marker | or >
// gives the lines of the block, and another value gives itself.
func (s step) with(name string) ([]string, bool) {
	inWith := false
	for i, line := range s.lines {
		switch {
		case line == "        with:":
			inWith = true
		case !inWith:
		case strings.HasPrefix(line, "          "+name+":"):
			value := strings.TrimSpace(strings.TrimPrefix(line, "          "+name+":"))
			if value != "|" && value != ">" {
				return []string{value}, true
			}
			var block []string
			for _, next := range s.lines[i+1:] {
				if !strings.HasPrefix(next, "            ") {
					break
				}
				block = append(block, strings.TrimSpace(next))
			}
			return block, true
		}
	}
	return nil, false
}

// runsTestSuite reports whether a step of the job runs exactly the whole test suite with no flag and no condition.
func (j *job) runsTestSuite() bool {
	if _, ok := j.key("if"); ok {
		return false
	}
	for _, s := range j.steps() {
		run, ok := s.key("run")
		if _, conditional := s.key("if"); ok && run == testCommand && !conditional {
			return true
		}
	}
	return false
}

// tagPattern matches the two ways in which the release workflow writes the tag in a file name.
var tagPattern = regexp.MustCompile(`\$\{\{ needs\.check\.outputs\.tag \}\}|\$TAG`)

// assetName returns the name of a file of a path or of an argument, with the tag replaced by <tag>.
func assetName(text string) string {
	text = strings.Trim(text, `"`)
	if i := strings.LastIndex(text, "/"); i >= 0 {
		text = text[i+1:]
	}
	return tagPattern.ReplaceAllString(text, "<tag>")
}

// check returns one problem for each fact of the release pipeline that the two workflow texts do not state. The
// problem names the file and the fact.
func check(release, build string) []string {
	var problems []string
	problem := func(file, fact string) { problems = append(problems, file+": "+fact) }

	jobs := readJobs(release)
	for _, name := range []string{"gate", "zip", "test-zip", "tag", "proxy", "publish"} {
		if jobs[name] == nil {
			problem(releaseFile, "the job "+name+" is missing")
		}
	}
	if len(problems) > 0 {
		return problems
	}
	for _, edge := range []struct{ job, needs string }{
		{"zip", "gate"}, {"tag", "test-zip"}, {"proxy", "tag"}, {"publish", "proxy"},
	} {
		found := false
		for _, name := range jobs[edge.job].needs() {
			found = found || name == edge.needs
		}
		if !found {
			problem(releaseFile, "the job "+edge.job+" does not need the job "+edge.needs)
		}
	}
	if uses, _ := jobs["gate"].key("uses"); uses != "./.github/workflows/build.yml" {
		problem(releaseFile, "the job gate does not call ./.github/workflows/build.yml")
	}
	if !jobs["test-zip"].runsTestSuite() {
		problem(releaseFile, "the job test-zip has no step that runs "+testCommand+" with no flag and no condition")
	} else if !strings.Contains(zipTestDirectory(jobs["test-zip"]), "module") {
		problem(releaseFile, "the step "+testCommand+" of the job test-zip does not run in the extracted module")
	}
	if test := readJobs(build)["test"]; test == nil || !test.runsTestSuite() {
		problem(buildFile, "the job test has no step that runs "+testCommand+" with no flag and no condition")
	}
	problems = append(problems, checkProvenance(jobs["publish"])...)
	return problems
}

// zipTestDirectory returns the working-directory of the step of the job that runs the test suite.
func zipTestDirectory(j *job) string {
	for _, s := range j.steps() {
		if run, _ := s.key("run"); run == testCommand {
			dir, _ := s.key("working-directory")
			return dir
		}
	}
	return ""
}

// checkProvenance checks that the step actions/attest-build-provenance of the job publish names each asset that the
// command gh release create publishes. It returns the problems that it finds.
func checkProvenance(publish *job) []string {
	var assets []string
	for _, s := range publish.steps() {
		run, ok := s.key("run")
		if !ok {
			continue
		}
		for _, line := range s.lines {
			if _, after, found := strings.Cut(line, `"${args[@]}"`); found && strings.Contains(run+strings.Join(s.lines, "\n"), "gh release create") {
				for _, field := range strings.Fields(after) {
					assets = append(assets, assetName(field))
				}
			}
		}
	}
	if len(assets) == 0 {
		return []string{releaseFile + `: the command gh release create names no asset after "${args[@]}"`}
	}
	var subjects []string
	attested := false
	for _, s := range publish.steps() {
		if uses, _ := s.key("uses"); strings.HasPrefix(uses, "actions/attest-build-provenance@") {
			attested = true
			paths, _ := s.with("subject-path")
			for _, path := range paths {
				subjects = append(subjects, assetName(path))
			}
		}
	}
	if !attested {
		return []string{releaseFile + ": the job publish has no step actions/attest-build-provenance"}
	}
	var problems []string
	for _, asset := range assets {
		found := false
		for _, subject := range subjects {
			found = found || subject == asset
		}
		if !found {
			problems = append(problems, releaseFile+": the subject-path of actions/attest-build-provenance does not name the asset "+asset)
		}
	}
	return problems
}

// readFiles reads the two workflow files of the repository from the root of the module.
func readFiles(t *testing.T) (release, build string) {
	t.Helper()
	read := func(name string) string {
		data, err := os.ReadFile("../../" + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	return read(releaseFile), read(buildFile)
}

// TestReleasePublishesOnlyAfterTheConformanceRun checks the release pipeline [SRF-022]. The job tag needs the job
// test-zip, which runs the whole test suite on the module zip. The test suite runs each case of the pinned corpus and
// fails for a failed case that is not an expected failure and for a case that does not run [CFR-002]. The job zip
// needs the job gate, which runs the same suite on the commit. Each published asset has a provenance statement.
//
//spec:proves SRF-022.02 SRF-022.05
func TestReleasePublishesOnlyAfterTheConformanceRun(t *testing.T) {
	release, build := readFiles(t)
	for _, p := range check(release, build) {
		t.Error(p)
	}
}

// TestReleaseCheckFindsEachMissingFact checks that the check reports a problem when one fact of the pipeline goes.
func TestReleaseCheckFindsEachMissingFact(t *testing.T) {
	release, build := readFiles(t)
	cases := []struct {
		name string
		// inBuild is true when the change is in build.yml, and false when it is in release.yml.
		inBuild      bool
		old, replace string
		want         string
	}{
		{"the job tag does not need test-zip", false,
			"needs: [check, zip, test-zip]", "needs: [check, zip]", "the job tag does not need the job test-zip"},
		{"the job test of build.yml has no test step", true,
			"      - run: go test ./...\n", "      - run: go version\n", "the job test has no step"},
		{"SHA256SUMS is not in subject-path", false,
			"            ${{ runner.temp }}/release/SHA256SUMS\n", "", "does not name the asset SHA256SUMS"},
		{"the test of the zip has a flag", false,
			"        run: go test ./...\n\n  # Only this job", "        run: go test -short ./...\n\n  # Only this job",
			"the job test-zip has no step"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			changedRelease, changedBuild := release, build
			if c.inBuild {
				changedBuild = strings.Replace(build, c.old, c.replace, 1)
			} else {
				changedRelease = strings.Replace(release, c.old, c.replace, 1)
			}
			if changedRelease == release && changedBuild == build {
				t.Fatalf("the text %q is not in the file", c.old)
			}
			problems := strings.Join(check(changedRelease, changedBuild), "\n")
			if !strings.Contains(problems, c.want) {
				t.Errorf("problems = %q, want one that holds %q", problems, c.want)
			}
		})
	}
}
