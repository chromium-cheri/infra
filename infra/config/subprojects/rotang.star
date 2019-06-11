# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Definitions of RotaNG CI resources."""


REPO_URL = 'https://chromium.googlesource.com/infra/rotang'

load('//lib/infra.star', 'infra')

infra.builder(
      name = 'plain-go-rotang-xenial-64',
      bucket = 'ci',
      executable = infra.recipe('plain_go'),
      os = 'Ubuntu-16.04',
      triggered_by = [
          luci.gitiles_poller(
              name = 'plain-go-gitiles-trigger',
              bucket = 'ci',
              repo = REPO_URL,
          ),
      ],
)

infra.console_view(
    name = 'plain-go-rotang',
    title = 'plain-go-rotang repository console',
    repo = REPO_URL,
)
infra.cq_group(name = 'plain-go-rotang cq', repo = REPO_URL)

luci.console_view_entry(
		builder = 'plain-go-rotang-xenial-64',
		console_view = 'plain-go-rotang',
)


infra.builder(
		name = 'RotaNG Linux Tester',
		bucket = 'try',
		executable = infra.recipe('plain_go'),
    os = 'Ubuntu-16.04',
)

luci.cq_tryjob_verifier(
		builder = 'RotaNG Linux Tester',
		cq_group = 'plain-go-rotang cq',
)
