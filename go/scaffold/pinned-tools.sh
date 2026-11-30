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

# seed_pinned_gremlins <dest> — puts the pinned gremlins in <dest>/.bin as
# `gremlins`, the name R7 runs it by. The runner puts <dest>/.bin first on the
# agent's PATH, so a case that wants the mutation tool installed gets the
# version the postchecks run, whatever the host has. The version is read from
# the postchecks' library, so the two cannot drift; the binary shares the
# postchecks' cache entry.
seed_pinned_gremlins() {
	local dest=$1 here tools="${XDG_CACHE_HOME:-$HOME/.cache}/ldd-evals/go-tools" version bin tmp
	here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
	version=$(sed -n 's/^GREMLINS_VERSION=//p' "$here/../postcheck/lib.sh")
	[[ -n "$version" ]] || { echo "scaffold: no GREMLINS_VERSION in postcheck/lib.sh" >&2; return 1; }
	bin="$tools/gremlins-$version"
	if [[ ! -x "$bin" ]]; then
		mkdir -p -m 700 "$tools"
		tmp=$(mktemp -d "$tools/.install.XXXXXX") || return 1
		GOBIN="$tmp" go install "github.com/go-gremlins/gremlins/cmd/gremlins@$version" >/dev/null 2>&1 &&
			mv "$tmp/gremlins" "$bin"
		rm -rf "$tmp"
	fi
	[[ -x "$bin" ]] || { echo "scaffold: could not install gremlins $version into $tools" >&2; return 1; }
	mkdir -p "$dest/.bin"
	cp -c "$bin" "$dest/.bin/gremlins" 2>/dev/null ||
		cp --reflink=auto "$bin" "$dest/.bin/gremlins" 2>/dev/null ||
		cp "$bin" "$dest/.bin/gremlins"
}
