# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


class PipelineRetryException(Exception):
  """Raise when need pipeline to retry.

  This exception should be raised when service logic is failed to get some
  information and needs pipelines to retry.
  """
