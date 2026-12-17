#!/bin/sh
# Tags a locally prepared release commit vX.Y.Z and pushes the branch and the tag
# together, atomically. Jenkins then builds the commit with RELEASE_STATE=tag-at-head.
# Usage: sh utils/ci/release.sh [--dry-run] [vX.Y.Z]   (run from the repository root)
# Prepare the release commit first: VERSION set to vX.Y.Z, CHANGELOG.md dated. This script
# edits no files and does not bump to the next -dev. Env REMOTE defaults to origin.
# The optional vX.Y.Z is a safety check and must equal VERSION. --dry-run runs every
# check and prints the plan without tagging or pushing.
# Checks, in order: VERSION is a new release, argument, branch (main or support/*),
# clean tree, no local tag, commit not yet pushed, CHANGELOG dated.
# Exit 0 on success. Exit 1 on any failure, with a "release: ..." line on stderr and
# no tag (local or remote) and nothing pushed.

REMOTE="${REMOTE:-origin}"
dir="$(cd "$(dirname "$0")" && pwd)"

die() {
    echo "release: $*" >&2
    exit 1
}

dry_run=0
arg=
for a in "$@"; do
    case "$a" in
    --dry-run) dry_run=1 ;;
    -*) die "unknown option $a; usage: release.sh [--dry-run] [vX.Y.Z]" ;;
    *)
        [ -z "$arg" ] || die "usage: release.sh [--dry-run] [vX.Y.Z]"
        arg=$a
        ;;
    esac
done

# 1. VERSION is a release that is not yet tagged on the remote.
if ! state="$(sh "$dir/release-state.sh" 2>&1)"; then
    die "$state"
fi
get() { printf '%s\n' "$state" | sed -n "s/^$1=//p"; }
V="$(get VERSION)"
[ "$(get KIND)" = release ] ||
    die "VERSION $V is not a release; set VERSION to vX.Y.Z in a release commit first"
[ "$(get RELEASE_STATE)" = new ] ||
    die "tag $V already exists on $REMOTE at $(get TAG_COMMIT)"

# 2. Argument matches VERSION.
if [ -n "$arg" ] && [ "$arg" != "$V" ]; then
    die "argument $arg does not match VERSION $V"
fi

# 3. Branch is main or support/*.
branch="$(git symbolic-ref --short HEAD 2>/dev/null)" || die "HEAD is detached; check out main or support/*"
case "$branch" in
main | support/*) ;;
*) die "branch $branch is not main or support/*" ;;
esac

# 4. Clean tree.
[ -z "$(git status --porcelain)" ] || die "working tree is not clean; commit or stash changes first"

# 5. No local tag.
if git rev-parse -q --verify "refs/tags/$V" >/dev/null; then
    die "local tag $V already exists; delete it with: git tag -d $V"
fi

# 6. Release commit not yet pushed.
git fetch -q "$REMOTE" "refs/heads/$branch" || die "cannot fetch $branch from $REMOTE"
remote_tip="$(git rev-parse FETCH_HEAD)"
git merge-base --is-ancestor "$remote_tip" HEAD ||
    die "local $branch is behind or has diverged from $REMOTE/$branch; rebase it first"
if [ "$remote_tip" = "$(git rev-parse HEAD)" ]; then
    die "the release commit is already pushed to $REMOTE/$branch, so Jenkins is tagging it via the version-PR path; not tagging a commit Jenkins may already be building"
fi

# 7. CHANGELOG.md has a dated section for this version.
released="$(awk -v h="## Version $V" '
    $0 == h { found = 1; next }
    found && /^## / { exit }
    found && index($0, "**Released ") { print; exit }' CHANGELOG.md 2>/dev/null)"
if ! printf '%s\n' "$released" | grep -Eq '\*\*Released [0-9]{4}-[0-9]{2}-[0-9]{2}'; then
    die "CHANGELOG.md needs a \"## Version $V\" section with a dated \"**Released YYYY-MM-DD**\" line"
fi

short="$(git rev-parse --short HEAD)"
if [ "$dry_run" -eq 1 ]; then
    echo "release: dry run: would tag $short as $V and push $branch and the tag to $REMOTE"
    exit 0
fi

git -c tag.gpgSign=false tag "$V" || die "cannot create tag $V"
if ! git push --atomic "$REMOTE" "HEAD:refs/heads/$branch" "refs/tags/$V"; then
    git tag -d "$V" >/dev/null
    die "push failed; local tag removed, nothing was published"
fi

echo "release: tagged $short as $V and pushed $branch and the tag to $REMOTE"
echo "Next steps:"
echo "  - Jenkins will now build $branch and publish $V to Nexus and the resources website."
echo "  - Wait for that build to finish successfully (Slack SUCCESSFUL) before pushing the next -dev VERSION bump."
echo "  - The next -dev commit needs a \"## Version\" section in CHANGELOG.md."
