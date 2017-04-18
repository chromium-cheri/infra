# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import collections


_Platform = collections.namedtuple('Platform',
    ('name', 'wheel_abi', 'wheel_plat', 'dockcross_base', 'openssl_target'))
class Platform(_Platform):

  @property
  def dockcross_base_image(self):
    return 'dockcross/%s' % (self.dockcross_base,)

  @property
  def dockcross_image_tag(self):
    return 'infra-wheelbuild-%s' % (self.name,)


ALL = {p.name: p for p in (
    Platform(
        name='linux-armv6',
        wheel_abi='cp27mu',
        wheel_plat='linux_armv6l',
        dockcross_base='linux-armv6',
        openssl_target='linux-armv4',
    ),

    Platform(
        name='linux-armv7',
        wheel_abi='cp27mu',
        wheel_plat='linux_armv7l',
        dockcross_base='linux-armv7',
        openssl_target='linux-armv4',
    ),

    Platform(
        name='linux-arm64',
        wheel_abi='cp27mu',
        wheel_plat='linux_arm64',
        dockcross_base='linux-arm64',
        openssl_target=None,
    ),

    ## Disabled: "dockcross" exports CROSS_TRIPLE as mips- not mipsel-, breaking
    ## everything.
    #Platform(
        #name='linux-mipsel',
        #wheel_abi='cp27mu',
        #wheel_plat='linux_mipsel',
        #dockcross_base='linux-mipsel',
        #openssl_target=None,
    #),

    Platform(
        name='manylinux-x64',
        wheel_abi='cp27mu',
        wheel_plat='manylinux1_x86_64',
        dockcross_base='manylinux-x64',
        openssl_target=None,
    ),

    Platform(
        name='manylinux-x86',
        wheel_abi='cp27mu',
        wheel_plat='manylinux1_i686',
        dockcross_base='manylinux-x86',
        openssl_target=None,
    ),
)}
NAMES = sorted(ALL.keys())
