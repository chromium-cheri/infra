#!/usr/bin/env vpython
import sys

import requests

# We MUST hit something over https:// to test the most important code path.
if requests.get('https://www.google.com').status_code == 200:
  print('Google is up!')
  sys.exit(0)
else:
  print('Oh no, google is down')
  sys.exit(1)
