# Black Duck scans

Jenkins pipelines that run the nightly Black Duck scans for cordial. They were moved here from the `devops-tools` repository.

* `source/Jenkinsfile` scans the cordial source code and reports to the `Cordial-Source` project group.

* `docker/Jenkinsfile` triggers `BlackDuckScans/docker-scans` for the `gdna` image. It reports to the `Cordial-Containers` project group.

## Source scan

The source scan runs inside the image built from `source/Dockerfile`, which is a Temurin 21 JRE (needed by Detect) with Go copied in from `golang:latest`. Jenkins builds the image with `--pull`, so every run uses the latest stable Go. There is no Jenkins global Go tool to keep up to date.

On each run the pipeline:

1. Builds the agent image and checks out cordial.

2. Runs `go mod tidy` on the checkout so the scan sees a clean dependency graph. Nothing is pushed back to the repository.

3. Runs Black Duck Detect against the checkout, with `--detect.go.path` pointing at the image's Go.

`--detect.go.mod.dependency.types.excluded=UNUSED` drops modules that are only in the module graph and are never built. Without it, Black Duck reports entries such as `github.com/yuin/goldmark`, which reaches `go.sum` only through the `go.mod` of an old `golang.org/x/tools`.

## Container scan

The `VERSION` parameter is a dropdown of the 10 newest version tags of the image in Nexus (for example `v1.29.2`), newest first by push date. It is filled each time the job loads, and the first entry is the default, so the nightly run scans the newest tag. Moving tags such as `release` are not listed, so each Black Duck project version names a real release. If the Nexus lookup fails the dropdown shows `--`, and the run asks Nexus again.

On each run the pipeline:

1. Takes the selected version.

2. Triggers `BlackDuckScans/docker-scans` for each image.

3. Fails if any downstream scan failed, with a link to that run. The shared job also posts its failures to the `#blackduck-scans-errors` Slack channel.

The Nexus search is authenticated with the `nexus-mirror` Jenkins credential. Nexus returns an empty result, not an error, to anonymous requests.
