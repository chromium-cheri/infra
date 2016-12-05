"""Tests for gae_caches."""

import pickle
import zlib

from google.appengine.api import memcache

from testing_utils import testing

from gae_libs import caches


class CachesTest(testing.AppengineTestCase):

  def testPickledMemCache(self):
    cache = caches.PickledMemCache()
    cache.Set('a', 'd')
    self.assertEquals('d', cache.Get('a'))

  def _MockPickleAndZlib(self):
    def Func(string, *_, **__):
      return string
    self.mock(pickle, 'dumps', Func)
    self.mock(pickle, 'loads', Func)
    self.mock(zlib, 'compress', Func)
    self.mock(zlib, 'decompress', Func)

  def testCachingSmallDataInCompressedMemCache(self):
    self._MockPickleAndZlib()
    cache = caches.CompressedMemCache()
    data = 'A' * 1024 # A string of size 1KB.
    cache.Set('a', data)
    self.assertEquals(data, cache.Get('a'))

  def testCachingLargeDataInCompressedMemCache(self):
    self._MockPickleAndZlib()
    cache = caches.CompressedMemCache()
    data = 'A' * (1024 * 1024 * 2)  # A string of size 2MB.
    cache.Set('a', data)
    self.assertEquals(data, cache.Get('a'))

  def testMissingSubPieceOfLargeDataInCompressedMemCache(self):
    self._MockPickleAndZlib()
    cache = caches.CompressedMemCache()
    data = 'A' * (1024 * 1024 * 2)  # A string of size 2MB.
    cache.Set('a', data)
    memcache.delete('a-0')
    self.assertEquals(None, cache.Get('a'))
