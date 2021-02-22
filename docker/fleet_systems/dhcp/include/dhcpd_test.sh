#!/bin/bash
# Copyright (c) 2021 The Chromium Authors. All rights reserved.¬
# Use of this source code is governed by a BSD-style license that can be¬
# found in the LICENSE file.¬

ZONE=$1

case ${ZONE} in
  b-lab)
    CONF=/src/configs/dhcpd/b-lab/ns1-b.labs.chromium.org/etc/dhcp/dhcpd.conf
    ;;
  golo)
    echo "Symlinking ns1 mac netboot file into place..."
    ln -sfv /tools/admin/etc/mac-netboot-ns1.golo /tools/admin/etc/mac-netboot
    CONF=/src/configs/dhcpd/golo/ns1.golo.chromium.org/etc/dhcp/dhcpd.conf
    ;;
  iad97-golo)
    echo "Symlinking ns1-h mac netboot file into place..."
    ln -sfv /tools/admin/etc/mac-netboot-ns1-h /tools/admin/etc/mac-netboot
    CONF=/src/configs/dhcpd/iad97-golo/ns1-h.golo.chromium.org/etc/dhcp/dhcpd.conf
    ;;
  official-golo)
    # This config is in services not configs like the rest.
    CONF=/tools/admin/etc/dhcpd.conf.master
    ;;
  *)
    echo -e "\nPlease specify a valid zone to test against.\nValid zones:" 1>&2
    find /src/services/dhcpd -maxdepth 1 -mindepth 1 -type d -printf "%f\n" | \
      sort 1>&2
    exit 1
    ;;
esac

echo -e "\nCopying configs to /tools/admin/etc/ for testing..."
rsync -rv "/src/services/dhcpd/${ZONE}/" /tools/admin/etc/

source /etc/lsb-release
echo -e "\nTesting dhcpd on ${DISTRIB_DESCRIPTION} (${DISTRIB_CODENAME}):"
if dhcpd -cf "${CONF}" -t; then
  echo -e "\nDHCP test SUCCEEDED"
  exit 0
else
  echo -e "\nDHCP test FAILED" 1>&2
  exit 1
fi
