#!/usr/bin/env python3

# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import base64
import os
import posixpath
import re
import sys
import urllib.parse

import scrapy.crawler
import scrapy.http
import scrapy.linkextractors
import scrapy.spiders

import auth
import config
import crawler_utils
import datastore_utils


IMAGE_PATH_RE = re.compile(r'\d+/image/')


class RietveldSpider(scrapy.spiders.Spider):
  name = 'rietveld'

  def __init__(self):
    self.name = config.domain
    self.authenticator = auth.Authenticator()
    self.allowed_domains = [config.domain]
    super().__init__()

  def start_requests(self):
    for issue, private in datastore_utils.get_issues():
      yield scrapy.http.Request(
        url=f'https://{config.domain}/{issue}/',
        headers=self.authenticator.get_auth_headers(),
        cb_kwargs=dict(private=private))

  def parse(self, response, private):
    url = urllib.parse.urlsplit(response.url)
    path = crawler_utils.normalize_path(url.path)
    content_type = response.headers['Content-Type'].decode('utf-8')

    links = []
    content = response.body
    if 'text/html' in content_type:
      crawler_utils.process_page(path, response.text, content_type, private)
      links = crawler_utils.extract_links(response.text)

    for link in links:
      yield scrapy.http.Request(
          url=f'https://{config.domain}{link}',
          headers=self.authenticator.get_auth_headers(),
          cb_kwargs=dict(private=private))


def main():
  config.get_config_from_args()

  process = scrapy.crawler.CrawlerProcess(dict(
      LOG_LEVEL='INFO',
      CLOSESPIDER_ERRORCOUNT=100,
      REDIRECT_ENABLED=False,
      HTTPCACHE_ENABLED=True,
      HTTPCACHE_STORAGE='scrapy.extensions.httpcache.DbmCacheStorage',
      # CONCURRENT_REQUESTS are set to large values just to give AUTOTHROTTLE
      # some space for maneuvers, but the latter is what limits concurrency.
      CONCURRENT_REQUESTS=1000,
      CONCURRENT_REQUESTS_PER_DOMAIN=500,
      AUTOTHROTTLE_TARGET_CONCURRENCY=20,
      AUTOTHROTTLE_ENABLED=True,
      AUTOTHROTTLE_START_DELAY=1,
  ))
  process.crawl(RietveldSpider)
  process.start()


if __name__ == '__main__':
  sys.exit(main())
