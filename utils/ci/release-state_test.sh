#!/bin/sh
# Tests for release-state.sh. Everything runs in a temp dir; the real repo's
# remotes and tags are never touched. Prints "ok <name>" or "FAIL <name>: <detail>".

SCRIPT="$(cd "$(dirname "$0")" && pwd)/release-state.sh"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT INT TERM
FAILS=0

git_ci() {
    git -c user.name=ci -c user.email=ci@example.invalid "$@"
}

# setup_repo: fresh bare remote.git plus clone "work" with commit 1 (not pushed).
setup_repo() {
    rm -rf "$TMP/remote.git" "$TMP/work"
    git init -q --bare -b main "$TMP/remote.git" 2>/dev/null
    git clone -q "$TMP/remote.git" "$TMP/work" 2>/dev/null
    cd "$TMP/work" || exit 1
    git_ci commit -q --allow-empty -m one
}

# run_script: sets OUT (stdout) and CODE. REMOTE defaults to remote.git.
run_script() {
    OUT="$(REMOTE="${REMOTE_OVERRIDE:-$TMP/remote.git}" sh "$SCRIPT" 2>/dev/null)"
    CODE=$?
}

pass() { echo "ok $1"; }
fail() { echo "FAIL $1: $2"; FAILS=$((FAILS + 1)); }

# expect NAME KEY=value...: every pair must appear as a whole line in OUT.
expect_lines() {
    name=$1; shift
    for want in "$@"; do
        if ! printf '%s\n' "$OUT" | grep -qxF -- "$want"; then
            fail "$name" "missing line '$want' in: $(printf '%s' "$OUT" | tr '\n' ' ')"
            return
        fi
    done
    pass "$name"
}

expect_code() {
    name=$1; want=$2
    if [ "$CODE" -ne "$want" ]; then
        fail "$name" "exit $CODE, want $want"
        return 1
    fi
    return 0
}

expect_empty_stdout() {
    name=$1
    if [ -n "$OUT" ]; then
        fail "$name" "stdout not empty: $OUT"
        return 1
    fi
    return 0
}

# case NAME VERSION: setup_repo and write VERSION without a trailing newline.
start_case() {
    REMOTE_OVERRIDE=
    setup_repo
    printf '%s' "$1" > VERSION
}

snapshot_case() {
    name=$1; version=$2; maven=$3
    start_case "$version"
    run_script
    expect_code "$name" 0 || return
    expect_lines "$name" "VERSION=$version" "MAVEN_VERSION=$maven" "KIND=snapshot" "RELEASE_STATE=none" "TAG_COMMIT="
}

test_dev_is_snapshot() { snapshot_case test_dev_is_snapshot v1.32.0-dev 1.32.0-SNAPSHOT; }
test_beta_is_snapshot() { snapshot_case test_beta_is_snapshot v1.32.0-beta 1.32.0-SNAPSHOT; }
test_rc_dotted_is_snapshot() { snapshot_case test_rc_dotted_is_snapshot v1.32.0-rc.1 1.32.0-SNAPSHOT; }

test_snapshot_ignores_remote() {
    start_case v1.32.0-dev
    REMOTE_OVERRIDE=/nonexistent
    run_script
    expect_code test_snapshot_ignores_remote 0 || return
    expect_lines test_snapshot_ignores_remote "RELEASE_STATE=none"
}

test_release_untagged_is_new() {
    start_case v1.32.0
    run_script
    expect_code test_release_untagged_is_new 0 || return
    expect_lines test_release_untagged_is_new "VERSION=v1.32.0" "MAVEN_VERSION=1.32.0" "KIND=release" "RELEASE_STATE=new" "TAG_COMMIT="
}

test_lightweight_tag_at_head() {
    start_case v1.32.0
    git tag v1.32.0
    git push -q origin v1.32.0 2>/dev/null
    head=$(git rev-parse HEAD)
    run_script
    expect_code test_lightweight_tag_at_head 0 || return
    expect_lines test_lightweight_tag_at_head "RELEASE_STATE=tag-at-head" "TAG_COMMIT=$head"
}

test_annotated_tag_at_head() {
    start_case v1.32.0
    git_ci tag -a -m x v1.32.0
    git push -q origin v1.32.0 2>/dev/null
    head=$(git rev-parse HEAD)
    run_script
    expect_code test_annotated_tag_at_head 0 || return
    expect_lines test_annotated_tag_at_head "RELEASE_STATE=tag-at-head" "TAG_COMMIT=$head"
}

test_tag_on_older_commit_is_released() {
    start_case v1.32.0
    first=$(git rev-parse HEAD)
    git tag v1.32.0
    git push -q origin v1.32.0 2>/dev/null
    git_ci commit -q --allow-empty -m two
    run_script
    expect_code test_tag_on_older_commit_is_released 0 || return
    expect_lines test_tag_on_older_commit_is_released "RELEASE_STATE=released" "TAG_COMMIT=$first"
}

test_prefix_tag_not_matched() {
    start_case v1.32.0
    git tag v1.32.0-beta
    git push -q origin v1.32.0-beta 2>/dev/null
    run_script
    expect_code test_prefix_tag_not_matched 0 || return
    expect_lines test_prefix_tag_not_matched "RELEASE_STATE=new" "TAG_COMMIT="
}

rejected_case() {
    name=$1; want=$2
    run_script
    expect_code "$name" "$want" || return
    expect_empty_stdout "$name" || return
    pass "$name"
}

test_trailing_newline_rejected() {
    start_case v1.32.0
    printf 'v1.32.0\n' > VERSION
    rejected_case test_trailing_newline_rejected 2
}

test_multiline_rejected() {
    start_case v1.32.0
    printf 'v1.32.0\nfoo' > VERSION
    rejected_case test_multiline_rejected 2
}

test_missing_v_rejected() {
    start_case 1.32.0
    rejected_case test_missing_v_rejected 2
}

test_two_part_rejected() {
    start_case v1.32
    rejected_case test_two_part_rejected 2
}

test_remote_unreachable_fails() {
    start_case v1.32.0
    REMOTE_OVERRIDE=/nonexistent
    rejected_case test_remote_unreachable_fails 3
}

test_dev_is_snapshot
test_beta_is_snapshot
test_rc_dotted_is_snapshot
test_snapshot_ignores_remote
test_release_untagged_is_new
test_lightweight_tag_at_head
test_annotated_tag_at_head
test_tag_on_older_commit_is_released
test_prefix_tag_not_matched
test_trailing_newline_rejected
test_multiline_rejected
test_missing_v_rejected
test_two_part_rejected
test_remote_unreachable_fails

[ "$FAILS" -eq 0 ]
