# appengine_config.py
import os
import pkg_resources
from google.appengine.ext import vendor

# Set path to your libraries folder.
# path = 'lib'
path = os.path.join(os.path.dirname(os.path.realpath(__file__)), 'lib')

# Add libraries installed in the path folder.
vendor.add(path)
# Add libraries to pkg_resources working set to find the distribution.
pkg_resources.working_set.add_entry(path)

# Seem to need these next three lines otherwise import doesn't work.
import six
reload(six)

# import google
# google.__path__.append(os.path.join('lib', 'google'))

# from google.cloud import ndb