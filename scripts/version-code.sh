#!/bin/sh
# Prints the versionCode of a release version, shared by the module zip and the APK:
# major*10000 + minor*100 + patch. A pre-release suffix (-beta.1) does not change it.
#
# Usage: sh scripts/version-code.sh <version>          e.g. 1.2.3, v1.2.3 or 1.2.3-beta.1
# Exit status: 0 and the code on stdout, 1 for a version it cannot encode.
# shellcheck source-path=SCRIPTDIR
set -eu

here=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=lib/log.sh
. "$here/lib/log.sh"

VERSION_PATTERN='^[0-9]+\.[0-9]+\.[0-9]+([-+][0-9A-Za-z.-]+)?$'
PART_LIMIT=100

[ $# -eq 1 ] || die "usage: sh scripts/version-code.sh <version>"
version=${1#v}
printf '%s\n' "$version" | grep -Eq "$VERSION_PATTERN" || die "not a MAJOR.MINOR.PATCH version: $1"
core=${version%%[-+]*}
major=${core%%.*}
rest=${core#*.}
minor=${rest%%.*}
patch=${rest#*.}
if [ "$minor" -ge "$PART_LIMIT" ] || [ "$patch" -ge "$PART_LIMIT" ]; then
    die "minor and patch must stay below $PART_LIMIT to fit the versionCode"
fi
say $((major * PART_LIMIT * PART_LIMIT + minor * PART_LIMIT + patch))
