# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json
import logging
import difflib

from google.appengine.ext import ndb

from common.findit_http_client import FinditHttpClient
from libs import time_util
from gae_libs.gitiles.cached_gitiles_repository import CachedGitilesRepository
from model.code_coverage import CoverageReportModifier
from model.code_coverage import FileCoverageData
from model.code_coverage import PostsubmitReport
from services import bigquery_helper
from services.code_coverage import code_coverage_util
from services.code_coverage import diff_util

# This should be in sync with allowed file types during code generation
# See https://bit.ly/37aP7Vg
_CLANG_SUPPORTED_EXTENSIONS = [
    '.mm', '.S', '.c', '.hh', '.cxx', '.hpp', '.cc', '.cpp', '.ipp', '.h', '.m',
    '.hxx'
]
# List of builders for which coverage metrics to be exported.
# These should be ci builders.
_SOURCE_BUILDERS = {
    'linux-code-coverage': _CLANG_SUPPORTED_EXTENSIONS,
    'win10-code-coverage': _CLANG_SUPPORTED_EXTENSIONS,
    'android-code-coverage': ['.java'],
    'android-code-coverage-native': _CLANG_SUPPORTED_EXTENSIONS,
    'ios-simulator-code-coverage': _CLANG_SUPPORTED_EXTENSIONS,
    'linux-chromeos-code-coverage': _CLANG_SUPPORTED_EXTENSIONS,
    'linux-code-coverage_unit': _CLANG_SUPPORTED_EXTENSIONS,
    'win10-code-coverage_unit': _CLANG_SUPPORTED_EXTENSIONS,
    'android-code-coverage_unit': ['.java'],
    'android-code-coverage-native_unit': _CLANG_SUPPORTED_EXTENSIONS,
    'ios-simulator-code-coverage_unit': _CLANG_SUPPORTED_EXTENSIONS,
    'linux-chromeos-code-coverage_unit': _CLANG_SUPPORTED_EXTENSIONS,
}
_CHROMIUM_SERVER_HOST = 'chromium.googlesource.com'
_CHROMIUM_GERRIT_HOST = 'chromium-review.googlesource.com'
_CHROMIUM_PROJECT = 'chromium/src'
_CHROMIUM_REPO = CachedGitilesRepository(
    FinditHttpClient(),
    'https://%s/%s.git' % (_CHROMIUM_SERVER_HOST, _CHROMIUM_PROJECT))


def _GetFeatureCommits(hashtag):
  """Returns merged commits corresponding to a feature.

  Args:
    hashtag (string): Gerrit hashtag corresponding to the feature.

  Returns:
    A list of dict which looks like
    {
      'feature_commit' : c1
      'parent_commit': c2
      'files': list of files affected as part of the commit
      'cl_number': Change num of the gerrit CL
    }
    where c1 is the commit_hash corresponding to a feature CL
    submitted as part of the feature and c2 is the hash of the parent commit of
    c1.
  """
  changes = code_coverage_util.FetchMergedChangesWithHashtag(
      _CHROMIUM_GERRIT_HOST, _CHROMIUM_PROJECT, hashtag)
  commits = []
  for change in changes:
    commit = change['current_revision']
    parent_commit = change['revisions'][commit]['commit']['parents'][0][
        'commit']
    files = change['revisions'][commit]['files'].keys()
    cl_number = change['_number']
    commits.append({
        'feature_commit': commit,
        'parent_commit': parent_commit,
        'files': files,
        'cl_number': cl_number
    })
  return commits


def _GetInterestingLines(latest_lines, feature_commit_lines,
                         parent_commit_lines):
  """Returns interesting_lines in latest_lines corresponding to a feature commit

  interesting_lines are defined as lines, which were modified/added at feature
  commit and have not been modified/deleted since.

  Args:
    latest_lines (list): A list of strings representing the content of a file
      in latest coverage report.
    feature_commit_lines (list): A list of strings representing the content of a
      file right after the feature commit was merged.
    parent_commit_lines (list): A list of strings representing the content of a
      file right before the feature commit was merged.

  Returns:
    A set of integers, representing interesting line numbers in latest_lines.
    Line numbers start from 1.
  """

  def _GetUnmodifiedLinesSinceCommit(latest_lines, commit_lines):
    if not commit_lines:
      return []
    diff_lines = [
        x
        for x in difflib.unified_diff(latest_lines, commit_lines, lineterm='')
    ]
    unchanged_lines = (
        diff_util.generate_line_number_mapping(diff_lines, latest_lines,
                                               commit_lines).keys())
    return unchanged_lines

  lines_unmodified_since_feature_commit = _GetUnmodifiedLinesSinceCommit(
      latest_lines, feature_commit_lines)
  lines_unmodified_since_parent_commit = _GetUnmodifiedLinesSinceCommit(
      latest_lines, parent_commit_lines)

  interesting_lines = [
      x for x in range(1,
                       len(latest_lines) + 1)
      if x in lines_unmodified_since_feature_commit and
      x not in lines_unmodified_since_parent_commit
  ]
  return set(interesting_lines)


def _GetFeatureCoveragePerFile(postsubmit_report, interesting_lines_per_file):
  """Returns line coverage metrics for interesting lines in a file.

  Args:
    postsubmit_report (PostsubmitReport): Full codebase report object containing
      metadata required to fetch filecoverage report e.g. builder, revision etc.
    interesting_lines_per_file (dict): A mapping from filepath to the set of
    interesting lines.

  Returns:
    A tuple of dict and a set. The dict has filepath as key and value
    representing File proto at https://bit.ly/3yry0KR, which contains line
    coverage metric limited to only interesting lines.
    The set contains file names for which no coverage was found.
  """
  coverage_per_file = {}
  files_with_missing_coverage = set()
  for file_path in interesting_lines_per_file.keys():
    file_coverage = FileCoverageData.Get(
        postsubmit_report.gitiles_commit.server_host,
        postsubmit_report.gitiles_commit.project,
        postsubmit_report.gitiles_commit.ref,
        postsubmit_report.gitiles_commit.revision, file_path,
        postsubmit_report.bucket, postsubmit_report.builder)
    if not file_coverage:
      files_with_missing_coverage.add(file_path)
      continue
    total = 0
    covered = 0
    # add a dummy range to simplify logic
    interesting_line_ranges = [{'first': -1, 'last': -1}]
    for line_range in file_coverage.data['lines']:
      for line_num in range(line_range['first'], line_range['last'] + 1):
        if line_num in interesting_lines_per_file[file_path]:
          total += 1
          if line_num == interesting_line_ranges[-1]['last'] + 1:
            interesting_line_ranges[-1]['last'] += 1
          else:
            # Line range gets broken by an uninteresting line
            interesting_line_ranges.append({
                'first': line_num,
                'last': line_num,
                'count': line_range['count']
            })
          if line_range['count'] != 0:
            covered += 1
    if total > 0:
      coverage_per_file[file_path] = {
          'path': file_path,
          'lines': interesting_line_ranges[1:],
          'summaries': [{
              'name': 'line',
              'total': total,
              'covered': covered
          }],
          'revision': postsubmit_report.gitiles_commit.revision
      }
  return coverage_per_file, files_with_missing_coverage


def _CreateModifiedFileCoverage(coverage_per_file, postsubmit_report, feature):
  """Creates file coverage entities corresponding to a modifier.

  Args:
    coverage_per_file (dict): The dict has filepath as key and value
          representing File proto at https://bit.ly/3yry0KR.
    postsubmit_report (PostsubmitReport): Full codebase coverage report from
          which modified reports are derived.
    feature (dict): Map containing feature hashtag and 
                      corresponding CoverageReportModifier id.
  """

  def FlushEntities(entries, total, last=False):
    # Flush the data in a batch and release memory.
    if len(entries) < 100 and not (last and entries):
      return entries, total
    ndb.put_multi(entries)
    total += len(entries)
    logging.info('Dumped %d coverage data entries for feature %s', total,
                 feature['gerrit_hashtag'])
    return [], total

  entities = []
  total = 0
  for file_path in coverage_per_file:
    entities.append(
        FileCoverageData.Create(
            server_host=postsubmit_report.gitiles_commit.server_host,
            project=postsubmit_report.gitiles_commit.project,
            ref=postsubmit_report.gitiles_commit.ref,
            revision=postsubmit_report.gitiles_commit.revision,
            path=file_path,
            bucket=postsubmit_report.bucket,
            builder=postsubmit_report.builder,
            data=coverage_per_file[file_path],
            modifier_id=feature['modifier_id']))
    entities, total = FlushEntities(entities, total, last=False)
  FlushEntities(entities, total, last=True)


def _CreateBigqueryRows(postsubmit_report, feature, coverage_per_file,
                        files_with_missing_coverage):
  """Create bigquery rows for files modified as part of a feature.

  Args:
    postsubmit_report (PostsubmitReport): Full codebase report object containing
      metadata corresponding to the report e.g. builder, revision etc.
      feature (dict): Map containing feature hashtag and 
                      corresponding CoverageReportModifier id.
      coverage_per_file (dict): Mapping from file_path to the coverage data
                              corresponding to interesting lines in the file.
      files_with_missing_coverage(set): A set of files for which coverage info
                                        was not found.

  Returns:
    A list of dict objects whose keys are column names and values are column
    values corresponding to the schema of the bigquery table.
  """
  bq_rows = []
  for file_path in coverage_per_file.keys():
    bq_rows.append({
        'project':
            postsubmit_report.gitiles_commit.project,
        'revision':
            postsubmit_report.gitiles_commit.revision,
        'builder':
            postsubmit_report.builder,
        'gerrit_hashtag':
            feature['gerrit_hashtag'],
        'modifier_id':
            feature['modifier_id'],
        'path':
            file_path[2:],
        'total_lines':
            coverage_per_file[file_path]['summaries'][0]['total'],
        'covered_lines':
            coverage_per_file[file_path]['summaries'][0]['covered'],
        'commit_timestamp':
            postsubmit_report.commit_timestamp.isoformat(),
        'insert_timestamp':
            time_util.GetUTCNow().isoformat()
    })
  for file_path in files_with_missing_coverage:
    bq_rows.append({
        'project': postsubmit_report.gitiles_commit.project,
        'revision': postsubmit_report.gitiles_commit.revision,
        'builder': postsubmit_report.builder,
        'gerrit_hashtag': feature['gerrit_hashtag'],
        'modifier_id': feature['modifier_id'],
        'path': file_path[2:],
        'total_lines': None,
        'covered_lines': None,
        'commit_timestamp': postsubmit_report.commit_timestamp.isoformat(),
        'insert_timestamp': time_util.GetUTCNow().isoformat()
    })
  return bq_rows


def _GetActiveFeatureModifers():
  """Return a list of hashtags for which coverage is to be generated."""
  query = CoverageReportModifier.query(
      CoverageReportModifier.server_host == _CHROMIUM_SERVER_HOST,
      CoverageReportModifier.project == _CHROMIUM_PROJECT,
      CoverageReportModifier.is_active == True)
  features = []
  for x in query.fetch():
    features.append({
        'gerrit_hashtag': x.gerrit_hashtag,
        'modifier_id': x.key.id()
    })
  return features


def _GetFileContentAtCommit(file_path, revision):
  """Returns lines in a file at the specified revision.

  Args:
    file_path (string): chromium/src relative path to file whose content is to
      be fetched. Must start with '//'.
    revision (string): commit hash of the revision.

  Returns:
    A list of strings representing the lines in the file. If file is not found
    at the specified revision, an empty list is returned.
  """
  assert file_path.startswith('//'), 'All file path should start with "//".'
  content = _CHROMIUM_REPO.GetSource(file_path[2:], revision)
  return content.split('\n') if content else []


def _ExportFeatureCoverage(postsubmit_report):
  """Exports coverage metrics to Bigquery for 'watched' features.

  Args:
    postsubmit_report(PostsubmitReport): Full codebase report which acts as
                        input to the algorithm for finding coverage per feature.
  """
  files_deleted_at_latest = set()

  for feature in _GetActiveFeatureModifers():
    interesting_lines_per_file = {}
    commits = _GetFeatureCommits(feature['gerrit_hashtag'])
    for commit in commits:
      for file_path in commit['files']:
        if not any([
            file_path.endswith(extension)
            for extension in _SOURCE_BUILDERS[postsubmit_report.builder]
        ]):
          continue
        file_path = '//' + file_path
        if file_path in files_deleted_at_latest:
          continue
        latest_lines = _GetFileContentAtCommit(
            file_path, postsubmit_report.gitiles_commit.revision)
        if not latest_lines:
          files_deleted_at_latest.add(file_path)
          continue

        feature_commit_lines = _GetFileContentAtCommit(file_path,
                                                       commit['feature_commit'])
        assert feature_commit_lines

        parent_commit_lines = _GetFileContentAtCommit(file_path,
                                                      commit['parent_commit'])

        interesting_lines = _GetInterestingLines(latest_lines,
                                                 feature_commit_lines,
                                                 parent_commit_lines)
        interesting_lines_per_file[file_path] = interesting_lines_per_file.get(
            file_path, set()) | interesting_lines

    coverage_per_file, files_with_missing_coverage = _GetFeatureCoveragePerFile(
        postsubmit_report, interesting_lines_per_file)
    _CreateModifiedFileCoverage(coverage_per_file, postsubmit_report, feature)
    bq_rows = _CreateBigqueryRows(postsubmit_report, feature, coverage_per_file,
                                  files_with_missing_coverage)
    if bq_rows:
      bigquery_helper.ReportRowsToBigquery(bq_rows, 'findit-for-me',
                                           'code_coverage_summaries',
                                           'feature_coverage')
      logging.info('Rows added for feature %s = %d', feature['gerrit_hashtag'],
                   len(bq_rows))


def _GetAllowedBuilders():
  return _SOURCE_BUILDERS


def ExportFeatureCoverage():
  hashtags = [
      "AdaptiveButton", "AndroidDarkSearch", "ChromeActivity", "CodeHealth",
      "CrOS-HDRnet", "LanguageSettingsUpdateCleanup", "MPArch", "NHTH",
      "Prerender", "ReplayTests", "Sheriff", "TransformInterop", "a11y", "aadc",
      "accelerators", "accelerometer", "accessibility",
      "accessibility-improments-on-chrome", "accuracy-tips", "accuracytips",
      "action-synth", "activescriptwrappables", "activity-bit", "ad-metrics",
      "adaptivebutton", "add-a-field-trial-for-coep", "add-a-switch-to-chrome",
      "add-about", "add-an-entry-in-chrome", "add-another-backface-visibility",
      "add-chrome", "add-dm-token-to-chrome", "add-expectations-from-https",
      "add-explicit-type-conversions-where-necessary", "add-feature-flag",
      "add-fieldtrial-testing-config",
      "add-flag-for-ime-settings-in-settings-to-chrome",
      "add-is-mbb-enabled-to-chrome",
      "add-logging-for-credit-card-field-rationalization-to-chrome",
      "add-merchant-viewer-feature-to-chrome",
      "add-missing-visitors-for-webappspecifics-and-webappiconinfo-in-chrome",
      "add-new-mirroringlibcaststreamingsession-about", "add-new-policy",
      "add-passthrough-command-decoder-flag-in-chrome",
      "add-playbackspeedbutton-to-chrome", "add-policy-prefs-in-chrome",
      "add-policy-status-in-exported-json-from-chrome",
      "add-projector-feature-flag-to-about", "add-request-deep-scan-to-chrome",
      "add-shelf-drag-to-pin-to-chrome",
      "add-test-for-container-queries-affecting-overflow", "add-tests-for-name",
      "add-the-dawn-toggle-name-info-to-about", "add-to-homescreen-iph",
      "add-trusted-vault-opt-in-link-to-chrome",
      "add-user-population-to-chrome",
      "add-wpt-for-blocked-navigation-to-about", "adding-a-chrome",
      "adding-chrome", "addressed-feedback-from-https", "addresstrackerlinux",
      "adjust-test-expectation-given-support-for-transform", "admetrics",
      "adv-monitoring", "af-offers", "af-wallet", "again",
      "agentschedulinggroup", "allow-squashing-of-opacity",
      "also-clamp-animation-scale-with-will-change", "alt-tab",
      "always-replace-on-synchronous-about", "ambient", "android", "android-11",
      "android-autofill", "android-build", "android-infobars",
      "android-pip-api", "android-test", "android-test-runner",
      "android-webview", "android-webview-and-apps", "androidbase",
      "androidspc", "androidspcv2", "androidspcv3", "androidx",
      "androidx-packager", "angle", "animation", "animation-builder",
      "anonymous-iframe", "api-keys", "apitrace", "app-history", "app-identity",
      "app-language-prompt", "app-list", "app-management", "app-menu",
      "app-migration", "app-mode", "app-service", "app-shell",
      "appbrowsercontroller", "appcache", "appcontrollermac", "apphistory",
      "appidentity", "applistbubble", "apply-clip-to-cull-rect-for-overflow",
      "appservice", "appsfetcher", "arc-a11y", "arc-ime", "arc-nearby",
      "arc-nearby-share", "arc-nearbyshare", "arc-notifications",
      "arc-overlays", "arcintenthelper", "arcscreencapture", "arcvm",
      "arraybuffer", "asan", "ash-chrome", "ash-features", "ash-hats",
      "ash-shelf", "aspect-ratio", "aspectratio", "assistant",
      "assistant-proto", "assistive", "assistive-window",
      "aswebauthenticationsession", "attribtion-reporting",
      "attribution-reporting", "audio-capture", "audio-player", "audio-webui",
      "audio-webui-page", "aura", "authpolicy", "auto-disable-accessibility",
      "auto-generate-grd-file-for-chrome", "auto-nav", "auto-screen-brightness",
      "autocorrect", "autofill", "autofill-and-password-manager-internals",
      "autofill-assisstant", "autofill-assistant", "autofill-passwords",
      "autofillassistant", "autofillkeyboardaccessoryintegrationtest",
      "autoifll", "automated", "automated-commit", "autotest",
      "autotest-private", "autotest-private-api", "avfoundationcapturev2",
      "aw-autofill", "aw-dark-mode", "aw-docs", "aw-finch", "aw-safemode",
      "aw-uma", "ax-dump-testing", "ax-dump-testsuite", "ax-dump-tools",
      "ax-dump-tree", "ax-inspect", "ax-inspect-mac-scripting",
      "ax-inspect-script", "ax-inspect-scripting", "ax-mac-merge", "ax-script",
      "ax-scripting", "b4p-cleanup", "b4pay-ios", "back-gesture",
      "backforwardcache", "backgroun-download", "background-download",
      "background-fetch", "background-mode", "backgroundfetch", "backgrounds",
      "backoffentryserializer", "base", "base-allocator",
      "base-bind-callback-conversion", "base-bind-conversion", "base-tracing",
      "baselines", "battery", "benchmark", "benchmarking", "benmarking",
      "bento", "bento-bar", "bento-v1", "bento_v1", "bfcache", "bgfetch",
      "billing", "bind-gen", "binding", "bindings", "bioauthforpwdfill",
      "bioauthpwdfill", "bioauthpwdfilling", "bling-scheduler", "blink",
      "blink-bindings", "blink-gc-plugin", "blink-leak-detection",
      "blink-scheduler", "blink-web-tests", "blinkpy", "blitrgbatoyuva",
      "blobs", "block-in-inline", "bluetooth", "bookmark-paths", "bookmarks",
      "bookmarks-webui", "bordered-keys", "borealis", "branch", "branch-only",
      "brandedbuild", "breadcrumbs", "breakoutbox", "browser", "browser-tests",
      "browsercreation", "browserswitch-webui", "browserswitcher",
      "browsing-data", "browsingdatalifetime-policy", "bug-fix", "build",
      "build-deps", "build-gn", "build-py", "build-sheriff", "buildbucket-dev",
      "buildfix", "cache-storage", "cachestorage", "calayerresult",
      "calculator-key", "camera", "cannedcookiehelper", "canonical-cookie",
      "canonicalcookie", "canonicalise-file", "canvas", "canvas2d",
      "canvascapture", "canvascaputre", "captioningcontroller", "capture",
      "capture-handle", "capture-mode", "capture-mode-projector",
      "capture-navigations-to-chrome", "capture-ribbon", "capture_mode",
      "capturehandle", "capturepicker", "carenderer", "cartv2", "cast",
      "cast-core", "cast-feedback", "cast-mrp", "cast-streamin",
      "cast-streaming", "cast2class", "categories", "cbcm-ios", "cbe-fixit",
      "cbui", "cc-metrics", "cert-manager", "certificate-manager",
      "cfm-r90-cp-hotlog", "ch-r", "check-image-policy-for-chrome", "chime",
      "chos", "chrome", "chrome-apps-deprecation", "chrome-bookmarks",
      "chrome-os", "chromeactivity", "chromebox-for-meeting",
      "chromebox-for-meetings", "chromecart", "chromecast", "chromedriver",
      "chromelabs", "chromeos", "chromeos-components-bluetooth",
      "chromeos-d-bus", "chromeos-dbus", "chromeos-gfx-video", "chromeshine",
      "chromesubresourcefilterclient", "chromevox", "chromevox-hint",
      "chromevox-tutorial", "chromium-src", "chromium-src-presubmit",
      "cl-title", "clang", "clang-build", "clang-build-script",
      "clang-package-script", "clang-packaging", "clang-packaging-script",
      "clang-rolls", "clang-tidy", "clang-update", "clang-update-script",
      "clang-upload-revision", "clang-upload-revision-script",
      "clang-upload-script", "clank", "clank-cbcm", "clank-dynamic-update",
      "clank-fre", "clean-up", "clean-up-an-unused-function", "cleanup",
      "cleanup-expire-history-backend", "clear-browsing-data-android",
      "clearbrowsingdata", "clearonexit", "client-hints", "clipboard",
      "clipboard-api", "clipdata", "close-about", "cloud-policy", "cloud-print",
      "cluster-temeltry", "code-cache", "code-cleanup", "code-healt",
      "code-health", "code-health-rotation", "code-inclusion", "codehealth",
      "coep", "coepforsharedworker", "coil", "color", "color-provider",
      "colorimetry", "commander", "commandupdater", "component-updater",
      "components", "components-arc", "components-metrics", "components-readme",
      "components-safe-browsing", "components-ui", "componentupdater",
      "composite-bgcolor-animation", "composite-opacity", "compositeafterpaint",
      "compositebgcoloranimation", "compositeclippathanimations",
      "compositingbasedthrottling", "compute-pressure", "compute-pressure-api",
      "conectivity-diagnostics", "confirmation-alert",
      "connectivity-diagnostics", "container",
      "container-image-should-have-docker", "content", "content-app",
      "content-nav-policy", "content-previews", "content-settings",
      "content-visibility", "contentcapture", "contentsettings",
      "contenttranslatedriver", "context-aware-access-signals",
      "context-aware-signals", "context-menu", "contextawaresignals",
      "conversions", "convert-chrome-untrusted", "convertrgbatoyuvamailboxes",
      "cookie-store", "cookiebrowsertest", "cookiecontrols", "cookies",
      "cookiestoremanagertest", "cookiestoresamesitetest", "coop",
      "coop-isolation", "copyexternalimagetotexture",
      "copyimagebitmaptotexture", "copyoutputrequest", "copyoutputresult",
      "coruscate", "counter-style", "cppgc", "cpu-profiler", "cr-slider",
      "cras", "crash", "crash-fix",
      "crash-getting-label-inside-of-content-visibility", "crash-tentative-fix",
      "crashes-ui", "create-new-chrome-untrusted", "creation",
      "credential-provider", "credentialless", "crelements", "crexpandbutton",
      "cronet", "cros", "cros-applist", "cros-bluetooth", "cros-cellul",
      "cros-cellular", "cros-colors", "cros-connectivity", "cros-device-name",
      "cros-esim-policy", "cros-general", "cros-gfx-video", "cros-healthd",
      "cros-media-app", "cros-metrics", "cros-network", "cros-networking",
      "cros-phonehub", "cros-setting", "cros-settings", "cros-shelf",
      "cros-suggest", "cros-telemetry-app", "cros-termina",
      "cros-trafficcounters", "cros-vcd", "cros-vpn", "cros-webapks",
      "cros-webui", "crosapi", "croscellular", "croscellularuseattachapn",
      "crosnetworking", "crossdevice", "crossoriginisolated", "crostini",
      "cryptauth", "cryptohome", "css-contain", "css-flex",
      "css-flex-aspect-ratio", "css-flex-tables", "css-flex-tablesng",
      "css-flexbox", "css-fonts", "css-grid", "css-highlight-painting",
      "css-layout", "css-scroll-anchoring", "css-tables", "css-text", "csx-poc",
      "cups-proxy", "customization-bubble", "customize-themes", "cwv-devtools",
      "d-bus", "dark-mode", "datachannel", "datalist", "dawn", "dbus",
      "dcheck-fixit", "dcheck-on-cros", "dcscan", "debug", "debug-daemon",
      "debug-info", "default-apps", "default-enable-h3",
      "default-omnibox-https", "default-promo", "default-pwas",
      "default-web-apps", "demo-mode", "demomode", "deprecate-plan-b", "deps",
      "desk-template", "desk-templates", "desks", "desks-template", "desktop",
      "desktop-hats", "desktop-pwa", "desktop-pwas",
      "desktop-pwas-for-chromeos", "desktop-sharing-hub",
      "desktop-ui-benchmark", "desktopcapturedevicemac", "desktopscreenshot",
      "desktopscreenshots", "desktopsessionmetricsprovider",
      "desktopsharinghub", "desktopspcv3", "destkop-ui-benchmark",
      "destroyprofileonbrowserclose", "detachedresourcerequesttest", "dev-ui",
      "device", "device-chooser", "device-log", "device-posture",
      "device-posture-api", "device-trust", "devicecloudpolicyinitialier",
      "devicemanagementservice", "devicesync", "devicesync-v2", "devtools",
      "devtools-cwv", "devtools-interception", "diaganostics", "diagnostics",
      "dictation", "diganostics", "dino-game", "dino-widget", "direct-sockets",
      "disable-ats-on-win-builders-in-try", "disable-browse", "disable-chrome",
      "disable-failing-test", "disable-test", "disables-browse",
      "discardable-memory", "display", "display-csd-tags-on-chrome",
      "display-tflite-information-from-csd-pings-on-chrome", "displaylist",
      "distillerpagewebcontents", "dlcservice", "docs", "documentation",
      "dom-distiller", "domurl", "download", "download-controller",
      "download-later", "download-later-v2", "download-location",
      "download-message-ui", "download-notification",
      "download-progress-message", "download-service", "downloadcontroller",
      "downloads", "downloads-webui", "dpwa", "dpwa-testing", "dpwas", "dr-dc",
      "draft", "drag-spec", "dragdrop", "drive", "driveV2", "drivev2", "dwpas",
      "dwthplatform", "dynamic content scripts", "dynamic-update",
      "early-hints", "eche", "eche-swa", "editcontext", "editing", "editingng",
      "effectively-revert-https", "element-reflection", "emoji-picker",
      "emoji-suggest", "empties", "empties-cleanup", "emulator", "enable-coep",
      "encryption-migration", "enrollmentscreen",
      "enterprise-platformkeys-api-tests", "enterprise-policy",
      "enterprise-profile", "enterprise-reporting", "entity-latency", "enum",
      "enums", "epts", "error-page", "esim", "eulascreen", "event-rewrites",
      "events", "eventtargetdata", "experiment", "experiment-in-beta",
      "explicitly-set-opsz-to-default-for-font-optical-sizing",
      "explicitlyallowednetworkports", "exploration", "explore",
      "extend-expiry-milestone-of-chrome", "extension", "extension-bindings",
      "extension-coi", "extension-crossoriginisolation",
      "extension-permissions-histograms", "extension-side-panel",
      "extensioninstalldialogviewtest", "extensionplatformkeysservice",
      "extensions", "extensions-bindings", "extensions-click-to-script",
      "extensions-coi", "extensions-cookiesapitest", "extensions-docs",
      "extensions-metrics", "extensions-ui", "extensionsamesitecookiestest",
      "external-intents", "eyedropper-api", "fakeprovidedfilesystem",
      "fast-pair", "fastcall", "fastpair", "favicons",
      "fcminvalidationservicebase", "feat", "feature-engagement", "features",
      "feed", "feed-launch-reliability-logging", "feedback", "fenced-frames",
      "fido", "field-trials", "fieldset", "fieldset-ng", "fieldtrial",
      "file-handling", "file-manager", "file-system", "file-system-api",
      "file-system-operations", "fileapi", "files", "files-app",
      "files-app-test", "files-ng", "files-swa", "filesapp", "filesbanner",
      "filesbanners", "filesystem", "filesystemconnector",
      "filter-to-install-only-per-profile", "finale", "finch", "firebase-sdk",
      "firstrun", "flag-metadata", "flags", "flags-ui", "flake", "flaky",
      "flaky-test-fix", "flaky-tests", "flakytests", "flatland",
      "flatlandclientnativepixmapfactory", "fledge", "floc", "floss",
      "follow-management", "follow-management-activity", "follow-up",
      "follow-up-cl-for-https", "font-access", "fontaccess", "fonts",
      "fonts-access", "formatModules", "formatmodules", "frametree",
      "frameworks-roll", "fsc-integration-tests", "fuchsia", "full-restore",
      "fullscreen", "fullscreen-shortcut", "fusebox", "gamepad", "gardening",
      "gcmarkingnoallocwebtimeranges", "gcpw", "generate-gradle",
      "generatedcodecache", "generic-sensor", "geolocation", "geometry",
      "gessturenav", "gesturenav", "git-source-editor", "glimageiosurface",
      "glinux-chromeos", "gmc-v2", "gmnext", "gn-check", "googletest",
      "gpu-and-google-apis", "gpu-arc-vda", "gpu-driver-bug-workarounds",
      "gpu-ipc", "gpu-mojo-media-client", "gpu-python-3",
      "gpumemorybuffervideoframepool", "gpuprocesshost", "grammar", "gridng",
      "grit", "gurl", "gurl-siteforcookies", "gwp-asan", "handwriting",
      "hangwatcher", "harfbuzz", "hats", "hats-next", "headless",
      "headless-m90", "heap", "help-app", "help-app-launcher-search",
      "help-app-provider", "help-app-ui", "highlight-api", "highlighting",
      "hisoryexc", "hisotryexc", "histogram", "histogram-owners", "histograms",
      "history", "history-favicons", "history-intervention", "history-webui",
      "historyexc", "hittesting", "host", "hover-cards", "html", "html-spec",
      "htmlcanvaselement", "htmlmediaelement", "http-cache", "https",
      "https-only-mode", "httputil", "hud-display", "hugepage-text", "hwr-nacl",
      "i18n-shortcuts", "idle", "iframes", "image-descriptions",
      "image-fetcher", "image-loader", "imagedata", "imagedecoder", "images",
      "imagewriterprivate", "ime-service", "ime-settings-in-settings",
      "improve-logging-in-the-chrome", "improve-uaf-instrumentation-for-https",
      "in-devicemanagementservice", "include-analysis", "inclusive-languate",
      "incntp", "incognito", "increase-coep", "indexeddb", "inert",
      "inflate-expansion-bounds-when-expand-cull-rect-for-will-change",
      "infobars", "infra", "inprocessbrowsertest", "input",
      "install-build-deps", "instant", "instant-start", "integration-tests",
      "intent-handling", "intenthandling", "interestgroups",
      "internalpopupmenu", "internals", "intersectionobserver", "intl",
      "introduce-new-policy-source", "ios-12-cleanup", "ios-enterprise",
      "ios-enterprise-enterprise", "ios-fre", "ios-fuzzing", "ios-password",
      "ios-passwords", "ios-policy", "ios-sh", "ios-showcase", "ios15",
      "ipendpoint-fromsockaddr", "iwyu", "jank", "javasript",
      "jinglethreadwrapper", "jpeg", "jpeg-xl", "js-code-coverage", "jsdoc2ts",
      "jsonschemacompiler", "keepalive-shutdown", "kerberos",
      "keyboard-tooltip", "keypermissions", "keypermissionsservice",
      "keystoreservice", "kurl", "lacros", "lacros-certs", "lacros-commands",
      "lacros-eve-perf", "lacros-move", "lacros-shelf", "lacros-skew-tests",
      "lacros-syd", "lang-settings", "langid", "language", "language-packs",
      "languagesettings", "languagesplits", "largestcontentfulpaint", "laros",
      "latency", "launcher", "launcher-favicons", "launchpad", "layer",
      "layout", "layout-ng", "layoutinstability", "layoutng",
      "layoutngtextcombine", "legacywebrtcvideoframeadapter", "leveldb",
      "leveldb-proto", "libaom", "libasistantv2", "libassistant-v2",
      "libassistantv2", "libc-build", "libfuzzer", "libwebp", "lifetimeassert",
      "link-doctor-deprecation-android", "linux", "linux-deb", "linux-host",
      "linux-proxy-autoconfig-for-kde", "linux-sandbox", "litevideo",
      "live-caption", "livetests", "load-time-data", "loader", "loading",
      "loadtimedata", "local-search-service", "localstorage",
      "log-ablation-to-chrome", "log-repeated-field-rationalization-in-chrome",
      "logging", "login", "longscreenshots", "longtaskdetector", "lookalikes",
      "lsan", "mac-lto", "mac-size-check", "maca11y", "maca11y-crash",
      "macdesktopcapturev2", "macos", "macos-capture", "macos-linux", "macpwas",
      "macviews", "magnifier", "make-android", "make-chrome",
      "management-webui", "managepasswordsuicontroller-cleanup", "master-main",
      "material-next", "mathml", "media", "media-app", "media-controls",
      "media-feeds", "media-galleries", "media-notification", "media-remoting",
      "media-router", "media-session-android", "media-ux-team", "mediaapp",
      "mediacapabilities", "mediacodec", "mediafoundationasynch264encoding",
      "mediafoundationrenderer-output", "mediapicker", "mediasession",
      "mediasessioncontrollersmanagertest", "mediastream",
      "mediastreamaudioprocessor", "mediastreams", "mediastreamtrack", "memlog",
      "memories", "memory", "memory-dump", "menu-scroll-view-container",
      "merchant", "merchanttrust", "message", "messages", "messagse", "metal",
      "metric", "metrics", "metrics-owners", "mfill", "mice",
      "micgainsliderview", "migrate-chrome", "mini-installer", "minidumpupload",
      "minidumpuploadjobservice", "minormode",
      "missing-unblock-of-load-event-in-display", "mix-dl", "module",
      "moduleinspector", "modules", "mojo", "mojo-docs", "mojo-js-bindings",
      "mojo-public", "mojojs", "mojolpm", "motionmark",
      "mousehoverableelement-mixin", "mpaarch", "mparch", "mse-in-workers",
      "mse-webm", "multi-files-in-api-cc", "multi-files-in-loader",
      "multi-instance", "multidevice-setup", "multipaste",
      "multiplanesoftwarevideosharedimages", "multiwindow", "mutlipaste",
      "nacl-sdk", "nadc", "native-client-sdk", "nativeio", "navigation",
      "navigation-view", "nearby", "nearby-share", "net-export", "net-fuchsia",
      "network", "network-config", "network-diagnostics", "network-health",
      "network-service", "network-state-ui", "networkconfigurationupdater",
      "networkportaldialog", "new-connection-security-indicators",
      "new-license-packaged-flow", "new-maximum-flex-size-rule",
      "new-security-indicators-for-omnibox", "newtabui", "night-mode", "nigori",
      "noise_cancellation_to_m92", "non-modal-promo", "nostateprefetch",
      "not-for-landing", "not-for-review", "not-ready-for-landing",
      "not-ready-for-review", "note", "note-taking", "notes", "notetaking",
      "notification", "notification-perf", "notification-scheduler",
      "notificationrevamp", "notifications", "ntp-tiles-internals", "ocmock",
      "odd-size-video", "off-thread-css-paint", "offer", "offer-notificaiton",
      "offer-notification", "offline-dictation", "offline-measurements",
      "offline-page", "offlinelogin", "oilpan-library", "omnibox",
      "omnibox-https-upgrading", "omnibox-security-indicators", "ondemand-at",
      "one-copy-canvas", "onecopycanvascapture", "onionsoup", "oobe",
      "oobe-assistant", "oobe-assistant-flow", "oobe-cleanup",
      "oobe-enrollmentscreen", "oobe-histograms", "oobe-marketing-opt-in",
      "oobe-osinstallscreen", "oobe-termsofservice", "oobe-test-api",
      "open-screen", "open-url", "openscreen", "optguide", "optimization-guide",
      "optimizationguide", "optimize-webui", "optimized-frame-passing", "opus",
      "orderfile", "origin-trial", "origin_list_flags", "origintrial",
      "origintrials", "os-about-page", "os-install", "os-network-settings",
      "os-settings", "ossettings", "ossettingslanguages", "overview",
      "overview-button", "overview-mode", "owners", "ozone", "ozone-drm",
      "ozone-wayland", "page-load-metrics", "page-zoom", "pageinfo",
      "paint-holding", "paintcanvasvideorenderer", "painttiming",
      "painttreewalk", "parkable-image", "partition-alloc", "partitionalloc",
      "partitionalloc-backuprefptr", "password", "password-manager",
      "passwords", "passwords-uff", "patch", "paymenthandler", "paymentrequest",
      "payments", "payments-passwords", "pciguard", "pcscan", "pdf-viewer",
      "peerconnection", "peerconnectiondependencyfactory", "pendingintent",
      "pepper", "perf", "performance", "permission-prompts", "permissions",
      "permissions-policy", "permissionspolicy", "personalization",
      "phishguard", "phone-hub-camera-roll", "phonehub", "photos",
      "pictureinpicture", "pinboard", "pinpad", "pinscreen", "pinsetup",
      "platform-keys-service", "platform-util", "platformkeys-documentation",
      "platformkeysservice", "play-billing", "plugin-vm-features", "plugins",
      "plzdedicatedworker", "plzserviceworker", "policies", "policy",
      "policy-fuzzer", "policy-testserver", "policycontainer", "policyservice",
      "polish-strings-in-chrome", "polymer", "posix", "postcrossthreadtask",
      "power", "powermode", "powermodearbiter", "powerscheduler", "ppdprovider",
      "predictors", "prefercurrenttab", "preferredappslist", "prefetch-proxy",
      "prerender", "prerender2", "prerendering", "prerendering-restriction",
      "prerenderr2", "prerernder", "presentationreceiverwindowview",
      "presubmit", "previews", "previewtab", "price-drop-notification",
      "pricetracking", "print-management", "print-preview", "printer",
      "printer-make-and-model", "printing", "privacy-budget", "privacy-review",
      "privacy-review-android", "privacy-sandbox", "privacy-sandbox-actions",
      "privacy-sandbox-android", "privacy-sandbox-android-2",
      "privacy-sandbox-hats", "privacy-sandbox-setings",
      "privacy-sandbox-settings", "privacy-sandbox-settings-2",
      "privacy-sandbox-strings", "privacy-settings-android",
      "privacy-settings-hats", "privary-budget", "private-network-access",
      "private-network-request", "process-internals", "profile-creation",
      "profile-creation-flow", "profile-customization-bubble", "profile-menu",
      "profile-picker", "profile-provide-unittest", "profile-provider-unittest",
      "profileinfocache", "profilepicker", "profiler", "profiles",
      "profiles-iph", "projector", "promo", "protobuf", "protocol-handler",
      "protosync", "prototype", "proxy-resolution-service",
      "proxyresolverfactorymac", "publish", "purge-expired-ea-chrome",
      "push-api", "push-event", "pwa-file-handling",
      "pwa-identity-update-dialog", "pwa-spoofing-mitigation", "pwas",
      "pwas-in-play", "pwdeditandroid", "qrcode", "qrcodegeneartor",
      "query-tiles", "quic", "quick-answers", "quick-answers-v2",
      "quick-settings", "quota", "radioutils", "raw-clipboard",
      "re-enable-browse", "re-enable-chrome", "re-land", "read-later",
      "readablebytestream", "real-instance-methods-for-browsercontext",
      "realbox", "recent-files", "recipesv2", "reclient", "redirect-chrome",
      "refactor", "refactor-printing-restriction-policies", "refactoring",
      "refactory", "reland", "release-notes", "remote-open-url", "remoting",
      "remoting-host", "remove-chrome", "remove-dead-code", "remove-deadcode",
      "remove-events-tab-in-chrome",
      "remove-experimental-builder-for-dual-coverage-on-android", "remove-file",
      "remove-new-usb-backend-flag-from-about",
      "remove-notice-window-from-chrome", "remove-unused-files",
      "remove-unused-metric", "rename-coep", "renderer", "renderframehostimpl",
      "renderhost", "rendering-benchmark", "renderwidgethost",
      "reorder-page-index-of-chrome", "replacedng", "replay", "replaytests",
      "resource-timing", "resourceloadtiming", "resourcetiming",
      "restore-chrome", "restrictedcookiemanager-tests", "resultdb",
      "return-true-for-about", "revert", "rewrapper", "ribbon",
      "rich-autocompletion", "rmad", "rsearches", "rtcpeerconnection",
      "rtcvideoencoder", "ruby-ng", "rwhi", "sab-reverse-ot", "safe-browsing",
      "safebrowsing", "safemode", "safety-check", "safety-check-chrome-cleaner",
      "safety-check-weak-passwords", "samesite-cookies", "sample-swa",
      "sampling-heap-profiler", "sampling-profiler", "sandbox", "sanitizer",
      "sanitizer-api", "saveprompts", "scalable-status-area", "scan", "scanning",
      "scenicclientnativepixmapfactory", "scheduler", "scheduling-apis",
      "screenshot", "screenshots", "scriptloader", "scriptrunner",
      "scroll-unif", "sct-auditing", "search-engines", "search-highlight-hit",
      "search-history-link", "search-history-link-android", "secure-channel",
      "securebox", "security-interstitials", "segmentation-plaform",
      "segmentation-platform", "selectively", "selectmenu",
      "self-share-metrics", "sensors", "serial", "service-worker", "services",
      "serviceworker", "session-restore-tests", "sessions", "sessionstorage",
      "set-up-a-flag-for-module-drag-and-drop-in-chrome",
      "set-up-tabrestoresubmenus-to-use-in-chrome", "setings-typescript",
      "settings", "settings-cleanup", "settings-coruscate",
      "settings-overridden-dialogs-cleanup", "settings-ts",
      "settings-typescript", "settings-webui", "sful", "sh-ios", "sh-toggle",
      "share-code-between-drive-and-calendar-api", "shared-highlighting",
      "shared-storage", "sharedarraybuffer", "sharedelementtransitions",
      "sharedimage", "sharedimagebackingglimage", "shareinfofilehandler",
      "sharesheet", "sharesheetbubbleview", "sharing", "sharinghub", "shelf",
      "shelfview", "sheriff", "sheriffing", "sherrif", "sherriff", "shill",
      "shimless", "ship_metal", "ship_swangle", "shorcuts", "short-bookmarks",
      "shortcut-customization", "shortcut-deprecation", "shortcut-ui",
      "shortcuts", "shortcuts-widget",
      "show-advertised-and-service-uuids-in-about",
      "show-and-start-tutorials-from-chrome",
      "show-referring-app-info-on-chrome",
      "show-the-type-of-report-request-as-string-in-chrome",
      "show-tokens-with-csd-requests-on-chrome", "shutdown-doc", "side-panel",
      "signin", "signin-internals", "signin-webui", "simplecache",
      "site-engagement", "site-settings", "site-storage-controls", "siteinfo",
      "siteisolationpolicy", "size-trybot", "skia",
      "skiaoutputsurfaceimplongpu", "skiarenderer", "skip-webgpu",
      "skylab-tests", "smartlock", "smartsorting", "smbfs", "snap-state",
      "snooze-iph", "soda", "sodainstaller", "spaces", "spcv3", "spdy",
      "speak-as", "speculationrules", "speedometer2", "split-view", "splitview",
      "sqlite", "sqlite-proto", "start", "start-surface", "start-v2",
      "stateful", "staticrange", "status-area", "stlyze", "storage",
      "storagebuckets", "storagekey", "streams", "structured-metrics", "stts",
      "stts2", "stts2-0", "style-var-gen", "stylie", "stylize", "stylus",
      "stylze", "subframe-shutdown-delay", "subframe-task",
      "subresource-filter", "subresource-webbundles", "subresourcefilterclient",
      "subresourceredirect", "suggested-files", "supersize", "support-file",
      "support-relative-selector-to-update-the", "supports", "surfacecontrol",
      "survey", "suspicioussitetrigger", "svg-text", "svg-text-ng",
      "switch-access", "switch-chrome", "sync", "sync-confirmation",
      "sync-consent", "sync-file-system", "sync-protos", "syncserviceimpl",
      "syscall-wrappers", "system-extensions", "system-proxy", "system-web-app",
      "system-web-apps", "tab-capture", "tab-dragging", "tab-groups",
      "tab-groups-api", "tab-groups-collapse", "tab-muting", "tab-search",
      "tab-strip", "tabcapture", "tableng", "tables", "tablesng", "tablet",
      "tabmanager", "tabmenu", "tabobserverregistrartest", "tabs", "tabsearch",
      "tabsiwtcher", "tabstrip", "tabswitcher", "taks", "task", "task-manager",
      "taskmanager", "taskmanagertester", "tasks", "taskv2", "tast", "tbmv3",
      "telemetry", "telemetry-swx", "telemetryext",
      "temporarily-remove-https-first-mode-from-chrome", "terminal", "test",
      "test-file-handling", "test-only", "testexpectation", "testexpectations",
      "testing", "testing-only", "testingprofile", "testnavigationobserver",
      "tests", "text-controls", "theme-sync", "thermalresource-cleanup",
      "third-party", "threadpool", "throttler", "thumb-strip", "tidy",
      "toolbar", "tools", "tools-memory", "tools-metrics", "tools-perf",
      "traceevent", "tracewrapperv8reference", "tracing", "traffic-annotation",
      "traffic-annotations", "traffic-counters", "transforminterop",
      "translate", "translate-metrics", "translator", "trust-tokens",
      "trusted-types", "trusted-vault", "trustedvault", "try-to-fix-flaky-test",
      "twa-payments", "tweak-chrome", "typed-om", "typed-url", "typed-urls",
      "typescript", "typing-session-manager", "ua-ch", "ui-performance",
      "uidevtools", "ukm-consent-for-recording-app", "umpwm", "unbundle",
      "unit-tests", "unseasoned-pdf", "unseasoned-viewer",
      "updating-histograms", "url-formatter", "urlloadertest", "urlpattern",
      "urlrequesttest", "urlutil", "use-coop", "use-pushstate-about",
      "usecounter", "userimagemanager", "usersessioninitializer",
      "userspace-swap", "v4l2", "v4protocolmanager", "v8bind", "v8binding",
      "v8bindings", "vaapi", "validator", "variations", "variatoins",
      "various-changes-to-prevent-narrowing-conversions", "version-info",
      "version-ui", "vertical-split-screen", "video", "video-capture",
      "video-player", "video-rvfc", "video-tutorials", "videocapture",
      "videoframeyuvmailboxesholder", "view", "viewport-meta", "views",
      "virtualcards", "virtualkeyboard", "viws", "vk-api", "vm-mime",
      "vm-status-page", "voiceover", "vp9-ksvc", "vscode", "vscode-autotest",
      "vtvideodecodeaccelerator", "wake-lock", "wallet-android", "wallpaper",
      "wasm", "wasm-simd", "watchlist", "watchlists", "wayland",
      "wdeprecated-copy-fixes", "web-app-identity-update-dialog",
      "web-applications", "web-apps", "web-bluetooth", "web-feed", "web-midi",
      "web-packaging", "web-payment", "web-share", "web-share-api",
      "web-share-for-windows", "web-share-target", "web-tests", "webapk",
      "webapks", "webappcontrollerbrowsertest", "webappprovider", "webapps",
      "webappschromeos", "webappspublisherhost", "webaudio", "webauthn",
      "webcodcs", "webcodecs", "webcodecs-audioeencoder-fuzzer",
      "webcontentsimpl", "webcontentsmodaldialogmanager", "webfeed", "webgl",
      "webgpu", "webgpu-cts", "webgpuexpectations", "webid", "weblayer",
      "weblayer-skew-tests", "weblayerapi", "weblayerspc",
      "webmediaplayermscompositor", "webmmuxer", "webnotes", "webotp", "webrtc",
      "webrtc-agc2", "webrtc-insertable-streams", "webrtc-internals",
      "webrtcvideoframeadapter", "webshare", "websignin", "websocket", "websql",
      "webtest", "webtransport", "webui", "webui-apps", "webui-cleanup",
      "webui-coruscate", "webui-cros", "webui-download-shelf",
      "webui-downloadshelf", "webui-ntp", "webui-settings", "webui-styleguide",
      "webui-tab-strip", "webui-typescript", "webuidownloadsbar",
      "webuidownloadshelf", "webview", "webview-shell", "webview-tools", "webxr",
      "webxr-anchors", "webxr-depth", "webxr-images", "webxr-raw-camera",
      "webxr-raw-camera-access", "welcome", "welcome-ui", "weston-test", "wgsl",
      "whats-new", "wi-fi-sync", "widevine", "win-camera-capture",
      "window-placement", "windoweventdispatcher", "windowplacement", "windows",
      "windows-host", "wip-arc-notifications", "wip-cl", "wip-for-discussion",
      "wip-prototype", "wizardcontroller", "workaround", "worker", "worklet",
      "wpt-diffing", "wpt-expectations-updater", "wtf-hashmap-refactor", "xvfb",
      "yuvvideodrawquad", "zcr-remote-shell", "zcr-remote-surface", "zenith",
      "zero-copy-capture", "zipfilecreator", "zlib", "zlib-bench",
      "zoom-for-dsf", "zucchini", "zxcvbn"
  ]
  for hashtag in hashtags:
    entity = CoverageReportModifier(gerrit_hashtag = hashtag)
    entity.put()
  return
  # for builder in _GetAllowedBuilders().keys():
  #   # Fetch latest full codebase coverage report for the builder
  #   query = PostsubmitReport.query(
  #       PostsubmitReport.gitiles_commit.server_host == _CHROMIUM_SERVER_HOST,
  #       PostsubmitReport.gitiles_commit.project == _CHROMIUM_PROJECT,
  #       PostsubmitReport.bucket == 'ci', PostsubmitReport.builder == builder,
  #       PostsubmitReport.visible == True).order(
  #           -PostsubmitReport.commit_timestamp)
  #   report = query.fetch(limit=1)[0]
  #   _ExportFeatureCoverage(report)
