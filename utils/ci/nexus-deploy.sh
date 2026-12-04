#!/bin/sh
# Publishes the cordial release tarball to Nexus as com.itrsgroup.cordial:cordial.
# Usage: sh utils/ci/nexus-deploy.sh <file> <maven-version>
# A version ending in -SNAPSHOT goes to nexus-snapshots, anything else to nexus-releases.
# Expects mvn to have the c2-maven-settings server credentials for nexus-snapshots and
# nexus-releases, which Jenkins withMaven provides.
# Env overrides for tests: NEXUS_SNAPSHOTS_URL, NEXUS_RELEASES_URL, MVN.
# Exit 2 on wrong arguments or a missing file, without running mvn.
# Otherwise exits with mvn's status.

if [ "$#" -ne 2 ]; then
    echo "usage: nexus-deploy.sh <file> <maven-version>" >&2
    exit 2
fi

file=$1
version=$2

if [ ! -f "$file" ]; then
    echo "nexus-deploy: $file: no such file" >&2
    exit 2
fi

case "$version" in
*-SNAPSHOT)
    repo_id=nexus-snapshots
    url="${NEXUS_SNAPSHOTS_URL:-https://nexus.itrsgroup.com/repository/snapshots}"
    ;;
*)
    repo_id=nexus-releases
    url="${NEXUS_RELEASES_URL:-https://nexus.itrsgroup.com/repository/releases}"
    ;;
esac

exec "${MVN:-mvn}" -B -ntp org.apache.maven.plugins:maven-deploy-plugin:3.1.4:deploy-file \
    -Dfile="$file" \
    -DgroupId=com.itrsgroup.cordial \
    -DartifactId=cordial \
    -Dversion="$version" \
    -Dpackaging=tar.gz \
    -DgeneratePom=true \
    -DrepositoryId="$repo_id" \
    -Durl="$url"
