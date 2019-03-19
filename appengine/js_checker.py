# Copyright (c) 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Presubmit script for Chromium Infra JS resources."""

import os
import platform
import subprocess
import sys


def RunNode(infra_root, cmd_parts, stdout=None):
  """Runs node from CIPD package under infra repo."""
  # Gets the node path from CIPD which is setup when infra repo is
  # checked out.
  cipd_node =os.path.join(infra_root, 'cipd', 'bin', 'node')
  cmd = ' '.join([cipd_node] + cmd_parts)
  process = subprocess.Popen(
      cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, shell=True)
  stdout, stderr = process.communicate()

  if stderr:
    raise RuntimeError('%s failed: %s' % (cmd, stderr))

  return stdout


def NPMInstall(infra_root):
  """Runs node and install packages."""
  cipd_npm = os.path.join(
      infra_root, 'cipd', 'lib', 'node_modules', 'npm', 'bin', 'npm-cli.js')
  return RunNode(infra_root, [cipd_npm, 'install'])


class JSChecker(object):

  def __init__(self, input_api, output_api, file_filter=None):
    self.input_api = input_api
    self.output_api = output_api
    self.file_filter = file_filter

  def _PathInNodeModules(self, *args):
    """Return the path of the executabl in node module."""
    node_module = self.input_api.os_path.join(
        self.input_api.PresubmitLocalPath(), 'node_modules')
    return self.input_api.os_path.join(node_module, *args)

  def RunESLint(self, args=None):
    infra_root = self.input_api.os_path.dirname(
        self.input_api.PresubmitLocalPath())
    eslint_path = self._PathInNodeModules('eslint', 'bin', 'eslint')

    NPMInstall(infra_root)
    # Runs ESlint on modified files.
    return RunNode(infra_root, [eslint_path] + args)

  def RunESLintChecks(self, affected_js_files, style='stylish'):
    """Runs lint checks using ESLint.

    The ESLint rules being applied are defined in the
    .eslintrc.js configuration file.
    """
    # Extract paths to be passed to ESLint.
    affected_js_files_paths = []
    presubmit_path = self.input_api.PresubmitLocalPath()
    for f in affected_js_files:
      affected_js_files_paths.append(
          self.input_api.os_path.relpath(f.AbsoluteLocalPath(), presubmit_path))

    args = ['--color', '--format', style,
            '--ignore-pattern \'!.eslintrc.json\'']
    args += affected_js_files_paths
    output = self.RunESLint(args=args)

    return [self.output_api.PresubmitError(output)] if output else []

  def RunChecks(self):
    """Check for violations of the JavaScript style guide.

    See https://chromium.googlesource.com/chromium/src/+/master/
    styleguide/web/web.md#JavaScript
    """
    results = []

    affected_files = self.input_api.AffectedFiles(file_filter=self.file_filter,
                                                  include_deletes=False)
    affected_js_files = filter(lambda f: f.LocalPath().endswith('.js'),
                               affected_files)
    if affected_js_files:
      self.input_api.logging.info(
          'Running appengine eslint on %d JS files', len(affected_js_files))
      results += self.RunESLintChecks(affected_js_files)

    if results:
      results.append(self.output_api.PresubmitNotifyResult(
          ('See the JavaScript style guide at '
           'https://chromium.googlesource.com/chromium/src/+/master/'
           'styleguide/web/web.md#JavaScript')))

    return results
