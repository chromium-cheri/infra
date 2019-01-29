# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import hashlib

from google.appengine.ext import ndb


class DependencyRepository(ndb.Model):
  # The source absolute path of the checkout into the root repository.
  # Example: "//third_party/pdfium/" for pdfium in a chromium/src checkout.
  path = ndb.StringProperty(indexed=False)

  # The Gitiles hostname, e.g. "pdfium.googlesource.com".
  server_host = ndb.StringProperty(indexed=False)

  # The Gitiles project name, e.g. "pdfium.git".
  project = ndb.StringProperty(indexed=False)

  # The commit hash of the revision.
  revision = ndb.StringProperty(indexed=False)

  @property
  def project_url(self):
    return 'https://%s/%s' % (self.server_host, self.project)


class GitilesCommit(ndb.Model):
  """Represents a Gitiles commit."""

  # The Gitiles hostname, e.g. "chromium.googlesource.com".
  server_host = ndb.StringProperty(indexed=True)

  # The Gitiles project name, e.g. "chromium/src".
  project = ndb.StringProperty(indexed=True)

  # The giiles ref, e.g. "refs/heads/master".
  # NOT a branch name: if specified, must start with "refs/".
  ref = ndb.StringProperty(indexed=True)

  # The commit hash of the revision.
  revision = ndb.StringProperty(indexed=False)


class PostsubmitReport(ndb.Model):
  """Represents a postsubmit code coverage report."""

  # The Gitiles commit.
  gitiles_commit = ndb.StructuredProperty(GitilesCommit, indexed=True)

  # An increasing numeric number assigned to each commit.
  commit_position = ndb.IntegerProperty(indexed=True)

  # Timestamp when the commit was committed.
  commit_timestamp = ndb.DateTimeProperty(indexed=True)

  # Manifest of all the code checkouts when the coverage report is generated.
  # In descending order by the length of the relative path in the root checkout.
  manifest = ndb.LocalStructuredProperty(
      DependencyRepository, repeated=True, indexed=False)

  # The top level coverage metric of the report, with a list of 3 dictionaries
  # for 'line', 'function' and 'region' respectively, and each dict has format:
  # {'covered': 9526650, 'total': 12699841, 'name': u'|name|'}
  summary_metrics = ndb.JsonProperty(indexed=False)

  # The build id that uniquely identifies the build.
  build_id = ndb.IntegerProperty(indexed=False)

  # Used to control is a report is visible to the users, and the main use cause
  # is to quanrantine a 'bad' report. All the reports are visible to admins.
  visible = ndb.BooleanProperty(indexed=True, default=False)

  @classmethod
  def _CreateKey(cls, server_host, project, ref, revision):
    return ndb.Key(cls, '%s$%s$%s$%s' % (server_host, project, ref, revision))

  @classmethod
  def Create(cls, server_host, project, ref, revision, commit_position,
             commit_timestamp, manifest, summary_metrics, build_id, visible):
    key = cls._CreateKey(server_host, project, ref, revision)
    gitiles_commit = GitilesCommit(
        server_host=server_host, project=project, ref=ref, revision=revision)
    return cls(
        key=key,
        gitiles_commit=gitiles_commit,
        commit_position=commit_position,
        commit_timestamp=commit_timestamp,
        manifest=manifest,
        summary_metrics=summary_metrics,
        build_id=build_id,
        visible=visible)

  @classmethod
  def Get(cls, server_host, project, ref, revision):
    return cls._CreateKey(server_host, project, ref, revision).get()


class CLPatchset(ndb.Model):
  """Represents a CL patchset."""

  # The Gerrit hostname, e.g. "chromium-review.googlesource.com".
  server_host = ndb.StringProperty(indexed=True)

  # The Gerrit project name, e.g. "chromium/src".
  # Note that project is optional because the other three already uniquely
  # identifies a CL patchset.
  project = ndb.StringProperty(indexed=True)

  # The Gerrrit change number, e.g. "138000".
  change = ndb.IntegerProperty(indexed=True)

  # The Gerrit patchset number, e.g. "2".
  patchset = ndb.IntegerProperty(indexed=True)


class PresubmitCoverageData(ndb.Model):
  """Represents the code coverage data of a change during presubmit."""

  # The CL patchset.
  cl_patchset = ndb.StructuredProperty(CLPatchset, indexed=True)

  # A list of file level coverage data for all the source files modified by the
  # this CL.
  data = ndb.JsonProperty(indexed=False, compressed=True)

  @classmethod
  def _CreateKey(cls, server_host, change, patchset):
    return ndb.Key(cls,
                   '%s$%s$%s' % (server_host, change, patchset))

  @classmethod
  def Create(cls, server_host, change, patchset, data, project=None):
    key = cls._CreateKey(server_host, change, patchset)
    cl_patchset = CLPatchset(
        server_host=server_host,
        project=project,
        change=change,
        patchset=patchset)
    return cls(key=key, cl_patchset=cl_patchset, data=data)

  @classmethod
  def Get(cls, server_host, change, patchset):
    return cls._CreateKey(server_host, change, patchset).get()


class FileCoverageData(ndb.Model):
  """Represents the code coverage data of a single file."""

  # The Gitiles commit.
  gitiles_commit = ndb.StructuredProperty(GitilesCommit, indexed=True)

  # Source absoluate file path.
  path = ndb.StringProperty(indexed=True)

  # Coverage data for a single file.
  data = ndb.JsonProperty(indexed=False, compressed=True)

  @classmethod
  def _CreateKey(cls, server_host, project, ref, revision, path):
    return ndb.Key(
        cls, '%s$%s$%s$%s$%s' % (server_host, project, ref, revision, path))

  @classmethod
  def Create(cls, server_host, project, ref, revision, path, data):
    key = cls._CreateKey(server_host, project, ref, revision, path)
    gitiles_commit = GitilesCommit(
        server_host=server_host, project=project, ref=ref, revision=revision)
    return cls(key=key, gitiles_commit=gitiles_commit, path=path, data=data)

  @classmethod
  def Get(cls, server_host, project, ref, revision, path):
    return cls._CreateKey(server_host, project, ref, revision, path).get()


class SummaryCoverageData(ndb.Model):
  """Represents the code coverage data of a directory or a component."""

  # The Gitiles commit.
  gitiles_commit = ndb.StructuredProperty(GitilesCommit, indexed=True)

  # Type of the summary coverage data.
  data_type = ndb.StringProperty(indexed=True, choices=['dirs', 'components'])

  # Source absoluate path to the file or path to the components.
  # e.g. /media/cast/net/rtp/frame_buffer.cc and Blink>Fonts.
  path = ndb.StringProperty(indexed=True)

  # Coverage data for a directory or a component.
  data = ndb.JsonProperty(indexed=False, compressed=True)

  @classmethod
  def _CreateKey(cls, server_host, project, ref, revision, path):
    return ndb.Key(
        cls, '%s$%s$%s$%s$%s' % (server_host, project, ref, revision, path))

  @classmethod
  def Create(cls, server_host, project, ref, revision, data_type, path, data):
    if data_type == 'dirs':
      assert path.startswith('//'), 'Directory path must start with //'

    key = cls._CreateKey(server_host, project, ref, revision, path)
    gitiles_commit = GitilesCommit(
        server_host=server_host, project=project, ref=ref, revision=revision)
    return cls(
        key=key,
        gitiles_commit=gitiles_commit,
        data_type=data_type,
        path=path,
        data=data)

  @classmethod
  def Get(cls, server_host, project, ref, revision, path):
    return cls._CreateKey(server_host, project, ref, revision, path).get()

# todo, remove
"""
class CoverageData(ndb.Model):
  Represents the code coverage data of a single file or directory.

  server_host = ndb.StringProperty(indexed=True)

  code_revision_index = ndb.StringProperty(indexed=False)

  data_type = ndb.StringProperty(indexed=True)

  path = ndb.StringProperty(indexed=True)

  data = ndb.JsonProperty(indexed=False, compressed=True)

  @staticmethod
  def _CreateKey(server_host, code_revision_index, data_type, path):
    return hashlib.sha1('%s$%s$%s$%s' % (server_host, code_revision_index,
                                         data_type, path)).hexdigest()

  @classmethod
  def Create(cls, server_host, code_revision_index, data_type, path, data):
    return cls(
        key=ndb.Key(
            cls,
            cls._CreateKey(server_host, code_revision_index, data_type, path)),
        server_host=server_host,
        code_revision_index=code_revision_index,
        path=path,
        data=data)

  @classmethod
  def Get(cls, server_host, code_revision_index, data_type, path):
    return ndb.Key(
        cls, cls._CreateKey(server_host, code_revision_index, data_type,
                            path)).get()
"""
