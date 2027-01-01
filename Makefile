LINT := bin/agent-team-lint
DEADCODE := bin/deadcode
# The build tags of the lint run. They are the build-tags of .golangci.yml.
# TestLintTagsAgree checks it.
LINT_TAGS := live,sourcescheck
MDLINT_DIR := internal/tools/mdlint
MDLINT := $(MDLINT_DIR)/node_modules/.bin/markdownlint-cli2
# markdownlint-cli2 needs Node.js 22 or later, and npm installs it.
NODE_CHECK := command -v npm >/dev/null && node -e 'process.exit(+(process.versions.node.split(".")[0] < 22))' 2>/dev/null || { echo "markdownlint-cli2 needs Node.js 22 or later and npm: install them first" >&2; exit 1; }

.PHONY: tools lint mdlint fmt fmt-check modcheck test sources-check vuln hooks index check push

tools: $(LINT) $(DEADCODE) $(MDLINT)

# golangci-lint custom reads .custom-gcl.yml from the working directory, so it
# runs at the root with the tools module given by -modfile.
$(LINT): .custom-gcl.yml internal/tools/go.sum
	go tool -modfile=internal/tools/go.mod golangci-lint custom

# deadcode is built from the version that the tools module pins, so that make
# lint needs no network after make tools.
$(DEADCODE): internal/tools/go.mod internal/tools/go.sum
	go -C internal/tools build -o ../../$(DEADCODE) golang.org/x/tools/cmd/deadcode

# package-lock.json in $(MDLINT_DIR) locks markdownlint-cli2 and each of its
# dependencies by hash. npm ci installs exactly that tree. touch marks the
# install as newer than the package files.
$(MDLINT): $(MDLINT_DIR)/package.json $(MDLINT_DIR)/package-lock.json
	@$(NODE_CHECK)
	npm ci --prefix $(MDLINT_DIR) --ignore-scripts --no-audit --no-fund
	touch $@

# Lint the Markdown files that git tracks, and the untracked ones that git
# does not ignore. git ls-files applies each ignore rule of git, for example
# .worktrees/, node_modules/ and .git/info/exclude. The names go through NUL
# bytes, so a name with a space stays whole. The ":" prefix makes
# markdownlint-cli2 read each name as a path, not as a glob.
mdlint: $(MDLINT)
	@$(NODE_CHECK)
	git -c core.quotePath=false ls-files -z --cached --others --exclude-standard -- '*.md' | \
		xargs -0 printf ':%s\0' | xargs -0 $(MDLINT)

# The seconds that the linter has for its wait for another golangci-lint run and
# for its two runs together. The reason for the number is in
# docs/80-development/10-static-analysis.md, section 3.
LINT_LIMIT := 900

# ./... does not enter the nested tools module, so the script lints it
# separately. deadcode checks the core module only. -test makes a function that
# only a test calls count as used. The tags are those of the lint run, so a
# function that only a live test or the source checks call counts as used too.
lint: $(LINT) $(DEADCODE)
	sh scripts/lint.sh $(LINT) $(LINT_LIMIT)
	sh scripts/deadcode-check.sh $(DEADCODE) -test -tags $(LINT_TAGS) ./...

# fmt walks all directories, including the nested tools module.
fmt: $(LINT)
	$(LINT) fmt

fmt-check: $(LINT)
	$(LINT) fmt --diff

# modcheck also fails when the golangci-lint version in the tools go.mod
# differs from the version in .custom-gcl.yml.
# go mod tidy -diff prints nothing and exits 0 when go.mod and go.sum are tidy.
modcheck:
	go mod tidy -diff
	go -C internal/tools mod tidy -diff
	go -C internal/tools/actionlint mod tidy -diff
	go mod verify
	go -C internal/tools mod verify
	go -C internal/tools/actionlint mod verify
	go -C internal/tools run ./cmd/modcheck -tools-mod go.mod -custom-gcl ../../.custom-gcl.yml

COVER_EXCLUDE := internal/testutil/

# The coverage ratchet fails if coverage drops. After a passing check, -write
# raises the numbers in .coverage-baseline.json. It never lowers a number. CI
# sets CI, so CI only checks and never writes the file. The lint-config test
# in the tools module needs the lint binary. The timing test runs alone,
# after the other tests, because tests of other packages that run at the
# same time distort its measurement. It runs without -race, because the race
# detector adds several times the time of the build.
#
# The function check fails if a function of the product has 0.0% coverage and
# .coverage-funcs.json does not name it. It reads a second profile, in which
# each package is measured through the tests of all packages (-coverpkg), so
# that a helper that other packages use, such as one of internal/testutil, is
# covered. The ratchet keeps its own profile, in which a package counts only
# its own tests, so its numbers do not change. A file with a build tag that
# make test does not build, such as a live test, is not in either profile. The
# check never writes a file, so it also runs when CI is set.
TIMING_TEST := ^TestBuildUnder200ms$$

# The time that go test gives each test package. Its default of 10 minutes is
# too short for internal/claude on the machines of CI. The reason for the number
# is in docs/80-development/10-static-analysis.md, section 5.
TEST_LIMIT := 30m

# The tests that compare paths run once more with a temporary folder behind a
# link and not below /tmp, as on macOS. LINKED_TMPDIR makes that folder below
# /var/tmp, removes it after the run, and empties GOTMPDIR, which t.TempDir
# takes before TMPDIR.
LINK_TESTS := ^(TestGuardGitConfigListNamesNoProgram|TestGuardRandomWordsOfRemoval|TestGuardRecursiveSimpleForm|TestGuardVariableNames|TestLockEndsWithACopy|TestOldSessionConfig|TestSessionConfig|TestStartChecksLogin|TestTakesForeign)$$
LINKED_TMPDIR := dir=$$(mktemp -d /var/tmp/agent-team.XXXXXX) && trap 'rm -r -- "$${dir:?}"' EXIT && mkdir "$$dir/real" && ln -s real "$$dir/link" && GOTMPDIR= TMPDIR="$$dir/link"

test: $(LINT)
	go test -race -shuffle=on -count=1 -timeout $(TEST_LIMIT) -coverprofile=coverage.out -skip '$(TIMING_TEST)' ./...
	go test -count=1 -timeout $(TEST_LIMIT) -coverpkg=./... -coverprofile=coverage-funcs.out -skip '$(TIMING_TEST)' ./...
	go tool cover -func=coverage-funcs.out -o coverage-funcs.txt
	go test -count=1 -timeout $(TEST_LIMIT) -run '$(TIMING_TEST)' ./internal/session/
	$(LINKED_TMPDIR) go test -count=1 -timeout $(TEST_LIMIT) -run '$(LINK_TESTS)' ./internal/claude/ ./internal/teamcore/
	go -C internal/tools test -race -shuffle=on -count=1 -timeout $(TEST_LIMIT) ./...
	go -C internal/tools run ./cmd/covercheck -profile ../../coverage.out \
		-baseline ../../.coverage-baseline.json -module github.com/graphyard/agent-team \
		-exclude $(COVER_EXCLUDE) $(if $(CI),,-write)
	go -C internal/tools run ./cmd/covercheck -funcs ../../coverage-funcs.txt \
		-allow ../../.coverage-funcs.json -module github.com/graphyard/agent-team

# Fetch and prepare each real source of the core library at its tested
# version and at the newest version of its track, and run its tools. A
# failure at the tested version fails the target; a failure at the newest
# version prints a "warning:" line. -v prints those lines. It needs the
# network, git and python3. The "CI" section of CLAUDE.md says where CI runs
# it.
sources-check:
	go test -tags sourcescheck -count=1 -v ./internal/sourcescheck/

# The first run scans the core module, the second run the tools module.
vuln:
	go -C internal/tools tool govulncheck -C ../.. ./...
	go -C internal/tools tool govulncheck ./...

hooks:
	git config core.hooksPath .githooks

# Write the generated indexes again: the lesson index and the backlog index.
# Each is the golden file of a test, so the tests write it when
# AGENT_TEAM_UPDATE_GOLDEN is 1. Run it after each change of a lesson file or
# an item file (docs/80-development/60-backlog-and-indexes.md, section 6).
INDEX_TESTS := ^(TestLessonIndex|TestBacklogIndex)$$

index:
	AGENT_TEAM_UPDATE_GOLDEN=1 go test -count=1 -run '$(INDEX_TESTS)' ./internal/resolve/

# The full local gate: the checks of the pre-push hook but the live git tests of
# the guard, plus vuln.
check: fmt-check lint mdlint modcheck test vuln

# Run the checks of the pre-push hook before the connection to the remote
# opens, so that a long test run cannot make the connection time out. The run
# records a local tested note. Then git push runs the hook, which finds the
# note, skips the checks and pushes the note. Without a note the first run
# fails. A working tree with changes gets no note, so stop before the checks.
push:
	@test "$$(git config core.hooksPath)" = .githooks || { echo "make push: run make hooks first" >&2; exit 1; }
	@test -z "$$(git status --porcelain --untracked-files=all)" || { echo "make push: commit or remove the changes in the working tree first" >&2; exit 1; }
	sh .githooks/pre-push
	git push
