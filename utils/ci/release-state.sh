#!/bin/sh
# Maps VERSION to a Maven version and a release state for the Jenkins pipeline.
# Run from a git work tree whose root has VERSION. Env REMOTE defaults to origin.
#
# Prints, in order, on exit 0:
#   VERSION=v1.32.0  MAVEN_VERSION=1.32.0  KIND=snapshot|release
#   RELEASE_STATE=none|new|tag-at-head|released  TAG_COMMIT=<sha or empty>
# Exit 2: VERSION is invalid. Exit 3: cannot list tags on REMOTE.
# Nothing is printed on stdout on error. Snapshots never contact the remote.

REMOTE="${REMOTE:-origin}"

# $(cat) strips trailing newlines, so compare byte counts to reject them.
value="$(cat VERSION)"
bytes="$(wc -c < VERSION | tr -d ' ')"
nl='
'
case "$value" in *"$nl"*) bytes=-1 ;; esac
if [ "$bytes" != "${#value}" ] ||
    ! printf '%s\n' "$value" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$'; then
    echo "release-state: VERSION \"$value\" is not vX.Y.Z or vX.Y.Z-<suffix>" >&2
    exit 2
fi

core="${value#v}"
core="${core%%-*}"

if [ "$value" != "v$core" ]; then
    printf 'VERSION=%s\nMAVEN_VERSION=%s-SNAPSHOT\nKIND=snapshot\nRELEASE_STATE=none\nTAG_COMMIT=\n' "$value" "$core"
    exit 0
fi

if ! refs="$(git ls-remote --tags "$REMOTE" "refs/tags/$value" "refs/tags/$value^{}")"; then
    echo "release-state: cannot list tags on $REMOTE" >&2
    exit 3
fi

# Prefer the peeled commit (annotated tags); only exact ref names count.
tag_commit="$(printf '%s\n' "$refs" | awk -v ref="refs/tags/$value" '
    $2 == ref { plain = $1 }
    $2 == ref "^{}" { peeled = $1 }
    END { print (peeled != "" ? peeled : plain) }')"

if [ -z "$tag_commit" ]; then
    state=new
elif [ "$tag_commit" = "$(git rev-parse HEAD)" ]; then
    state=tag-at-head
else
    state=released
fi

printf 'VERSION=%s\nMAVEN_VERSION=%s\nKIND=release\nRELEASE_STATE=%s\nTAG_COMMIT=%s\n' "$value" "$core" "$state" "$tag_commit"
