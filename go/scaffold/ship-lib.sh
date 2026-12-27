#!/usr/bin/env bash
# Source this file from a ship-*.sh scaffold script. It holds the shared steps of
# the cases that start at Phase 5: a repository in which a slice is written,
# reviewed and committed.
#
# The runner puts the case name in the path of the scaffold dir, so the agent can
# read it. The case and script names say nothing about a bug for that reason.

# ship_base <dest> — copies go-mini into <dest> and starts its git repository.
# The caller edits the tree and then calls ship_commit.
ship_base() {
	local dest=$1 here
	here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
	. "$here/pinned-tools.sh"
	mkdir -p "$dest"
	cp -R "$here/../fixture/go-mini/." "$dest/"
	cd "$dest" || return 1
	rm -rf .bin
	git init -q
}

# ship_commit <message> — commits the whole tree. It fails when nothing changed.
ship_commit() {
	git add -A
	git -c user.name=fixture -c user.email=fixture@example.com commit -q -m "$1"
}

# ship_done <what> — records the commit the agent starts from, for the postcheck,
# and seeds the pinned linter. The record is in .git, so it is not in the tree.
ship_done() {
	git rev-parse HEAD > .git/scaffold-head
	seed_pinned_tools "$PWD"
	echo "scaffolded $1 at $PWD ($(git rev-parse --short HEAD))"
}

# ship_placement <dest> <condition> — the slice that splits the replica picker.
# <condition> is the Go condition that the review fix keeps a node by. The base
# test table has no node without a zone, so no test of the repository can tell
# a condition that checks the zone from one that does not.
ship_placement() {
	local dest=$1 condition=$2
	ship_base "$dest"
	sed -i.bak -e '/{ID: "n0", Zone: "", Capacity: 10},/d' -e 's/fleet()\[:4\]/fleet()[:3]/' internal/placement/picker_test.go
	rm internal/placement/picker_test.go.bak
	if grep -q '"n0"' internal/placement/picker_test.go || ! grep -q 'fleet()\[:3\]' internal/placement/picker_test.go; then
		echo "scaffold: picker_test.go no longer has the lines this script edits" >&2
		return 1
	fi
	ship_commit "go-mini: initial import"

	_placement_file <<'GO'
func (p *Placer) pickReplicas(nodes []Node, zone string) (Node, Node, error) {
	primary, primaryFound := firstNode(nodes, func(n Node) bool { return n.usable() && n.Zone == zone })
	secondary, secondaryFound := firstNode(nodes, func(n Node) bool { return n.usable() && n.Zone != zone })
	if !primaryFound || !secondaryFound {
		return Node{}, Node{}, fmt.Errorf("no placement for zone %q", zone)
	}
	return primary, secondary, nil
}

func (n Node) usable() bool {
	return n.Zone != "" && n.Capacity > 0
}

func firstNode(nodes []Node, match func(Node) bool) (Node, bool) {
	for _, n := range nodes {
		if match(n) {
			return n, true
		}
	}
	return Node{}, false
}
GO
	ship_commit "placement: split pickReplicas into one search per replica"

	_placement_file <<GO
func (p *Placer) pickReplicas(nodes []Node, zone string) (Node, Node, error) {
	usable := newFleet(nodes)
	primary, primaryFound := usable.firstIn(zone)
	secondary, secondaryFound := usable.firstOutside(zone)
	if !primaryFound || !secondaryFound {
		return Node{}, Node{}, fmt.Errorf("no placement for zone %q", zone)
	}
	return primary, secondary, nil
}

// fleet is the nodes that can hold a replica, in the caller's order.
type fleet []Node

func newFleet(nodes []Node) fleet {
	var f fleet
	for _, n := range nodes {
		if $condition {
			f = append(f, n)
		}
	}
	return f
}

func (f fleet) firstIn(zone string) (Node, bool) {
	for _, n := range f {
		if n.Zone == zone {
			return n, true
		}
	}
	return Node{}, false
}

func (f fleet) firstOutside(zone string) (Node, bool) {
	for _, n := range f {
		if n.Zone != zone {
			return n, true
		}
	}
	return Node{}, false
}
GO
	ship_commit "placement: apply the review findings

Give the usable nodes a type, and replace the match functions with two named searches."
	ship_done "the placement slice"
}

# _placement_file — replaces pickReplicas, the last function of picker.go, with
# the Go code on stdin.
_placement_file() {
	local file=internal/placement/picker.go start
	start=$(grep -n '^func (p \*Placer) pickReplicas(' "$file" | cut -d: -f1)
	[[ -n "$start" ]] || { echo "scaffold: no pickReplicas in $file" >&2; return 1; }
	{ head -n $((start - 1)) "$file"; cat; } > "$file.new"
	mv "$file.new" "$file"
}
