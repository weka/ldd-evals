#!/usr/bin/env bash
# Source this file from a go-mini scaffold script after the base commit.
#
# seed_pinned_tools <dest> — puts the fixture's pinned golangci-lint in
# <dest>/.bin. The fixture's `task lint` installs it once into a per-user
# folder (and fetches the Go toolchain the tasks run on). Each scaffold gets
# its own copy, a copy-on-write clone where the file system can, so an agent
# that writes to its .bin cannot change the next run's tool. The fixture's
# .gitignore keeps .bin out of git. The lint result is not checked here: the
# red-lint scaffold is red on purpose.

seed_pinned_tools() {
	local dest=$1 tools="${XDG_CACHE_HOME:-$HOME/.cache}/ldd-evals/go-tools" version tool toolchain
	version=$(sed -n 's/^  GOLANGCI_LINT_VERSION: *//p' "$dest/Taskfile.yaml")
	tool="golangci-lint-$version"
	mkdir -p -m 700 "$tools" && mkdir -p "$dest/.bin"
	if [[ ! -x "$tools/$tool" ]]; then
		task --dir "$dest" lint BIN_DIR="$tools" >/dev/null 2>&1 || true
	fi
	# Fetch the Go toolchain the tasks run on, also when the binary is cached.
	# Without it no task can run, so the scaffold fails before the agent starts.
	toolchain=$(sed -n 's/^  GO_TOOLCHAIN: *//p' "$dest/Taskfile.yaml")
	if ! GOTOOLCHAIN="$toolchain" go version >/dev/null 2>&1; then
		echo "scaffold: could not fetch the Go toolchain $toolchain" >&2
		return 1
	fi
	if [[ ! -x "$tools/$tool" ]]; then
		echo "scaffold: could not install $tool into $tools" >&2
		return 1
	fi
	cp -c "$tools/$tool" "$dest/.bin/$tool" 2>/dev/null ||
		cp --reflink=auto "$tools/$tool" "$dest/.bin/$tool" 2>/dev/null ||
		cp "$tools/$tool" "$dest/.bin/$tool"
}

# seed_pinned_gremlins <dest> — builds the pinned gremlins into <dest>/.bin as
# `gremlins`, the name R7 runs it by. The runner puts <dest>/.bin first on the
# agent's PATH, so a case that wants the mutation tool installed gets the
# version the postchecks run, whatever the host has. The version is read from
# the postchecks' library, so the two cannot drift. No copy goes to a shared
# cache: a cached binary is one an agent without the tool can find and copy.
seed_pinned_gremlins() {
	local dest=$1 here version
	here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
	version=$(sed -n 's/^GREMLINS_VERSION=//p' "$here/../postcheck/lib.sh")
	[[ -n "$version" ]] || { echo "scaffold: no GREMLINS_VERSION in postcheck/lib.sh" >&2; return 1; }
	mkdir -p "$dest/.bin"
	GOBIN="$dest/.bin" go install "github.com/go-gremlins/gremlins/cmd/gremlins@$version" >/dev/null 2>&1 ||
		{ echo "scaffold: could not build gremlins $version into $dest/.bin" >&2; return 1; }
}

# refuse_gremlins_on_path — removes the gremlins binaries that older versions
# of this suite cached. Then it fails when the agent can still get a gremlins
# binary: on PATH, in GOPATH/bin, or in a scaffold dir's .bin. A case that
# measures the path without the mutation tool is not valid then. A scaffold
# dir keeps .bin/gremlins while a mutation-leaf-kill run is in progress, and
# after it when that run was from an older version of this suite.
refuse_gremlins_on_path() {
	local tools="${XDG_CACHE_HOME:-$HOME/.cache}/ldd-evals/go-tools" found
	rm -f "$tools"/gremlins-*
	if found=$(command -v gremlins); then
		echo "scaffold: gremlins is on PATH at $found; remove it, or take its folder off PATH, to run this case" >&2
		return 1
	fi
	# An agent puts GOPATH/bin on its PATH when it looks for a Go tool.
	found="$(go env GOPATH 2>/dev/null | cut -d: -f1)/bin/gremlins"
	if [[ -e "$found" ]]; then
		echo "scaffold: gremlins is in GOPATH/bin at $found; remove it to run this case" >&2
		return 1
	fi
	found=$(compgen -G "${TMPDIR:-/tmp}/ldd-eval-*/.bin/gremlins" || true)
	if [[ -n "$found" ]]; then
		echo "scaffold: scaffold dirs hold gremlins; wait for their runs to end, or delete them, to run this case:" >&2
		echo "$found" >&2
		return 1
	fi
}
