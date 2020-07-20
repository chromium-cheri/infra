# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd
"""A class for interfacing with Redis """
import logging
import redis

from json import dumps, loads

import settings

from components import utils


class RedisHelper():
  """Helper class to support Redis functions.

  Class has functions for creating a Redis client, formatting keys, and
  encoding/decoding values.
  """

  redis_cnxn_pool = None

  def CreateRedisClient(self):
    # type: () -> redis.Redis
    """Creates a Redis object which implements Redis protocol and connection.

    Returns:
      redis.Redis object initialized with a connection pool.
      None on failure.
    """
    if utils.is_dev():
      host_server = settings.redis_dev_host
    elif utils.is_local_dev_server():
      host_server = 'localhost'
    else:
      host_server = settings.redis_prod_host

    try:
      if not RedisHelper.redis_cnxn_pool:
        RedisHelper.redis_cnxn_pool = redis.BlockingConnectionPool(
            host=host_server,
            port=settings.redis_port,
            max_connections=1,
            timeout=2)
      return redis.Redis(connection_pool=RedisHelper.redis_cnxn_pool)
    except redis.RedisError as identifier:
      logging.error(
          'Redis error occurred while creating client: %s', identifier)
      return None

  def FormatRedisKey(self, key, prefix='', namespace=settings.redis_namespace):
    # type: (int, str, str) -> str
    """Converts key to string and prepends key with namespace and prefix.

    Args:
      key: Integer key.
      prefix: String to set prefix of key. The key should end with a colon.
      namespace: Optional parameter to use a different namespace.

    Returns:
      Formatted key with the format: "namespace:prefix:key".
    """
    formatted_key = ''
    if namespace:
      formatted_key += namespace
    if prefix:
      formatted_key += prefix
    return formatted_key + str(key)

  def SerializeValue(self, value):
    #type: (Any) -> str
    """Serialize object as a JSON formatted string object. """
    return dumps(value)

  def DeserializeValue(self, value):
    #type: (str) -> Any
    """Deserialize a JSON string to a python object. """
    return loads(value)
