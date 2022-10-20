# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Helpers for defining LED Swarming permissions."""

def _users(*, groups, task_realm, pool_realms = None):
    """Defines permissions to directly launch tasks on Swarming.

    Args:
      groups: a list of groups to grant permissions to run tasks.
      task_realm: a realm or a list of realms with to-be-launched tasks.
      pool_realms: a list of realm with ACLs for the Swarming pool to run tasks
        in or None if the pool ACLs are defined in some other project.
    """
    luci.binding(
        realm = task_realm,
        roles = "role/swarming.taskTriggerer",
        groups = groups,
    )
    if pool_realms:
        if type(pool_realms) != "list":
            pool_realms = [pool_realms]

        for realm in pool_realms:
            luci.binding(
                realm = realm,
                roles = "role/swarming.poolUser",
                groups = groups,
            )

led = struct(
    users = _users,
)
