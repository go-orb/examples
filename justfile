# Show the available recipes.
default:
    @just --list --unsorted

# Every example is its own module, this lists them.
_modules:
    #!/usr/bin/env bash
    set -euo pipefail
    find . -name go.mod -not -path './.github/*' | sed 's|/go\.mod$||' | sort

# Run "golangci-lint" in every example
lint:
    #!/usr/bin/env bash
    set -euo pipefail
    for dir in $({{just_executable()}} _modules); do
        echo "==> ${dir}"
        (cd "${dir}" && GOWORK=off golangci-lint run --timeout=10m)
    done

# Run "golangci-lint" in every example with the go.work
local-lint:
    #!/usr/bin/env bash
    set -uo pipefail
    for dir in $({{just_executable()}} _modules); do
        echo "==> ${dir}"
        (cd "${dir}" && golangci-lint run --timeout=10m) || true
    done

# Run "go mod tidy" in every example
mod-tidy:
    #!/usr/bin/env bash
    set -euo pipefail
    export GOWORK=off GOPROXY=direct GOSUMDB=off
    for dir in $({{just_executable()}} _modules); do
        echo "==> ${dir}"
        (cd "${dir}" && go mod tidy)
    done

# Run "go get -u -t ./..." in every example
mod-update:
    #!/usr/bin/env bash
    set -euo pipefail
    export GOWORK=off GOPROXY=direct GOSUMDB=off
    for dir in $({{just_executable()}} _modules); do
        echo "==> ${dir}"
        (
            cd "${dir}"
            go get -u -t ./...
            go get -u github.com/go-orb/go-orb@latest
            for m in $(grep github.com/go-orb/plugins go.mod | grep -E -v '^module' | awk '{ print $1 }' || true); do
                go get -u "${m}@latest"
            done
            go mod tidy
        )
    done

# Run "go test ./..." in every example and then "./scripts/test.sh" for the binaries
test:
    #!/usr/bin/env bash
    set -euo pipefail
    export GOWORK=off GOPROXY=direct GOSUMDB=off
    for dir in $({{just_executable()}} _modules); do
        echo "==> ${dir}"
        (cd "${dir}" && go test ./... -v -race -cover)
    done
    ./scripts/test.sh

# Run "go generate ./..." in every example
generate:
    #!/usr/bin/env bash
    set -uo pipefail
    for dir in $({{just_executable()}} _modules); do
        echo "==> ${dir}"
        (cd "${dir}" && go generate ./...) || true
    done

# Update dependencies on all changed packages to the latest git commit
deps:
    GOSUMDB=off GOPROXY="direct" ./scripts/deps.sh main all
