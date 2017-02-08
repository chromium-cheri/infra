# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""<General description of Gerrit_meta_config_scanner here.>

[TBD] Example invocation:
./run.py infra.tools.gerrit_meta_config_scanner <arguments>
"""
# This file is untested, keep as little code as possible in there.

from code import interact
import os
import argparse
import contextlib
import hashlib
import datetime
import pytz
import logging
import sys
import cPickle
import rlcompleter
import readline
import urllib
import pprint
pp = pprint.pprint
readline.parse_and_bind("tab: complete")

from infra.tools.gerrit_meta_config_scanner import gerrit_meta_config_scanner

from infra_libs import app

from infra.libs.gerrit_api import gerrit_api
from infra.libs.gerrit_api import credentials
from infra_libs.infra_types import freeze


# https://chromium.googlesource.com/infra/infra/+/master/infra_libs/logs/README.md
LOGGER = logging.getLogger(__name__)
del logging


def hsh(s, chars=16):
  return hashlib.md5(str(freeze(s))).hexdigest()[:chars]


def cache(f):
  def cacher(*a, **kw):
    if not os.path.exists('.cachedir'):
      os.mkdir('.cachedir')
    key = '.cachedir/%s.%s.%s' % ( f.__name__, hsh(a), hsh(kw))
    if os.path.exists(key):
      try:
        with open(key, 'rb') as fn:
          return cPickle.load(fn)
      except (IOError, OSError):
        pass
    result = f(*a, **kw)
    try:
      with open(key, 'wb') as fn:
        cPickle.dump(result, fn)
    except (IOError, OSError):
      pass
    return result
  return cacher


class Gerrit_meta_config_scanner(app.BaseApplication):
  DESCRIPTION = sys.modules['__main__'].__doc__
  PROG_NAME = 'gerrit_meta_config_scanner'


  def add_argparse_options(self, parser):
    super(Gerrit_meta_config_scanner, self).add_argparse_options(parser)
    parser.add_argument(
        '--group', '-g', action='append', default=[], dest='groups',
        help='groups to look for')

  def main(self, opts):
    opts.groups = frozenset(opts.groups)
    g = gerrit_api.Gerrit('chrome-internal-review.googlesource.com',
                          credentials.get_default_credentials(),
                          throttle_delay_sec=0.1)

    @cache
    def all_projects():
      code, body = g._request('GET', '/projects/?d')
      assert code == 200, code
      return body

    @cache
    def all_groups():
      code, body = g._request('GET', '/groups/')
      assert code == 200, code
      return body

    @cache
    def all_groups_by_id():
      r = {}
      for name, info in all_groups().iteritems():
        r[info['id']] = info
        info['name'] = name
      return r

    @cache
    def included_groups(group_id):
      code, body = g._request('GET', '/groups/%s/groups/' % group_id)
      assert code == 200, code
      return body

    @cache
    def project_acls(project):
      code, body = g._request('GET', '/projects/%s/access' %
                                     urllib.quote(project, safe=''))
      assert code == 200, code
      return body

    @cache
    def groups_in_acls(acls, group_set):
      def dfs(path, value):
        results = []
        if isinstance(value, dict):
          for k, v in value.iteritems():
            if path and path[-1] == 'rules' and k in group_set:
              results.append( dict(group=k, path=path, value=v) )
            else:
              results.extend(dfs(path + [k], value[k]))
        return results
      return dfs([], acls)

    @cache
    def get_global_member_of_group_map():
      res = {}
      for g, g_info in all_groups().iteritems():
        for i_info in included_groups(g_info['id']):
          res.setdefault(i_info['id'], []).append(g_info['id'])
      return res

    @cache
    def get_rechable_groups(group_set):
      member_of_group_map = get_global_member_of_group_map()
      res = set()
      queue = list(group_set)
      while queue:
        g = queue.pop()
        if g in res:
          continue
        res.add(g)
        queue.extend(member_of_group_map.get(g, []))
      return res

    def human_group_list(gs):
      groups = all_groups_by_id()
      lst = ', '.join(groups[g]['name'] for g in gs)
      return '%d [%s]' % (len(gs), lst)


    LOGGER.info('fetched %s groups', len(all_groups()))
    LOGGER.info('fetched %s groups map', len(get_global_member_of_group_map()))
    LOGGER.info('fetched %s projects', len(all_projects()))
    LOGGER.info('base groups: %s', human_group_list(opts.groups))
    expanded_groups = get_rechable_groups(opts.groups)
    LOGGER.info('base groups included in these groups: %s',
        human_group_list(expanded_groups))

    results = []
    for project, project_info in sorted(all_projects().iteritems()):
      acls = project_acls(project)
      rules_found = groups_in_acls(acls, opts.groups)
      if rules_found:
        results.append((project, rules_found))
        #interact(local=dict(globals().items() + locals().items()))
    LOGGER.info('total projects: %s', len(results))
    pp(results)
    LOGGER.info('just projects names')
    for p, _ in results:
      print p

if __name__ == '__main__':
  Gerrit_meta_config_scanner().run()
