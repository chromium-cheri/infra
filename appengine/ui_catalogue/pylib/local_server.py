# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Local backend for Clank UI Catalogue.

This supports running the catalogue viewer from a desktop machine, with the
screenshots either on that machine or in Google Cloud Storage.
"""

import argparse
import httplib
import os
import subprocess
import sys
import thread
import time
import webbrowser
import wsgiref.simple_server

import webapp2

sys.path.append(os.path.dirname(os.path.dirname(__file__)))

from pylib.ui_catalogue import routes_list
from pylib.ui_catalogue import ScreenshotLoader


class StaticFileHandler(webapp2.RequestHandler):
  """Class to fetch static files.
  """

  def get(self, path):
    # The static files are in different places for the PyInstaller packaged and
    # unpackaged versions of the viewer.
    if getattr(sys, 'frozen', False) :
      # With PyInstaller sys._MEIPAJSS is the base directory for non python
      # files added to the packaged app. See
      # https://pyinstaller.readthedocs.io/en/stable/runtime-information.html#using-file-and-sys-meipass
      # for details.
      base_path = sys._MEIPASS
      static_base = os.path.join(base_path, 'build', 'es5-bundled')
    else:
      # The unpackaged local server is mainly used for development, so use the
      # uncompiled sources, since this speeds up the development cycle and are
      # easier to debug.
      script_path = os.path.realpath(__file__)
      static_base = os.path.dirname(os.path.dirname(script_path))
    abs_path = os.path.join(static_base, path)
    # Restict this to files it is supposed to access
    if not os.path.abspath(os.path.realpath(abs_path)).startswith(static_base):
      self.abort(httplib.NOT_FOUND)
    if os.path.isdir(abs_path):
      abs_path = os.path.join(abs_path, 'index.html')
    # Send css and js as the correct MIME types to stop the browser complaining.
    extension = os.path.splitext(abs_path)[1]
    if extension == '.css':
      self.response.content_type='text/css'
    elif extension == '.js':
      self.response.content_type='application/javascript'

    if os.path.isfile(abs_path):
      with open(abs_path, 'r') as f:
        self.response.out.write(f.read())
    else:
      self.abort(httplib.NOT_FOUND)


class LocalScreenshotLoader(ScreenshotLoader):
  """Local version of ScreenshotLoader.
  """

  def get_data(self, data_location):
    """Read the (JSON) screenshots description.

    Args:
      data_location: the path or URL of the screenshot description. When running
      locally this comes directly from the user and may be a file path, a file
      URL, or a Google Cloud Storage URL.

    Returns:
      A set of screenshot descriptions
    """
    if data_location.startswith('https://storage.cloud.google.com/'):
      try:
        descriptions = subprocess.check_output([
            'gsutil',
            'cat',
            data_location.replace(
                'https://storage.cloud.google.com/', 'gs://')])
      except subprocess.CalledProcessError:
        raise ScreenshotLoader.ScreenshotLoaderException
      return ScreenshotLoader._read_descriptions(data_location, descriptions)
    else:
      # If data_location is a file URL convert it to a file path.
      if data_location.startswith('file://'):
        data_location = data_location[len('file://'):]
      try:
        with open(data_location, 'r') as f:
          descriptions = f.read()
      except (IOError, ValueError):
        raise ScreenshotLoader.ScreenshotLoaderException
      return ScreenshotLoader._read_descriptions(data_location, descriptions)


def _open_page(port, data_location):
  time.sleep(1)
  webbrowser.open_new_tab(
      'http://localhost:%d?screenshot_source=%s' % (port, data_location))


def main():
  """Run the server and open a local web page.

  main() is used when running locally to set options and start the service. It
  isn't used when running on App Engine.

  Returns: None
  """
  argp = argparse.ArgumentParser()
  argp.add_argument('data_location',
                    help='The location of the JSON file describing the '
                    'screenshots, may be a file path, a file URL or a Google '
                    'Cloud Storage URL')
  argp.add_argument('--port',
                    help='The port to run on, defaults to 8080',
                    type=int,
                    default=8080)
  argp.add_argument('--no-page',
                    help="Don't open the summary page in a browser",
                    action='store_true')
  argp.add_argument('--allow-remote-access',
                    help='Allow access from remote machines. Use with care, '
                    'if this app has bugs it could provide access to '
                    'private files.',
                    action='store_true')
  args = argp.parse_args()
  host = '' if args.allow_remote_access else 'localhost'
  # Wnen running locally the server needs its own static file handler.
  routes_list.append(('/(.*)', StaticFileHandler))
  local_app = webapp2.WSGIApplication(routes=routes_list, debug=True)
  local_app.config['screenshot_loader'] = LocalScreenshotLoader()
  # Use full path of make_server, since this simplifies patching it for testing.
  httpd = wsgiref.simple_server.make_server(host, args.port, local_app)
  if not args.no_page:
    thread.start_new_thread(_open_page, (args.port, args.data_location))
  httpd.serve_forever()


if __name__ == '__main__':
  main()
