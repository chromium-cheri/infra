# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from flask import Flask

import gae_ts_mon

from frontend.handlers import clusterfuzz_dashboard
from frontend.handlers import clusterfuzz_result_feedback
from frontend.handlers import clusterfuzz_public_dashboard
from frontend.handlers import cracas_dashboard
from frontend.handlers import cracas_result_feedback
from frontend.handlers import crash_config
from frontend.handlers import crash_handler
from frontend.handlers import fracas_dashboard
from frontend.handlers import fracas_result_feedback
from frontend.handlers import triage_analysis
from frontend.handlers import uma_sampling_profiler_dashboard
from frontend.handlers import uma_sampling_profiler_result_feedback
from gae_libs.pipeline_wrapper import pipeline_status_ui


# App Engine pipeline status pages in the default module.
pipeline_status_handler_mappings = [
    ('/_ah/pipeline/rpc/tree', pipeline_status_ui._TreeStatusHandler),
    ('/_ah/pipeline/rpc/class_paths', pipeline_status_ui._ClassPathListHandler),
    ('/_ah/pipeline/rpc/list', pipeline_status_ui._RootListHandler),
    ('/_ah/pipeline(/.+)', pipeline_status_ui._StatusUiHandler),
]

frontend_web_pages_handler_mappings = [
    ('/clusterfuzz/dashboard', 'clusterfuzz_dashboard',
     clusterfuzz_dashboard.ClusterfuzzDashBoard),
    ('/clusterfuzz/public-dashboard', 'clusterfuzz_public_dashboard',
     clusterfuzz_public_dashboard.ClusterfuzzPublicDashBoard),
    ('/clusterfuzz/result-feedback', 'clusterfuzz_result_feedback',
     clusterfuzz_result_feedback.ClusterfuzzResultFeedback),
    ('/clusterfuzz/triage-analysis', 'clusterfuzz_triage_analysis',
     triage_analysis.TriageAnalysis),
    ('/config', 'crash_config', crash_config.CrashConfig),
    ('/cracas/dashboard', 'cracas_dashboard', cracas_dashboard.CracasDashBoard),
    ('/cracas/result-feedback', 'cracas_result_feedback',
     cracas_result_feedback.CracasResultFeedback),
    ('/cracas/triage-analysis', 'cracas_triage_analysis',
     triage_analysis.TriageAnalysis),
    ('/uma-sampling-profiler/dashboard', 'uma_sampling_profiler_dashboard',
     uma_sampling_profiler_dashboard.UMASamplingProfilerDashboard),
    ('/uma-sampling-profiler/result-feedback',
     'uma_sampling_profiler_result_feedback',
     uma_sampling_profiler_result_feedback.UMASamplingProfilerResultFeedback),
    ('/uma-sampling-profiler/triage-analysis',
     'uma_sampling_profiler_triage_analysis', triage_analysis.TriageAnalysis),
    ('/fracas/dashboard', 'fracas_dashboard', fracas_dashboard.FracasDashBoard),
    ('/fracas/result-feedback', 'fracas_result_feedback',
     fracas_result_feedback.FracasResultFeedback),
    ('/fracas/triage-analysis', 'fracas_triage_analysis',
     triage_analysis.TriageAnalysis),
    ('/_ah/push-handlers/crash/fracas', 'push_handlers_fracas',
     crash_handler.CrashHandler),
    ('/_ah/push-handlers/crash/cracas', 'push_handlers_cracas',
     crash_handler.CrashHandler),
    ('/_ah/push-handlers/crash/clusterfuzz', 'push_handlers_clusterfuzz',
     crash_handler.CrashHandler),
    ('/_ah/push-handlers/regression/uma-sampling-profiler',
     'push_handlers_uma_sampling_profiler', crash_handler.CrashHandler),
]

frontend_app = Flask(__name__)
for url, name, handler in frontend_web_pages_handler_mappings:
  frontend_app.add_url_rule(
      url,
      endpoint=name,
      view_func=handler().Handle,
      # TODO(nbilling): maybe this should be more precise per URL?
      methods=['GET', 'POST'])

# TODO(crbug.com/1322775) Migrate away from the shared prodx-mon-chrome-infra
# service account and change to gae_ts_mon.initialize_prod()
gae_ts_mon.initialize_adhoc(frontend_app)
