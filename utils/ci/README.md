# Jenkins snapshot and release pipeline

The root `Jenkinsfile` builds, tests and publishes cordial. The decisions live in
the scripts in this directory. The `Jenkinsfile` only wires them together.

## What gets published, and where

Only `main` and `support/*` branches publish. Pull requests and other branches
run `Init` and `Test` only.

- **Nexus:** `com.itrsgroup.cordial:cordial:<version>`, packaging `tar.gz`. Only
  `cordial-<VERSION>.tar.gz` is deployed.

- **Snapshots:** a `VERSION` such as `v1.32.0-dev` maps to `1.32.0-SNAPSHOT` and
  is deployed to `nexus-snapshots`.

- **Releases:** a `VERSION` such as `v1.32.0` maps to `1.32.0` and is deployed to
  `nexus-releases`. Releases are also uploaded to the resources website, as
  product `cordial` under `itrs-geneos`, and then tagged `vX.Y.Z`.

## Release procedure

There are two ways to release. Either way, finish with the next-dev bump, and
only after Jenkins has built the release commit.

- **Release script (recommended):** prepare the release commit locally. Set
  `VERSION` to `vX.Y.Z`, date the `CHANGELOG.md` section and update the other
  version strings, with a subject such as "Prepare release vX.Y.Z". Then run the
  script from the repository root on `main` or a `support/*` branch:

  ```bash
  sh utils/ci/release.sh --dry-run vX.Y.Z
  sh utils/ci/release.sh vX.Y.Z
  ```

  The script checks the commit, tags it `vX.Y.Z` with a lightweight tag and pushes
  the branch and the tag in one atomic push. Jenkins sees `tag-at-head`,
  publishes to Nexus and the resources website, and skips its own `Tag` stage.
  The script edits no files and does not bump to the next `-dev`.

  The script pushes directly to `main` or `support/*`. If branch protection
  forbids direct pushes, the push is rejected safely and nothing is published; in
  that case, use the version-PR path.

- **Version PR:** merge a PR that sets `VERSION` to `vX.Y.Z` and finishes the
  `CHANGELOG.md` section. Jenkins publishes to Nexus and the resources website,
  then tags `vX.Y.Z`. Merge the next-dev PR only after Jenkins has pushed the tag.

With the script, the tag exists immediately, so it is not a signal that Jenkins
has published. Wait for the Jenkins build of the release commit to succeed
(Slack SUCCESSFUL).

Do not run the script on a release commit that has already been pushed or
merged. It refuses to, because Jenkins may already be building or tagging that
commit.

Then:

1. **Next-dev bump.** Set `VERSION` to `vX.Y.(Z+1)-dev` and add a
   `## Version vX.Y.(Z+1)` section to `CHANGELOG.md`, which `version_test.go`
   requires. Jenkins coalesces queued builds of one branch, so if the release
   commit and the next-dev commit both land while a `main` build is running, the
   release commit may never be built. Snapshots resume once it merges.

2. **GitHub Release (optional, manual).** Create it from the tag, using the
   Jenkins build artifacts.

Builds are UNSTABLE between the release and the next `-dev` bump. Once `vX.Y.Z`
is tagged, any later build of the same `VERSION` on a different commit publishes
nothing. `main` and `support/*` builds go UNSTABLE until the next-dev PR merges.
PR builds just log the message, so they keep reporting their normal status.

Betas are snapshots. `vX.Y.Z-beta` maps to `X.Y.Z-SNAPSHOT` as far as Nexus is
concerned. Keep tagging and GitHub pre-releasing betas by hand if they are
wanted.

Patch releases from an older line: create `support/X.Y.x` from the `vX.Y.Z` tag,
push it to the remote, then release from that branch as above. The release
script must see the pushed branch, so push `support/X.Y.x` before running it. Record the fix in `main`'s
`CHANGELOG.md` separately.

## Failure handling

- **Bad `VERSION`:** `Init` fails first. `version_test.go` would also fail it in
  `Test`.

- **Remote unreachable:** `git ls-remote` failing fails `Init`. It is never read
  as "no tag".

- **Release already published at an older commit:** UNSTABLE, and nothing is
  published.

- **Nexus deploy fails:** nothing has reached the website or been tagged, so fix
  the cause and re-run.

- **Nexus succeeds but `binary.upload` fails:** a re-run would fail at Nexus,
  because the releases repository rejects redeploys. Recover by running the
  upload by hand, with the same arguments as the `Jenkinsfile`:

  ```groovy
  binary.upload("release-vX.Y.Z/cordial-vX.Y.Z.tar.gz", "itrs-geneos", "cordial", "X.Y.Z", true)
  ```

- **Re-running a tagged release build:** it finds the tag at `HEAD`, tries to
  publish again, and fails at Nexus by design, because the releases repository
  rejects redeploys and nothing is overwritten.

- **Tag push fails:** push the tag by hand with a lightweight tag, rather than
  re-running. A re-run would try to publish again, and Nexus would reject it.

  ```bash
  git tag vX.Y.Z <commit>
  git push origin refs/tags/vX.Y.Z
  ```

## Prerequisites and assumptions

- **Agents:** `JENKINS_SWARM_NODE` agents must be `linux/amd64` and have Docker
  with BuildKit and GNU make 4.2 or later. The docs image adds an amd64-only
  Chrome apt repository, so `make package` fails on arm64 Docker hosts.

- **Apple Silicon:** run `make package` locally with
  `DOCKER_DEFAULT_PLATFORM=linux/amd64`.

- **Network:** agents can pull `golang`, `redhat/ubi8`, `node:24`, `alpine` and
  `debian`, fetch Chrome from `dl.google.com`, and reach npm and Maven Central
  (directly or through mirrors).

- **Job:** a multibranch job for `ITRS-Group/cordial` points at `Jenkinsfile`,
  and Jenkins has GitHub access to the repository so PRs and pushes trigger
  builds.

- **Job scope:** the job can see the `ITRS-shared-pipelines` library, the
  `c2-maven-settings` Maven settings and the git credential below. If it
  cannot, use equivalent IDs and update the `Jenkinsfile`.

- **Maven tool:** Jenkins has a Maven installation named `MAVEN_3.9.x`.

- **Nexus:** `c2-maven-settings` can deploy `com.itrsgroup.cordial` to both
  `nexus-snapshots` and `nexus-releases`.

- **Nexus redeploys:** `nexus-releases` has redeploy disabled.

- **Executors:** agents run one executor per Docker daemon. Container and image
  names are scoped only by `VERSION`, so concurrent builds on one daemon can
  collide in `make package` and `make clean`.

- **Resources website:** a `cordial` product exists under `itrs-geneos`.

- **Git credential:** `4740e5bf-cf36-4dd4-a107-e885dbe91805` can read tags from
  `ITRS-Group/cordial`. Tag-push rights are only needed for the version-PR path,
  because the release script pushes the tag from the maintainer's machine.

- **Slack:** `#collection2-ci` is the right channel.

## Running the tests locally

- **Go, vet and shell tests, in Docker:**

  ```bash
  make test
  ```

- **Release state script (14 cases):**

  ```bash
  sh utils/ci/release-state_test.sh
  ```

- **Release script:**

  ```bash
  sh utils/ci/release_test.sh
  ```

- **Nexus deploy script:**

  ```bash
  docker run --rm -v "$PWD":/src -w /src maven:3.9.9-eclipse-temurin-21 sh utils/ci/nexus-deploy_test.sh
  ```
