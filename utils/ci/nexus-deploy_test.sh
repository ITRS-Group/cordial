#!/bin/sh
# Tests for nexus-deploy.sh. Deploys into file:// repositories in a temp dir, so
# no Nexus is contacted. Needs mvn: run it inside maven:3.9.9-eclipse-temurin-21.
# Prints "ok <name>" or "FAIL <name>: <detail>", and mvn output only on failure.

SCRIPT="$(cd "$(dirname "$0")" && pwd)/nexus-deploy.sh"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT INT TERM
FAILS=0
LOG="$TMP/run.log"
INPUT="$TMP/in/cordial-v1.32.0.tar.gz"
FAKE_MVN="$TMP/fake-mvn"
MARKER="$TMP/mvn-ran"

pass() { echo "ok $1"; }
fail() {
    echo "FAIL $1: $2"
    [ -s "$LOG" ] && sed 's/^/    | /' "$LOG"
    FAILS=$((FAILS + 1))
}

# setup: fresh repos, a dummy tarball, and a fake mvn that only leaves a marker.
setup() {
    rm -rf "$TMP/snapshots" "$TMP/releases" "$TMP/in" "$MARKER"
    mkdir -p "$TMP/in"
    printf 'dummy tarball' > "$INPUT"
    printf '#!/bin/sh\ntouch "%s"\n' "$MARKER" > "$FAKE_MVN"
    chmod +x "$FAKE_MVN"
}

# run_deploy ARGS...: sets CODE, and LOG holds stdout and stderr.
run_deploy() {
    : > "$LOG"
    NEXUS_SNAPSHOTS_URL="file://$TMP/snapshots" \
    NEXUS_RELEASES_URL="file://$TMP/releases" \
    MVN="${MVN_BIN:-mvn}" \
    sh "$SCRIPT" "$@" >"$LOG" 2>&1
    CODE=$?
}

test_snapshot_layout() {
    setup
    run_deploy "$INPUT" 1.32.0-SNAPSHOT
    if [ "$CODE" -ne 0 ]; then fail test_snapshot_layout "exit $CODE, want 0"; return; fi
    dir="$TMP/snapshots/com/itrsgroup/cordial/cordial/1.32.0-SNAPSHOT"
    if ! ls "$dir"/cordial-1.32.0-*.tar.gz >/dev/null 2>&1; then
        fail test_snapshot_layout "no timestamped tarball in $dir"; return
    fi
    if ! ls "$dir"/cordial-1.32.0-*.pom >/dev/null 2>&1; then
        fail test_snapshot_layout "no timestamped pom in $dir"; return
    fi
    if [ ! -f "$dir/maven-metadata.xml" ]; then
        fail test_snapshot_layout "no maven-metadata.xml in $dir"; return
    fi
    if [ -n "$(find "$TMP/releases" -type f 2>/dev/null)" ]; then
        fail test_snapshot_layout "files were written under releases"; return
    fi
    pass test_snapshot_layout
}

test_release_layout() {
    setup
    run_deploy "$INPUT" 1.32.0
    if [ "$CODE" -ne 0 ]; then fail test_release_layout "exit $CODE, want 0"; return; fi
    dir="$TMP/releases/com/itrsgroup/cordial/cordial/1.32.0"
    if ! cmp -s "$dir/cordial-1.32.0.tar.gz" "$INPUT"; then
        fail test_release_layout "$dir/cordial-1.32.0.tar.gz missing or not identical to input"; return
    fi
    if [ ! -f "$dir/cordial-1.32.0.pom" ]; then
        fail test_release_layout "no cordial-1.32.0.pom in $dir"; return
    fi
    pass test_release_layout
}

test_missing_file() {
    setup
    MVN_BIN="$FAKE_MVN"
    run_deploy "$TMP/in/nope.tar.gz" 1.32.0
    if [ "$CODE" -ne 2 ]; then fail test_missing_file "exit $CODE, want 2"; return; fi
    if ! grep -q 'no such file' "$LOG"; then fail test_missing_file "stderr lacks 'no such file'"; return; fi
    if [ -e "$MARKER" ]; then fail test_missing_file "mvn ran"; return; fi
    pass test_missing_file
}

test_wrong_args() {
    setup
    MVN_BIN="$FAKE_MVN"
    run_deploy
    if [ "$CODE" -ne 2 ]; then fail test_wrong_args "exit $CODE, want 2"; return; fi
    if ! grep -q 'usage' "$LOG"; then fail test_wrong_args "stderr lacks 'usage'"; return; fi
    if [ -e "$MARKER" ]; then fail test_wrong_args "mvn ran"; return; fi
    pass test_wrong_args
}

test_snapshot_layout
test_release_layout
test_missing_file
test_wrong_args

[ "$FAILS" -eq 0 ]
