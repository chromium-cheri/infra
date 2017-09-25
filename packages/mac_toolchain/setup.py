#!/usr/bin/env python
# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from setuptools import setup, find_packages

setup(
    name='mac_toolchain',
    version='0.1.0',
    description='Xcode toolchain installer',
    long_description='Tools to install a requested Xcode version per build.',
    classifiers=[
        'Programming Language :: Python :: 2.7',
    ],
    packages=find_packages(exclude=['*.test']),
    package_data={
        '': ['*.md'],
    },
    scripts=[
        'scripts/mac_toolchain',
        'scripts/package_mac_toolchain',
    ],
)
