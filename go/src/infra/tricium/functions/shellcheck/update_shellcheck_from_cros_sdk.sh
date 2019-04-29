#!/bin/bash -e
# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

# Copies the current shellcheck binary out of an existing Chrome OS chroot and
# updates the current version stored on Google Storage.
#
# Prerequisites:
#   1. An updated chromium checkout that can run cros_sdk.
#   2. Permission to upload to gs://shellcheck
#
# After running this, you should be able to run fetch_shellcheck.sh to put the
# new version in bin/shellcheck, run make testrun to test locally, and run cipd
# to upload a new package version.

die() {
	echo "$1"
	exit 1
}

cros_root="$1"
if [[ ! -d $cros_root ]]; then
	die "Usage: $0 /path/to/chromiumos/checkout"
fi

old_version=$(grep '^VERSION' fetch_shellcheck.sh | cut -f2- -d=)
VERSION=$(
	# Note that running cros_sdk causes the chroot to be mounted/created if
        # needed, so subsequent steps can reach in directly and copy out files.
	cd "$cros_root"
	cros_sdk -- equery l shellcheck |
		grep -o 'shellcheck-[0-9.]*-r[0-9]*' |
		sed -e 's/^shellcheck-//'
)
if [[ -z "${VERSION}" ]]; then
	die "Unable to find shellcheck version from chroot"
fi

DIR="shellcheck-v${VERSION}"
ARCHIVE="shellcheck-v${VERSION}.linux.x86_64.tar.xz"
OLD_ARCHIVE="shellcheck-${old_version}.linux.x86_64.tar.xz"
URL="gs://shellcheck/${ARCHIVE}"
SUMFILE="${ARCHIVE}.sum"
OLD_SUMFILE="${OLD_ARCHIVE}.sum"
CHROOT="${cros_root}/chroot"

mkdir "${DIR}" || die "Unable to create staging dir ${DIR}"
cp -a "${CHROOT}/usr/bin/shellcheck" \
	"${CHROOT}/usr/share/doc/shellcheck-${VERSION}/LICENSE.bz2" \
	"${DIR}"
chmod a-w,a+rX "${DIR}"/*
tar --xz -cf "${ARCHIVE}" "${DIR}"/*
rm -rf "${DIR}"

gsutil cp "${ARCHIVE}" "${URL}"

shasum -a 512256 "${ARCHIVE}" > "${SUMFILE}"

sed -i -e "s/^VERSION=.*/VERSION=v${VERSION}/" fetch_shellcheck.sh

git add "${SUMFILE}"
git rm "${OLD_SUMFILE}"
git add fetch_shellcheck.sh
git commit -F- <<EOM
[tricium] Update shellcheck to ${VERSION}

Binary extracted from the Chrome OS chroot.

Bug: <<REPLACE-ME>>
Test: <<REPLACE-ME>>
EOM

cat <<EOM
${ARCHIVE} was uploaded to ${URL}

A git commit was created to update fetch_shellcheck.sh.  You need to amend this
commit with proper bug and test information, then upload it for review.
EOM
