# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


class _Info(object):
    def __init__(self, name, _type=None, entry_type=None):
        self._name = name
        self._type = _type
        if entry_type is not None and self._type != 'GenericSet':
            raise ValueError(
                'entry_type should only be specified if _type is GenericSet')
        self._entry_type = entry_type

    @property
    def name(self):
        return self._name

    @property
    def type(self):
        return self._type

    @property
    def entry_type(self):
        return self._entry_type


STORIES = _Info('stories', 'GenericSet', str)
STORY_TAGS = _Info('storyTags', 'GenericSet', str)
SUMMARY_KEYS = _Info('summaryKeys', 'GenericSet', str)
TRACE_URLS = _Info('traceUrls', 'GenericSet', str)
