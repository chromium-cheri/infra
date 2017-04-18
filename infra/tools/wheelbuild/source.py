# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import collections
import contextlib
import hashlib
import os
import shutil
import tarfile
import tempfile
import urllib
import urlparse

import requests
import requests.exceptions

from . import util


_Source = collections.namedtuple('Source',
    ('url', 's256', 'version', 'archive_base'))

class Source(_Source):

  @property
  def filename(self):
    url = urlparse.urlparse(self.url)
    return url.path.rsplit('/', 1)[-1]


class Repository(object):

  _DOWNLOAD_CHUNK_SIZE = 4 * 1024 * 1024

  def __init__(self, cache_dir):
    self._cache_dir = cache_dir

  def ensure(self, src, dest_dir):
    dest = os.path.join(dest_dir, src.filename)
    if os.path.exists(dest):
      util.LOGGER.info('Removing existing source: %s', dest)
      util.removeall(dest)

    # Download the remote source into our cache.
    download = os.path.join(self._cache_dir, src.filename)
    if os.path.exists(download):
      util.LOGGER.debug('Using cached source: %s', download)
    else:
      tdst_name = None
      try:
        tdst, tdst_name = tempfile.mkstemp(dir=self._cache_dir,
                                           prefix=src.filename)
        self._download_to(src, os.fdopen(tdst, 'w'), tdst_name)
        os.rename(tdst_name, download)
        tdst_name = None
      finally:
        if tdst_name:
          os.remove(tdst_name)

    if src.archive_base:
      if any(download.endswith(x) for x in ('.tar.gz', '.tgz', '.tar.bz2')):
        download = self._unpack_tar_generic(src, download, dest_dir)
      else:
        raise ValueError('Unknown archive file: %s' % (src.filename,))
      os.rename(download, dest)
    else:
      util.LOGGER.debug('Installing source from [%s] => [%s]', download, dest)
      shutil.copyfile(download, dest)
    return dest

  def _download_to(self, src, dst_fd, dst_name):
    util.LOGGER.debug('Downloading source from [%s] => [%s]', src.url, dst_name)
    h = hashlib.sha256()

    def _download_hash_chunks(chunks):
      for chunk in chunks:
        h.update(chunk)
        dst_fd.write(chunk)

    try:
      with requests.Session() as s:
        r = s.get(src.url, verify=True)
        _download_hash_chunks(
            r.iter_content(chunk_size=self._DOWNLOAD_CHUNK_SIZE))
    except requests.exceptions.InvalidSchema:
      # "requests" can't handle this schema (e.g., "ftp://"), use urllib :(
      fd = None
      try:
        util.LOGGER.debug('Downloading via "urllib": %s', src.url)
        fd = urllib.urlopen(src.url)
        def _chunk_gen():
          while True:
            data = fd.read(self._DOWNLOAD_CHUNK_SIZE)
            if not data:
              return
            yield data
        _download_hash_chunks(_chunk_gen())
      finally:
        if fd:
          fd.close()

    # Validate the downloaded content hash.
    hd = h.hexdigest()
    if hd.lower() != src.s256.lower():
      raise ValueError("Download hash [%s] does't match expected [%s]" % (
          hd, src.s256))

  @staticmethod
  def _unpack_tar_generic(src, path, contents):
    tf = tarfile.open(path, 'r')
    tf.extractall(contents)
    base = os.path.join(contents, src.archive_base)
    if not os.path.exists(base):
      raise ValueError('Missing archive base: %s' % (base,))
    return base


class SourceSet(object):
  def __init__(self):
    self._sources = {}

  def add(self, name, src):
    self._sources.setdefault(name, {})[src.version] = src

  def __getitem__(self, name):
    return self._sources[name]


SOURCES = SourceSet()

SOURCES.add('python', Source(
    url='https://www.python.org/ftp/python/2.7.13/Python-2.7.13.tgz',
    s256='a4f05a0720ce0fd92626f0278b6b433eee9a6173ddf2bced7957dfb599a5ece1',
    version='2.7.13',
    archive_base='Python-2.7.13',
))

SOURCES.add('perl', Source(
    url='http://www.cpan.org/src/5.0/perl-5.24.1.tar.gz',
    s256='e6c185c9b09bdb3f1b13f678999050c639859a7ef39c8cad418448075f5918af',
    version='5.24.1',
    archive_base='perl-5.24.1',
))

SOURCES.add('get-pip', Source(
    url='https://bootstrap.pypa.io/get-pip.py',
    s256='19dae841a150c86e2a09d475b5eb0602861f2a5b7761ec268049a662dbd2bd0c',
    version=None,
    archive_base=None,
))

SOURCES.add('libffi', Source(
    url='ftp://sourceware.org/pub/libffi/libffi-3.2.1.tar.gz',
    s256='d06ebb8e1d9a22d19e38d63fdb83954253f39bedc5d46232a05645685722ca37',
    version='3.2.1',
    archive_base='libffi-3.2.1',
))

SOURCES.add('cffi', Source(
    url=('https://pypi.python.org/packages/5b/b9/'
         '790f8eafcdab455bcd3bd908161f802c9ce5adbf702a83aa7712fcc345b7/'
         'cffi-1.10.0.tar.gz#md5=2b5fa41182ed0edaf929a789e602a070'),
    s256='b3b02911eb1f6ada203b0763ba924234629b51586f72a21faacc638269f4ced5',
    version='1.10.0',
    archive_base='cffi-1.10.0',
))

SOURCES.add('openssl', Source(
    url='https://www.openssl.org/source/openssl-1.1.0e.tar.gz',
    s256='57be8618979d80c910728cfc99369bf97b2a1abd8f366ab6ebdee8975ad3874c',
    version='1.1.0e',
    archive_base='openssl-1.1.0e',
))

SOURCES.add('cryptography', Source(
    url=('https://pypi.python.org/packages/ec/5f/'
         'd5bc241d06665eed93cd8d3aa7198024ce7833af7a67f6dc92df94e00588/'
         'cryptography-1.8.1.tar.gz#md5=9f28a9c141995cd2300d0976b4fac3fb'),
    s256='323524312bb467565ebca7e50c8ae5e9674e544951d28a2904a50012a8828190',
    version='1.8.1',
    archive_base='cryptography-1.8.1',
))

SOURCES.add('coverage', Source(
    url=('https://pypi.python.org/packages/6e/33/'
         '01cb50da2d0582c077299651038371dba988248058e03c7a7c4be0c84c40/'
         'coverage-4.3.4.tar.gz#md5=89759813309185efcf4af8b9f7762630'),
    s256='eaaefe0f6aa33de5a65f48dd0040d7fe08cac9ac6c35a56d0a7db109c3e733df',
    version='4.3.4',
    archive_base='coverage-4.3.4',
))
