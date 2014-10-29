#!/usr/bin/env python

import os

for k, v in sorted(os.environ.iteritems(), key=lambda (k, _): k):
  print '%s=%s' % (k, v)
