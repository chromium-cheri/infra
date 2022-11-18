# Copyright 2022 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json

def main():

#    process = subprocess.Popen(["git", "clone", "https://chrome-internal.googlesource.com/infra/infra_internal.git"], stdout=subprocess.PIPE)

    url = "https://chrome-internal.googlesource.com/infra/infra_internal/refs/heads/main"
    extension = ""

    manifest = {
      'url': [url],
      'ext': extension,
    }

    print(json.dumps(manifest))

if __name__ == '__main__':
  main()
