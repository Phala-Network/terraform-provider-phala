# Terraform Provider Release Guide

This guide defines how to cut and validate releases for `terraform-provider-phala`.

## Versioning

- Use semantic versioning (`MAJOR.MINOR.PATCH`).
- While `< 1.0.0`, assume `MINOR` may include breaking changes.
- Use prerelease tags for test channels (for example `0.3.0-beta.1`).

## Release Gates

Before cutting a release:

1. `make ci` passes.
2. Smoke test passes in a real workspace:
   - `make smoke-plan ...`
   - `make smoke-apply ...`
   - `make smoke-destroy ...`
3. Feature maturity updates are reflected in:
   - `FEATURE_MATURITY.md`
   - `README.md`
4. `CHANGELOG.md` has exactly one non-empty section for the target version, headed `## [VERSION] - YYYY-MM-DD`. Include user-visible changes and migration steps for breaking changes. Preview the GitHub release body before pushing the tag:

   ```bash
   bash scripts/release-notes.sh v0.3.2
   make test-release-notes
   ```

   Replace `v0.3.2` with the tag you intend to publish. The extractor accepts tags with or without the `v` prefix, including prerelease versions.

## Build Release Artifacts Locally

```bash
make package-release VERSION=0.2.0
```

Outputs:

- `dist/0.2.0/terraform-provider-phala_0.2.0_<os>_<arch>.zip`
- `dist/0.2.0/terraform-provider-phala_0.2.0_manifest.json`
- `dist/0.2.0/terraform-provider-phala_0.2.0_SHA256SUMS`
- `dist/0.2.0/terraform-provider-phala_0.2.0_SHA256SUMS.sig` (when GPG signing is configured locally)

## GitHub Release Workflow

This repository publishes from semver git tags like `v0.2.0` or `v0.2.0-beta.1`.

The release workflow:

1. Triggers on a pushed `v*` tag.
2. Extracts only the target version section from the tagged `CHANGELOG.md`. Missing, duplicate, or empty sections fail the workflow before SDK checkout, builds, or GPG key import. `[Unreleased]` is never used as a fallback.
3. Imports the configured GPG signing key.
4. Uses GoReleaser to build cross-platform archives and passes the extracted Markdown with `--release-notes`. Do not set `changelog.disable: true`: GoReleaser ignores the supplied notes file when changelog is disabled.
5. Publishes a GitHub release with provider zips, manifest, signed checksums, and the reviewed release notes.

Required repository secrets:

- `GPG_PRIVATE_KEY`
- `PASSPHRASE`

Required Terraform Registry setup outside GitHub:

1. Claim the `phala-network` public namespace.
2. Upload the matching ASCII-armored public key on the namespace Signing Keys page.

## Post-release Validation

1. Check that the GitHub release body matches the target version section in `CHANGELOG.md`.
2. Download one release asset and verify checksum.
3. Verify local install with Terraform dev override.
4. Run a no-op `terraform plan` against an existing stack.
5. Run one update path (`size`, `docker_compose`, or power state) and confirm state convergence.

## Repair Historical Release Notes

Review the changelog section against the release tag and the preceding tag before updating a historical release. If the tagged changelog is incomplete or incorrect, correct the matching section in the current `CHANGELOG.md` first. Then update only the release body:

```bash
bash scripts/release-notes.sh v0.3.2 > /tmp/phala-release-notes.md
gh release edit v0.3.2 --repo Phala-Network/terraform-provider-phala \
  --notes-file /tmp/phala-release-notes.md
```

Do not recreate releases or change tags, assets, signatures, prerelease flags, or the latest-release designation when repairing notes.
