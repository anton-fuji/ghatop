"""Summarize changes for the maintainer or validate a manually chosen tag."""

import re
import subprocess
import sys

TAG = re.compile(r"v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)")


def version(tag):
    match = TAG.fullmatch(tag)
    if not match:
        raise SystemExit("Expected vMAJOR.MINOR.PATCH without leading zeros")
    return tuple(map(int, match.groups()))


def git(*args):
    return subprocess.check_output(["git", *args], text=True).splitlines()


def main():
    tags = [t for t in git("tag", "--list", "v*") if TAG.fullmatch(t)]
    latest = max(tags, key=version, default=None)
    if len(sys.argv) == 2:
        candidate = version(sys.argv[1])
        if latest and candidate <= version(latest):
            raise SystemExit(f"Choose a version newer than {latest}")
        if git("tag", "--points-at", "HEAD", "--list", "v*"):
            raise SystemExit("HEAD already has a version tag")
        return
    if len(sys.argv) != 1:
        raise SystemExit("Usage: release-version.py [vMAJOR.MINOR.PATCH]")

    ref = f"{latest}..HEAD" if latest else "HEAD"
    print("### Changes since " + (latest or "the beginning of the project"))
    changes = git("log", "--first-parent", "--format=%h %s", ref)
    print(f"{len(changes)} first-parent commits. The maintainer chooses the next version.\n")
    for change in changes[:30]:
        print("    " + change[:200])


if __name__ == "__main__":
    main()
