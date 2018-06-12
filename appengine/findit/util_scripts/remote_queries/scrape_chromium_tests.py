# Read from chromium_tests recipe module the configuration for a given master.
import json
import os
import sys

def FileNameForMaster(master):
  path  = os.path.join(
      os.path.dirname(__file__),
      os.path.pardir,
      os.path.pardir,
      os.path.pardir,
      os.path.pardir,
      os.path.pardir,
      'build',
      'scripts',
      'slave',
      'recipe_modules',
      'chromium_tests',
      '%s.py' % master.replace('.', '_'))
  return path

# Dumb mock to be able to exec the config files
class dumb_mock(object):
  def __getattr__(self, attr):
    return lambda *args, **kwargs: None

def GetSpec(master):
  path = FileNameForMaster(master)
  contents = [line for line in open(path) if not 'import steps' in line]
  contents = '\n'.join(contents)
  steps = dumb_mock()
  exec(contents)
  return SPEC

if __name__ == '__main__':
  print json.dumps(GetSpec(sys.argv[1]), indent=4)
