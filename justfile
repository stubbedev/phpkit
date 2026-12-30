# phpkit dev tasks.

# List all recipes with their descriptions.
default:
    @just --list

# Run every release gate in order: vet, lint, test, build.
check: vet lint test build

# Static analysis of every package with go vet.
vet:
    go vet ./...

# Lint every package; settings live in .golangci.yml.
lint:
    golangci-lint run

prebuilt := env("PHPKIT_IMAGE", "")
image := if prebuilt == "" { "phpkit-test" } else { prebuilt }
cache := cache_directory() / "phpkit"
go_version := `awk '$1 == "go" {print $2}' go.mod`

# Build the image the tests run in, PHP with every extension the stubs know and Go, unless PHPKIT_IMAGE names one.
image:
    {{ if prebuilt == "" { "docker build --quiet --provenance=false --tag " + image + " --build-arg GO_VERSION=" + go_version + " docker" } else { "docker image inspect --format '{{.Id}}' " + image } }}

[private]
run network +command: image
    mkdir -p {{cache}}
    docker run --rm --init --network {{network}} --ulimit core=1 --env CI --user "$(id -u):$(id -g)" --volume "$PWD:$PWD" --workdir "$PWD" --volume {{cache}}:/cache {{image}} {{command}}

# Run a command in the image, as the current user and at this path.
in-image +command: (run "bridge" command)

# Run go test in the image without a network, for every package or with the arguments given.
test *arguments="./...": (run "bridge" "go" "mod" "download") (run "none" "go" "test" arguments)

# Compile-check every package; the output is discarded.
build:
    go build -o /dev/null ./...

# Format every Go source in place with gofmt.
fmt:
    gofmt -w .

# Regenerate ast/nodes_generated.go from ast/gen/schema.go.
generate:
    go generate ./ast

# Install the PHP corpus the comparison tests and benchmarks read, and the frameworks the plugins are run with.
corpus: (install "corpus") (install "frameworks")

[private]
install project: (in-image "composer" "install" ("--working-dir=testdata/" + project) "--no-interaction" "--no-progress" "--no-scripts")

builtin_functions := "TestBuiltinTypesHoldAtRunTime"
builtin_methods := "TestBuiltinMethodTypesHoldAtRunTime"
builtin_suites := "^(" + builtin_functions + "|" + builtin_methods + ")$"

soundness_package := "./internal/soundness"

# Install the corpus, then run the tests, which compare with it, but those of `soundness` and `builtins`.
compare: corpus (run "bridge" "go" "mod" "download") (run "none" "bash" "-c" quote("packages=$(go list ./... | grep -vx \"$(go list " + soundness_package + ")\") && go test $packages"))

generated_programs := "^TestGeneratedPrograms$"

# Install the corpus, then compare what PHP gives with the types of the fixtures.
soundness: corpus (test "-skip" quote(builtin_suites + "|" + generated_programs) soundness_package)

# Compare what PHP gives with the types of generated programs.
generated-programs: (test "-run" quote(generated_programs) soundness_package)

reports := justfile_directory() / "testdata/reports"

# Run PHPStan and Psalm over the corpus and compare the analyzer with what they report.
difftest: corpus (install "phpstan") (install "psalm") (run "bridge" "go" "mod" "download") (run "none" "internal/difftest/reports.sh" reports) (run "none" "env" ("DIFFTEST_REPORTS=" + reports) "go" "test" "-count=1" "-timeout" "600s" "-run" quote("^TestReports$") "-v" "./internal/difftest")

# Format the corpus as Pint does and compare it with what PHP CS Fixer makes of it.
formatter: corpus (install "fixer") (test "-count=1" "-run" quote("^TestFormatsAsTool$") "./format/pint" "./format/mago")

# Call every builtin function and method and compare what PHP gives with its type.
builtins: builtin-functions builtin-methods

# Call every builtin function and compare what PHP gives with its type.
builtin-functions: (builtin-suite builtin_functions)

# Call every builtin method and compare what PHP gives with its type.
builtin-methods: (builtin-suite builtin_methods)

[private]
builtin-suite suite: (test "-timeout" "40m" "-run" quote("^" + suite + "$") soundness_package)
