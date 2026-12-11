# Automatic releases

Each push to main runs Quality, then pinned go-semantic-release calculates the
version from Conventional Commits and creates the tag and GitHub release.
The same workflow calls publish.yml to attach firmware and publish the manager.

No approval variable, personal token, release PR or manual tag push is required.
The standard GITHUB_TOKEN has Contents write for release creation and Packages
write for the image. Organization policy can restrict those declared permissions.

feat commits advance minor versions, fix commits advance patches. Breaking
changes advance major versions after 1.0; before 1.0 they advance the minor.
Initial development starts at 0.1.0. Documentation-only commits need no release.
Workflow dispatch can retry publication for a version already on that commit.

One tag identifies all products:

- Go client module: github.com/RevoTale/esp32-e-paper-manager@vX.Y.Z.
  See [client usage](go-client.md).
- Firmware: epaper-esp32-7in5-v2.tar.gz, SHA256SUMS and COMMIT on the release.
- Manager image: ghcr.io/revotale/esp32-e-paper-manager:vX.Y.Z, Linux amd64/arm64.
  Deploy by the recorded digest when reproducibility matters.

The downloadable Compose file defaults to the published image tag `sha-<COMMIT>`
from the same firmware build. Its EPAPER_IMAGE override remains available.

Publishing downloads Quality's artifact from this same workflow run, checks its
checksum and COMMIT, and verifies the tag resolves to the checked source.
One full/partial-capable ESP32 application is distributed; full-only builds are
regression/recovery checks. See [firmware instructions](firmware-release.md).

GITHUB_TOKEN-created tags do not trigger another push workflow. Publishing is
an explicit reusable-workflow call after versioning, with no dependence on that
suppressed event. Main releases are serialized without cancelling publication.
Quality runs directly for pull requests and non-main branch pushes. On main the
Release workflow invokes it once before versioning. During one hosted job,
validation and packaging share Go build and module caches. Other firmware build jobs start
with fresh caches.

Release creation and firmware/image publication are separate operations. Use
the release after its Release workflow succeeds and all assets and the image
exist. Diagnose failed jobs before retrying; assets are never silently
overwritten. CI does not flash devices.

Release-matched setup ZIP templates for macOS and Linux (x64 and ARM64) and Windows x64 include the CLI and checksum-pinned upstream esptool. The Debian 13 distroless runtime ships the static manager, firmware, vendor notice and the SHA-256 digest of each template. The first authenticated download for a platform fetches the template from the exact GitHub release used to build the image. The manager verifies and caches the generic ZIP under its data volume, then streams it with the private display.zip. A verified cache hit works offline. An image update reuses identical templates and fetches changed templates on demand. Public release archives and cached templates contain no enrollment data. CI runs race, three stable coverage runs, and native/interop tests concurrently with the build and publication gates.

## Manager image size

The 2026-12-11 local build used the same 27-profile firmware on both targets.
To compare download sizes, sum the compressed layer sizes in the OCI manifest
for each architecture. Shared layers may already be cached on a Docker host.

| Platform | Published v0.7.2 | Local Rev3 build | Local uncompressed layer tar bytes |
| --- | ---: | ---: | ---: |
| linux/amd64 | 129,510,164 B | 8,396,665 B | 20,773,376 B |
| linux/arm64 | 128,967,824 B | 7,829,940 B | 19,671,552 B |

The arm64 and amd64 packaged executables each started as UID 65532 with a private
writable `/data` directory, accepted an authenticated test enrollment and streamed
a personalized installation ZIP from a preseeded, checksum-verified platform kit.
Both ran on the same arm64 Docker host with amd64 emulation.

## Verification

Quality covers lint, race/vet/module checks, three stable coverage runs, reachable
vulnerability audit, native C and Go/C interoperability, TinyGo checks, ESP32
applications and Linux builds. make latency is a separate host qualification.
Build/protocol success does not establish panel lifetime or continuous hardware
endurance. Hardware evidence is in [the candidate record](partial-candidate-20261001.md).

[Dependency attribution](runtime-dependency-notices.md) remains informational;
it introduces no publication toggle. The project MIT license does not relabel
third-party dependencies.

## Sources

- [go-semantic-release action](https://github.com/go-semantic-release/action)
- [Versioning](https://github.com/go-semantic-release/semantic-release)
- [GitHub token events](https://docs.github.com/en/actions/how-tos/writing-workflows/choosing-when-your-workflow-runs/triggering-a-workflow)
- [Go module publication](https://go.dev/doc/modules/publishing)
