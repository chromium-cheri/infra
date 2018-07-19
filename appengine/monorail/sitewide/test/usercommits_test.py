# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Tests for the UserCommits module."""

import unittest

import mock
import mox

from mock import Mock

import settings
from sitewide import usercommits
from framework import sql
from services import service_manager
from testing import fake
from testing import testing_helpers

class UserCommitsTest(unittest.TestCase):

  def setUp(self):
    self.mox = mox.Mox()
    self.cnxn = fake.MonorailConnection()
    self.user_service = fake.UserService()
    self.services = service_manager.Services(
        user=fake.UserService())
    self.services.user.usercommits_tbl =self.mox.CreateMock(sql.SQLTableManager)
    self.mox.StubOutWithMock(settings, 'usercommits_backfill_max')
    settings.usercommits_backfill_max = 2
    self.mox.StubOutWithMock(settings, 'max_rows_in_usercommits_table')
    settings.max_rows_in_usercommits_table = 1
    self.mox.StubOutWithMock(settings, 'repo_urls')
    settings.repo_urls = ['https://chromium.googlesource.com/infra/infra/']

    self.gitiles_json_dict = {
      "log": [
        {
          "commit": "96753d0ac9dba51216be0c94d198a5c0103d0146",
          "tree": "f9d698d8fbe84784e6ad8393926864e3609aa52c",
          "parents": [
            "3a23146c0e8ca48461330fb280c8c241722aa1a4"
          ],
          "author": {
            "name": "C",
            "email": "c@chromium.org",
            "time": "Wed Jul 18 21:45:28 2018"
          },
          "committer": {
            "name": "recipe-roller",
            "email": "recipe-roller@chromium.org",
            "time": "Wed Jul 18 21:45:28 2018"
          },
          "message": "message C"
        },
        {
          "commit": "3a23146c0e8ca48461330fb280c8c241722aa1a4",
          "tree": "9ca17df4e9eda6ad4ad40d51f51f752cf8ca6a05",
          "parents": [
            "671b868f34028bd58b05fd91a664fb4b21c8ecf0"
          ],
          "author": {
            "name": "B",
            "email": "b@chromium.org",
            "time": "Wed Jul 18 21:29:28 2018"
          },
          "committer": {
            "name": "recipe-roller",
            "email": "recipe-roller@chromium.org",
            "time": "Wed Jul 18 21:29:28 2018"
          },
          "message": "message B"
        },
        {
          "commit": "671b868f34028bd58b05fd91a664fb4b21c8ecf0",
          "tree": "7a02e6c4c492e380d69dc1ccd8ffdfd52e59fff6",
          "parents": [
            "7f4c64d9c74ddae70703faeda4986629d7d8dee8"
          ],
          "author": {
            "name": "A",
            "email": "a@chromium.org",
            "time": "Wed Jul 18 20:57:07 2018"
          },
          "committer": {
            "name": "recipe-roller",
            "email": "recipe-roller@chromium.org",
            "time": "Wed Jul 18 20:57:07 2018"
          },
          "message": "message A"
        }
      ],
        "next": "54f489631b5337df4cb3f0a94f06a840b53db0ac"
    }


  def SetUpDropRows_OverLimit(self):
    self.services.user.usercommits_tbl.SelectValue(self.cnxn,
        'COUNT(*)').AndReturn(2)
    self.services.user.usercommits_tbl.Select(self.cnxn,
        cols=['commit_sha'],
        order_by=[('commit_time DESC', [])],
        offset=settings.max_rows_in_usercommits_table,
        limit=18446744073709551615).AndReturn([('sha',)])
    self.services.user.usercommits_tbl.Delete(self.cnxn,
      commit_sha=['sha1'])

  def testDropRows_OverLimit(self):
    self.SetUpDropRows_OverLimit()
    usercommitscron = usercommits.GetCommitsCron('req', 'resp',
        services=self.services)
    self.mox.ReplayAll()
    usercommitscron.DropRows(self.cnxn)
    self.mox.VerifyAll()

  def SetUpDropRows_OverLimit(self):
    self.services.user.usercommits_tbl.SelectValue(self.cnxn,
        'COUNT(*)').AndReturn(1)

  def testDropRows_OverLimit(self):
    self.SetUpDropRows_OverLimit()
    usercommitscron = usercommits.GetCommitsCron('req', 'resp',
        services=self.services)
    self.mox.ReplayAll()
    usercommitscron.DropRows(self.cnxn)
    self.mox.VerifyAll()

  def SetUpInitializeRepo_PopulatedTable(self, usercommitscron):
    self.services.user.usercommits_tbl.Select(
        self.cnxn,
        cols=['commit_time'],
        order_by=[('commit_time', [])],
        limit=1).AndReturn([(1531947427,)])
    self.mox.StubOutWithMock(usercommitscron, "FetchGitilesData")
    usercommitscron.FetchGitilesData(
        "https://chromium.googlesource.com/infra/infra/+log/?").AndReturn(
        self.gitiles_json_dict)
    self.mox.StubOutWithMock(self.services.user, "LookupUserID")
    self.services.user.LookupUserID(
        self.cnxn, "c@chromium.org", autocreate=True).AndReturn(int(3))
    self.services.user.LookupUserID(
        self.cnxn, "b@chromium.org", autocreate=True).AndReturn(int(2))
    self.services.user.LookupUserID(
        self.cnxn, "a@chromium.org", autocreate=True).AndReturn(int(1))

  def testInitializeRepo_PopulatedTable(self):
    usercommitscron = usercommits.GetCommitsCron('req', 'resp',
        services=self.services)
    self.SetUpInitializeRepo_PopulatedTable(usercommitscron)
    self.mox.ReplayAll()
    rows = usercommitscron.InitializeRepo(self.cnxn,
        'https://chromium.googlesource.com/infra/infra/')
    self.mox.VerifyAll()
    self.assertEquals([
        ["96753d0ac9dba51216be0c94d198a5c0103d0146",3,1531975528.0,"message C",
        "https://chromium.googlesource.com/infra/infra/"],
        ["3a23146c0e8ca48461330fb280c8c241722aa1a4", 2,1531974568.0,"message B",
        "https://chromium.googlesource.com/infra/infra/"],
        ], rows)
