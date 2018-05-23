# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by the Apache v2.0 license that can be
# found in the LICENSE file.

FORCE:

test: FORCE
	tools/run_tests.sh

deploy: FORCE
	tools/gae upload -x

upload: FORCE
	tools/gae upload

rollback: FORCE
	appcfg.py -V `tools/gae version` rollback .

format:
	git cl format --python --full
