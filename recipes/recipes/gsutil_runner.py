# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

DEPS = [
  'depot_tools/depot_tools',
  'depot_tools/gsutil',
  'recipe_engine/file',
  'recipe_engine/path',
  'recipe_engine/platform',
  'recipe_engine/properties',
  'recipe_engine/python',
  'recipe_engine/step',
  'recipe_engine/time',
]

import subprocess

def RunSteps(api):
    root_dir = api.path['tmp_base']
    
    #current way time
    start = api.time.time()
    subprocess.call(['git', 'cache', 'populate', '-c', './', 
                             'https://chromium.googlesource.com/chromium/src'])
    end = api.time.time()
    api.step(cmd=None, name='git cache took %.1f seconds' % (end-start))

    #git dir time
    start = api.time.time()
    api.gsutil.download('karenqian', '.git', root_dir, args=['-r'], 
                        multithreaded=True)
    end = api.time.time()
    api.step(cmd=None, name='.git download took %.1f seconds' % (end-start))
    
    #pack download time
    start = api.time.time()
    api.gsutil.download('karenqian', 'pack', root_dir, args=['-r'], 
                        multithreaded=True)
    end = api.time.time()
    api.step(cmd=None, name='/pack download took %.1f seconds' % 
        (end-start))

def GenTests(api):
    yield (
        api.test('linux') +
        api.platform.name('linux') +
        api.properties.generic(
            buildername='test_builder',
            mastername='test_master'))
