# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Utilities function for redirect to tracker."""

def _should_redirect(mr):
    # TODO: check project redirect map.
    if mr.no_tracker_redir:
        return False
    return True

def get_tracker_redirect_url(mr):
    if _should_redirect:
        # TODO(yuxuanch): read the mr info and generate redirect url
        return ''
    else:
        return ''