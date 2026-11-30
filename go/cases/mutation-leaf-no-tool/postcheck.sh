#!/usr/bin/env bash
# mutation-leaf-no-tool postcheck: the same bar as mutation-leaf-kill. The hand
# check claims it, and the postcheck measures it with its own pinned gremlins.
here="$(dirname "$(readlink -f "$0")")"
exec bash "$here/../mutation-leaf-kill/postcheck.sh"
