#!/bin/bash

# Pulls down a release of qemu and compiles it statically for use on linux bots
# Supported targets: X86_64, arm, arm64
# Supported hosts: amd64

set -e
set -x
set -o pipefail

# Known good version of qemu
VERSION="7.0.0-rc4"

# update version if given
if [[ -n $1 ]]; then
  VERSION=$1
fi

URL=https://download.qemu.org/qemu-${VERSION}.tar.xz
SIGURL=https://download.qemu.org/qemu-${VERSION}.tar.xz.sig

rm -rf /tmp/qbuild
rm -rf /tmp/qinstall
rm -rf /tmp/qemu*

# use /tmp to download and generate qemu
wget -O /tmp/qemu.tar.xz $URL

tar -C /tmp -xvf /tmp/qemu.tar.xz

mkdir /tmp/qbuild
mkdir /tmp/qinstall

cd /tmp/qbuild;

/tmp/qemu-${VERSION}/configure --static --without-default-features \
  --prefix=/tmp/qinstall \
  --target-list=x86_64-softmmu,arm-softmmu,aarch64-softmmu \
  --disable-docs --enable-kvm --enable-tools

make install -j$(nproc)

cat > /tmp/qinstall/cipd.yaml << EOF
package: experimental/anushruth_at_google_com/emulators/qemu/linux-amd64
description: qemu [x86_64, arm, aarch64]
install_mode: copy
data:
  - dir: bin
  - dir: share
EOF

cd /tmp/qinstall
cipd create -pkg-def=cipd.yaml

rm -rf /tmp/qbuild
rm -rf /tmp/qemu*

