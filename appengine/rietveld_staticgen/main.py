# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


import traceback


def process_page(request):
  """Fetch, process and upload Rietveld pages.

  Args:
    request: A dict containing entries for 'path', 'type' and 'private'.
      path: The page to fetch, e.g. '/1234/patchset/5'
      type: One of 'Issue', 'PatchSet' or 'Patch'.
      private: Whether this page is from a private Rietveld issue.
  """
  try:
    params = request.get_json(force=True, silent=True)
    path = params['path']
    page_type = params['type']
    private = params['private']

    # TODO(crbug.com/1146637): Implement fetching, processing and uploading to
    # Google storage.
    print(path, page_type, private)

    return '', 200
  except:
    traceback.print_exc()
    return '', 500

