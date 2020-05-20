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

import bs4
import scrapy.crawler
import scrapy.http
import scrapy.linkextractors
import scrapy.spiders

from google.cloud import storage

import auth
import config
import crawler_utils
import datastore_utils


IMAGE_PATH_RE = re.compile(r'\d+/image/')


class RietveldSpider(scrapy.spiders.Spider):
  handle_httpstatus_list = [500]
  name = 'rietveld'

  def __init__(self, bucket):
    self.bucket = bucket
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
    issue = crawler_utils.get_issue_from_path(path)
    content_type = response.headers['Content-Type'].decode('utf-8')

    links = []
    if 'text/html' in content_type:
      html = bs4.BeautifulSoup(response.text, features='lxml')
      crawler_utils.decompose_uncrawled_elements(html, issue)
      links = crawler_utils.extract_links(html, issue)
      response.replace(body=html.encode('utf-8', 'ignore'))

    blob = self.bucket.blob(base64.b64encode(path.encode('utf-8')))
    blob.upload_from_string(response.body)
    blob.metadata = {
        'Rietveld-Private': private and not path.startswith('static/')}
    blob.content_type = content_type
    blob.patch()

    for link in links:
      yield scrapy.http.Request(
          url=f'https://{config.domain}{link}',
          headers=self.authenticator.get_auth_headers(),
          cb_kwargs=dict(private=private))


def main():
  config.get_config_from_args()

  client = storage.Client(project=config.storage_project)
  bucket = client.get_bucket(config.bucket_name)

  process = scrapy.crawler.CrawlerProcess(dict(
      LOG_LEVEL='INFO',
      CLOSESPIDER_ERRORCOUNT=100,
      REDIRECT_ENABLED=False,
      HTTPCACHE_ENABLED=True,
      HTTPCACHE_STORAGE='scrapy.extensions.httpcache.DbmCacheStorage',
      RETRY_HTTP_CODES=[408, 429],
      # CONCURRENT_REQUESTS are set to large values just to give AUTOTHROTTLE
      # some space for maneuvers, but the latter is what limits concurrency.
      CONCURRENT_REQUESTS=1000,
      CONCURRENT_REQUESTS_PER_DOMAIN=500,
      AUTOTHROTTLE_TARGET_CONCURRENCY=20,
      AUTOTHROTTLE_ENABLED=True,
      AUTOTHROTTLE_START_DELAY=1,
  ))
  process.crawl(RietveldSpider, bucket)
  process.start()


if __name__ == '__main__':
  sys.exit(main())
