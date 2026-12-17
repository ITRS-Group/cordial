#!/bin/sh
# Tests for release.sh. Everything runs in a temp dir with bare remotes; the real
# repo's remotes and tags are never touched. Prints "ok <name>" or "FAIL <name>: <detail>".

SCRIPT="$(cd "$(dirname "$0")" && pwd)/release.sh"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT INT TERM
FAILS=0

git_ci() {
    git -c user.name=ci -c user.email=ci@example.invalid -c advice.detachedHead=false -c commit.gpgsign=false -c tag.gpgSign=false "$@"
}

pass() { echo "ok $1"; }
fail() { echo "FAIL $1: $2"; FAILS=$((FAILS + 1)); }

# write_changelog DATE: CHANGELOG.md with a v1.32.0 section.
write_changelog() {
    {
        printf '# Changelog\n\n## Version v1.32.0\n\n> [!NOTE]\n'
        printf '> **Released %s** - Please report issues\n\n' "$1"
        printf '## Version v1.31.0\n\n> [!NOTE]\n> **Released 2026-12-03** - Please report issues\n'
    } > CHANGELOG.md
}

# start_case: bare remote.git with an initial commit on main, clone "work", and
# an unpushed release commit (VERSION v1.32.0, dated CHANGELOG). Leaves cwd in work.
start_case() {
    rm -rf "$TMP/remote.git" "$TMP/work"
    git init -q --bare -b main "$TMP/remote.git" 2>/dev/null
    git clone -q "$TMP/remote.git" "$TMP/work" 2>/dev/null
    cd "$TMP/work" || exit 1
    git_ci checkout -q -b main 2>/dev/null
    printf '%s' v1.31.0-dev > VERSION
    write_changelog 2026-xx-xx
    git add VERSION CHANGELOG.md
    git_ci commit -q -m initial
    git push -q origin main 2>/dev/null
    INITIAL=$(git rev-parse HEAD)
    printf '%s' v1.32.0 > VERSION
    write_changelog 2026-12-04
    git_ci commit -q -am "Prepare release v1.32.0"
}

# run_script [args]: sets OUT (stdout and stderr) and CODE.
run_script() {
    OUT="$(REMOTE="$TMP/remote.git" sh "$SCRIPT" "$@" 2>&1)"
    CODE=$?
}

remote_tag() { git --git-dir="$TMP/remote.git" rev-parse -q --verify "refs/tags/v1.32.0" 2>/dev/null; }
remote_ref() { git --git-dir="$TMP/remote.git" rev-parse -q --verify "refs/heads/$1" 2>/dev/null; }
local_tag() { git rev-parse -q --verify "refs/tags/v1.32.0" 2>/dev/null; }

expect_code() {
    name=$1; want=$2
    if [ "$CODE" -ne "$want" ]; then
        fail "$name" "exit $CODE, want $want: $OUT"
        return 1
    fi
}

expect_eq() {
    name=$1; what=$2; got=$3; want=$4
    if [ "$got" != "$want" ]; then
        fail "$name" "$what is '$got', want '$want'"
        return 1
    fi
}

# expect_release_message NAME: stderr line must start with "release: ".
expect_failed_clean() {
    name=$1
    expect_code "$name" 1 || return 1
    case "$OUT" in
    "release: "*) ;;
    *) fail "$name" "message does not start with 'release: ': $OUT"; return 1 ;;
    esac
    expect_eq "$name" "remote tag" "$(remote_tag)" "" || return 1
    expect_eq "$name" "local tag" "$(local_tag)" "" || return 1
}

expect_published() {
    name=$1; branch=$2
    head=$(git rev-parse HEAD)
    expect_code "$name" 0 || return 1
    expect_eq "$name" "remote tag" "$(remote_tag)" "$head" || return 1
    expect_eq "$name" "remote $branch" "$(remote_ref "$branch")" "$head" || return 1
}

test_happy_path() {
    start_case
    run_script
    expect_published test_happy_path main || return
    case "$OUT" in *"Slack SUCCESSFUL"*) ;; *) fail test_happy_path "no next steps: $OUT"; return ;; esac
    pass test_happy_path
}

test_dry_run() {
    start_case
    run_script --dry-run
    expect_code test_dry_run 0 || return
    case "$OUT" in *"dry run"*) ;; *) fail test_dry_run "no 'dry run' in: $OUT"; return ;; esac
    expect_eq test_dry_run "remote tag" "$(remote_tag)" "" || return
    expect_eq test_dry_run "local tag" "$(local_tag)" "" || return
    expect_eq test_dry_run "remote main" "$(remote_ref main)" "$INITIAL" || return
    pass test_dry_run
}

test_arg_matches() {
    start_case
    run_script v1.32.0
    expect_published test_arg_matches main || return
    pass test_arg_matches
}

test_arg_mismatch() {
    start_case
    run_script v1.32.1
    expect_failed_clean test_arg_mismatch || return
    expect_eq test_arg_mismatch "remote main" "$(remote_ref main)" "$INITIAL" || return
    pass test_arg_mismatch
}

test_snapshot_refused() {
    start_case
    printf '%s' v1.32.0-dev > VERSION
    git_ci commit -q -am dev
    run_script
    expect_failed_clean test_snapshot_refused || return
    pass test_snapshot_refused
}

test_wrong_branch() {
    start_case
    git_ci checkout -q -b feature/x
    run_script
    expect_failed_clean test_wrong_branch || return
    pass test_wrong_branch
}

test_detached_head() {
    start_case
    git_ci checkout -q --detach
    run_script
    expect_failed_clean test_detached_head || return
    pass test_detached_head
}

test_support_branch() {
    start_case
    git push -q origin "$INITIAL:refs/heads/support/1.31.x" 2>/dev/null
    git_ci checkout -q -b support/1.31.x
    run_script
    expect_published test_support_branch support/1.31.x || return
    pass test_support_branch
}

test_dirty_tree() {
    start_case
    echo extra >> CHANGELOG.md
    run_script
    expect_failed_clean test_dirty_tree || return
    pass test_dirty_tree
}

test_local_tag_exists() {
    start_case
    git tag v1.32.0 HEAD~1
    want_tag=$(git rev-parse HEAD~1)
    run_script
    expect_code test_local_tag_exists 1 || return
    expect_eq test_local_tag_exists "remote tag" "$(remote_tag)" "" || return
    expect_eq test_local_tag_exists "local tag" "$(local_tag)" "$want_tag" || return
    pass test_local_tag_exists
}

test_tag_exists_on_remote() {
    start_case
    git push -q origin "$INITIAL:refs/tags/v1.32.0" 2>/dev/null
    run_script
    expect_code test_tag_exists_on_remote 1 || return
    expect_eq test_tag_exists_on_remote "remote tag" "$(remote_tag)" "$INITIAL" || return
    expect_eq test_tag_exists_on_remote "local tag" "$(local_tag)" "" || return
    pass test_tag_exists_on_remote
}

test_already_pushed() {
    start_case
    git push -q origin main 2>/dev/null
    run_script
    expect_failed_clean test_already_pushed || return
    pass test_already_pushed
}

test_behind_remote() {
    start_case
    git clone -q "$TMP/remote.git" "$TMP/other" 2>/dev/null
    (cd "$TMP/other" && git_ci commit -q --allow-empty -m other && git push -q origin main 2>/dev/null)
    rm -rf "$TMP/other"
    ahead=$(remote_ref main)
    run_script
    expect_failed_clean test_behind_remote || return
    expect_eq test_behind_remote "remote main" "$(remote_ref main)" "$ahead" || return
    pass test_behind_remote
}

test_changelog_missing_section() {
    start_case
    printf '# Changelog\n\n## Version v1.31.0\n\n> **Released 2026-12-03** - x\n' > CHANGELOG.md
    git_ci commit -q -am changelog
    run_script
    expect_failed_clean test_changelog_missing_section || return
    pass test_changelog_missing_section
}

test_changelog_undated() {
    start_case
    write_changelog 2026-xx-xx
    git_ci commit -q -am changelog
    run_script
    expect_failed_clean test_changelog_undated || return
    pass test_changelog_undated
}

test_changelog_placeholder_with_other_date() {
    start_case
    printf '# Changelog\n\n## Version v1.32.0\n\n> [!NOTE]\n> **Released 2026-xx-xx** - see 2026-12-01\n\n## Version v1.31.0\n\n> **Released 2026-12-03** - x\n' > CHANGELOG.md
    git_ci commit -q -am changelog
    run_script
    expect_failed_clean test_changelog_placeholder_with_other_date || return
    pass test_changelog_placeholder_with_other_date
}

test_push_rejected_cleans_up() {
    start_case
    printf '#!/bin/sh\nexit 1\n' > "$TMP/remote.git/hooks/pre-receive"
    chmod +x "$TMP/remote.git/hooks/pre-receive"
    run_script
    expect_code test_push_rejected_cleans_up 1 || return
    expect_eq test_push_rejected_cleans_up "local tag" "$(local_tag)" "" || return
    expect_eq test_push_rejected_cleans_up "remote tag" "$(remote_tag)" "" || return
    expect_eq test_push_rejected_cleans_up "remote main" "$(remote_ref main)" "$INITIAL" || return
    pass test_push_rejected_cleans_up
}

test_happy_path
test_dry_run
test_arg_matches
test_arg_mismatch
test_snapshot_refused
test_wrong_branch
test_detached_head
test_support_branch
test_dirty_tree
test_local_tag_exists
test_tag_exists_on_remote
test_already_pushed
test_behind_remote
test_changelog_missing_section
test_changelog_undated
test_changelog_placeholder_with_other_date
test_push_rejected_cleans_up

[ "$FAILS" -eq 0 ]
