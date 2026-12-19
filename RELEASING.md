# Preparing a ghatop release

Only the repository owner chooses the version. A push to main runs tests and a GoReleaser snapshot. It never bumps a version, pushes a tag or publishes a release.

## Decide what to ship

Read the Linux CI summary or run `python3 scripts/release-version.py` with full Git history. Compare the changes with [the changelog](CHANGELOG.md) and review the user-facing CLI, key bindings, configuration, and JSON schemas.

| Change | Version guidance |
| --- | --- |
| Fixes and compatible refinements | Patch |
| New features | Minor |
| Breaking changes before 1.0 | Minor with migration notes |
| Ready to commit to a stable public interface | Discuss 1.0 explicitly |

## Owner checklist

1. Choose `vMAJOR.MINOR.PATCH`, update the changelog and wait for CI and the vulnerability scan on main. The workflow rejects malformed, repeated and older numbers.
2. On main, run [Prepare release](https://github.com/anton-fuji/ghatop/actions/workflows/release.yml) and type the exact version. After validating the version, the workflow runs [macOS checks](.github/workflows/macos.yml) on the selected commit. If the runner is unavailable or a check fails, retry the failed jobs in the same release run. Packaging waits for these checks to pass. The Ubuntu runner then tests both builds, creates a local tag for GoReleaser, verifies four archives, and opens a draft. No repository token is shared with the tap.
3. Check the draft target, tag, notes and assets in [Releases](https://github.com/anton-fuji/ghatop/releases). Download the four archives and `checksums.txt` together and run `shasum -a 256 -c checksums.txt`. Check `./ghatop --version` and `./ghatop --help` on the intended platforms. The archive check rejects binaries containing demo fixtures or accepting `ghatop demo`. macOS archives have no Developer ID signing or notarization step.
4. Publish the draft manually when satisfied. Confirm that the remote tag matches the approved commit. Do not move an existing tag.
5. Run [Update ghatop](https://github.com/anton-fuji/homebrew-tap/actions/workflows/ghatop.yml) in the tap with the same published version. The tap checks the release and archive hashes before updating its formula. Verify with `brew update` and `brew install anton-fuji/tap/ghatop` or `brew upgrade anton-fuji/tap/ghatop`.

## Rehearse without publishing

Use GoReleaser v2.19.0, jq and shasum. Start with an unused `dist/` directory. The version in a local snapshot is a development placeholder.

```sh
goreleaser check
goreleaser release --snapshot
scripts/verify-archives.sh
```

## Updating the Nix build

After a Go dependency change, run the following from the repository root and copy the printed hash into `vendorHash` in [flake.nix](flake.nix).

```sh
work=$(mktemp -d)
go mod vendor -o "$work/vendor"
nix hash path "$work/vendor"
```

Run `nix build --no-link` and `nix run . -- --version` before committing. Include new source and test fixture paths in the flake's file set. Review the pinned Go toolchain against `go.mod` when updating nixpkgs.
