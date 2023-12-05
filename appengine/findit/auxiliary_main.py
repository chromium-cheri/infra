# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from flask import Flask, render_template, request

import gae_ts_mon

from gae_libs import appengine_util

from handlers.code_coverage import export_incremental_coverage_py3
from handlers.code_coverage import export_gerrit_filter_coverage_py3

app = Flask(__name__)


@app.route('.*/coverage/task/gerrit-filter-coverage.*')
def root1():
    return export_gerrit_filter_coverage_py3.HandleGet()


@app.route('.*/coverage/task/incremental-coverage')
def root2():
    return export_incremental_coverage_py3.HandleGet()

# TODO: figure out how to initialize monitoring
# if appengine_util.IsInProductionApp():
#   gae_ts_mon.initialize_prod(auxiliary_coverage_worker_application)

