# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Top-level presubmit script for infra.

See http://dev.chromium.org/developers/how-tos/depottools/presubmit-scripts for
details on the presubmit API built into gcl.
"""

import os
import shutil
import subprocess

def main():
    THIS_DIR = os.getcwd()
    if not os.path.isdir(os.path.join(THIS_DIR,"third_party")):
        os.mkdir("third_party")
    if not os.path.isdir(os.path.join(THIS_DIR,"third_party/validate")):
        os.mkdir("third_party/validate")
    if os.path.isdir(os.path.join(THIS_DIR,"third_party/protoc-gen-validate")):
        shutil.rmtree(os.path.join(THIS_DIR, "third_party/protoc-gen-validate"))
    subprocess.run(["git",
                    "clone",
                    "https://github.com/bufbuild/protoc-gen-validate.git",
                    "third_party/protoc-gen-validate"])
    os.rename(
        os.path.join(THIS_DIR,
                     "third_party/protoc-gen-validate/validate/validate.proto"),
        os.path.join(THIS_DIR, "third_party/validate/validate.proto"))
    shutil.rmtree(os.path.join(THIS_DIR, "third_party/protoc-gen-validate"))


if __name__ == "__main__":
    main()