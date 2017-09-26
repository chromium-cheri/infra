# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

CIPD_PACKAGE=infra/python/wheels/mac_toolchain-py2

help:
	@echo "Usage:"
	@echo "  make test    - run all the tests in this package."
	@echo "  make release - upload a new release as VPython package."
	@echo "  make clean   - clean up the temporary generated files."

test:
	../../test.py test packages/mac_toolchain \
		--html-report packages/mac_toolchain/htmlcov

release: check_cipd_exists check_git_clean clean
	vpython setup.py bdist_wheel --universal
	cipd create -in dist \
	  -name "$(CIPD_PACKAGE)" \
	  -compression-level 0 -install-mode symlink \
	  -tag "git_revision:`git log -1 --format='%H'`" \
	  -ref latest

clean:
	rm -rf dist build htmlcov

# Verify that the current git checkout is in a clean committed state.
# Do not release anything that's not committed to the remote repo.
check_git_clean:
# Check that the current git hash is in the history of the origin/master.
	@if ! git log `git show-ref --hash refs/remotes/origin/master` \
	  --format='%H' | grep -q `git log -1 --format='%H'`; then \
	    echo "Your branch has local commits."; \
	    echo "You should only release committed revisions."; \
	    false; \
	 fi
# Check that the repo has no local modifications.
	@if [[ -n `git status --short` ]]; then \
	  echo "Your checkout is locally modified or has untracked files."; \
	  false; \
	 fi

check_cipd_exists:
	@if (cipd describe "$(CIPD_PACKAGE)" \
		-version "version:`./setup.py --version`" >& /dev/null); then \
	  echo "CIPD package with version:`./setup.py --version`" \
	       "already exists. Please update the version in setup.py" \
	       "and try again."; \
	  false; \
	 fi
