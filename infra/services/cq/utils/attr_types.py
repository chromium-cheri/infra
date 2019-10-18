# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Common boilerplate when using attr library."""

import attr

from infra_libs import infra_types


list_default_empty = dict(
    validator=attr.validators.instance_of(list),
    default=None,
    converter=lambda v: v or [])

set_default_empty = dict(
    validator=attr.validators.instance_of(set),
    default=None,
    converter=lambda v: v or set())

dict_default_empty = dict(
    validator=attr.validators.instance_of(dict),
    default=None,
    converter=lambda v: v or {})

auto_frozen_dict = dict(
    validator=attr.validators.instance_of(infra_types.FrozenDict),
    converter=lambda v: infra_types.FrozenDict(v) if isinstance(v, dict) else v)
