// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"path"
	"regexp"
	"strings"

	"go.chromium.org/luci/common/errors"

	"infra/rts"
	"infra/rts/presubmit/eval"
)

// mustAlwaysRunTest returns true if the test file must never be skipped.
func mustAlwaysRunTest(testFile string) bool {
	switch {
	// Skip C++ files that may have main() function or be a dependency of another test.
	case cppFileRegexp.MatchString(testFile) && alwaysRunCPPBaseTestFileRegexp.MatchString(path.Base(testFile)):
		return true

	// Always run all third-party tests (never skip them),
	// except //third_party/blink which is actually first party.
	case strings.Contains(testFile, "/third_party/") && !strings.HasPrefix(testFile, "//third_party/blink/"):
		return true

	default:
		return false
	}
}

var (
	requireAllTestsRegexp          *regexp.Regexp
	alwaysRunCPPBaseTestFileRegexp *regexp.Regexp
	// This list of extensions is derived from
	// https://source.chromium.org/search?q=-f:%5C.(cpp%7Cc%7Ccc%7Ccxx%7Ch%7Chh%7Chpp%7Chxx%7Cmm%7Cm%7Cinc)$%20lang:cpp%20-f:third_party%20-f:aosp
	// The fact that this query returns 0 results means the list of extensions
	// is exhaustive.
	cppFileRegexp = regexp.MustCompile(`(?i)\.(cpp|c|cc|cxx|h|hh|hpp|hxx|mm|m|inc)$`)
)

// requireAllTests is a list of patterns of files that require running all
// tests.
var requireAllTests = []string{
	// A CL changes the way tests run or their configurations.
	"//testing/.+",

	// The full list of modified files is not available, and the
	// graph does not include DEPSed file changes anyway.
	"//DEPS",
}

// bannedCPPBaseTestFileWords is the list of words in a test's filename
// without directory name (AKA base name of a test file) that indicate that
// the test file is likely to be unsafe to exclude. For example, it contains the
// main() function, or is dependency of another test file.
var bannedCPPBaseTestFileWords = []string{
	"base",
	"common",
	"helper",
	"launcher",
	"main",
	"run",
	"runner",
	"util",

	// These are concrete test file names that have a main() function or
	// get included by other test files.
	"chrome/browser/ash/accessibility/spoken_feedback_browsertest",
	"chrome/browser/chromeos/extensions/default_keyboard_extension_browser_test",
	"chrome/browser/download/download_browsertest",
	"chrome/browser/extensions/extension_prefs_unittest",
	"chrome/browser/profiles/profile_info_cache_unittest",
	"chrome/browser/ui/browser_navigator_browsertest",
	"chrome/browser/ui/exclusive_access/fullscreen_controller_state_tests",
	"chrome/browser/ui/tab_modal_confirm_dialog_browsertest",
	"chrome/browser/ui/toolbar/browser_actions_bar_browsertest",
	"chrome/browser/ui/toolbar/toolbar_actions_bar_unittest",
	"chrome/browser/ui/views/tabs/tab_drag_controller_interactive_uitest",
	"chrome/browser/ui/webui/extensions/extension_settings_browsertest",
	"chrome/browser/ui/webui/identity_internals_ui_browsertest",
	"chrome/browser/web_applications/system_web_app_manager_browsertest",
	"chromeos/components/help_app_ui/test/help_app_ui_browsertest",
	"chromeos/components/media_app_ui/test/media_app_ui_browsertest",
	"chromeos/components/telemetry_extension_ui/test/telemetry_extension_ui_browsertest",
	"chromeos/printing/uri_unittest",
	"chrome/test/data/webui/async_gen",
	"chrome/test/media_router/media_router_integration_browsertest",
	"chrome/updater/test/integration_tests",
	"components/invalidation/impl/invalidation_service_test_template",
	"components/password_manager/core/browser/password_store_origin_unittest",
	"components/update_client/component_patcher_unittest",
	"content/browser/accessibility/hit_testing_browsertest",
	"content/browser/keyboard_lock_browsertest",
	"content/browser/media/media_browsertest",
	"content/browser/net/trust_token_browsertest",
	"content/browser/pointer_lock_browsertest",
	"content/browser/site_per_process_browsertest",
	"extensions/browser/guest_view/web_view/web_view_apitest",
	"extensions/renderer/bindings/api_bindings_system_unittest",
	"google_apis/google_api_keys_unittest",
	"gpu/command_buffer/client/gles2_implementation_unittest_autogen",
	"gpu/command_buffer/client/raster_implementation_unittest_autogen",
	"gpu/command_buffer/service/gles2_cmd_decoder_unittest",
	"gpu/command_buffer/tests/webgpu_test",
	"gpu/ipc/client/gpu_context_tests",
	"headless/test/headless_protocol_browsertest",
	"ipc/ipc_sync_message_unittest",
	"media/gpu/vaapi/vaapi_unittest",
	"mojo/core/mojo_core_unittest",
	"net/cert/internal/cert_issuer_source_sync_unittest",
	"net/cookies/cookie_store_change_unittest",
	"net/cookies/cookie_store_unittest",
	"net/ftp/ftp_directory_listing_parser_unittest",
	"sandbox/win/src/sync_policy_test",
	"services/network/public/cpp/is_potentially_trustworthy_unittest",
	"storage/browser/file_system/file_stream_reader_test",
	"storage/browser/file_system/file_stream_writer_test",
	"third_party/blink/renderer/core/paint/paint_and_raster_invalidation_test",
	"third_party/blink/renderer/core/paint/paint_controller_paint_test",
	"third_party/blink/renderer/core/paint/paint_property_tree_builder_test",
	"third_party/blink/renderer/core/workers/dedicated_worker_test",
	"third_party/blink/renderer/modules/accessibility/testing/accessibility_selection_test",
	"third_party/blink/renderer/modules/accessibility/testing/accessibility_test",
	"third_party/blink/renderer/modules/peerconnection/rtc_ice_transport_test",
	"third_party/blink/renderer/platform/graphics/paint/paint_controller_test",
	"ui/accessibility/platform/ax_platform_node_win_unittest",
	"ui/gl/test/gl_image_test_template",
	"url/gurl_abstract_tests",
	"url/origin_abstract_tests",
}

func init() {
	requireAllTestsRegexp = regexp.MustCompile(fmt.Sprintf("^(%s)$", strings.Join(requireAllTests, "|")))

	// Ensure bannedTestFileWords contain only alphanumeric runes, otherwise
	// regexp below won't work correctly.
	alphanumeric := regexp.MustCompile(`^[\w/]+$`)
	for _, w := range bannedCPPBaseTestFileWords {
		if !alphanumeric.MatchString(w) {
			panic("bad word: " + w)
		}
	}
	alwaysRunCPPBaseTestFileRegexp = regexp.MustCompile(fmt.Sprintf(`(?i)(^|[_\W])(%s)($|[_\W])`, strings.Join(bannedCPPBaseTestFileWords, "|")))
}

// selectTests calls skipFile for test files that should be skipped.
func (r *selectRun) selectTests(skipFile func(name string) error) (err error) {
	// Check if any of the changed files requires all tests.
	for f := range r.changedFiles {
		if requireAllTestsRegexp.MatchString(f) {
			return nil
		}
	}
	r.strategy.Select(r.changedFiles.ToSlice(), func(fileName string) (keepGoing bool) {
		if !r.testFiles.Has(fileName) {
			return true
		}
		err = skipFile(fileName)
		return err == nil
	})
	return
}

func (r *createModelRun) selectTests(ctx context.Context, in eval.Input, out *eval.Output) error {
	for _, f := range in.ChangedFiles {
		switch {
		case f.Repo != "https://chromium.googlesource.com/chromium/src":
			return errors.Reason("unexpected repo %q", f.Repo).Err()
		case requireAllTestsRegexp.MatchString(f.Path):
			return nil
		}
	}

	if err := r.fg.EvalStrategy(ctx, in, out); err != nil {
		return err
	}

	// No matter what filegraph said, never skip certain tests.
	for i, tv := range in.TestVariants {
		if mustAlwaysRunTest(tv.FileName) {
			out.TestVariantAffectedness[i] = rts.Affectedness{Distance: 0}
		}
	}
	return nil
}
