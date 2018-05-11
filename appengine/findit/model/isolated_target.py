# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb


class IsolatedTarget(ndb.Model):
  """Represents a test target that has been isolated by a builder.

  The isolated hash of a given target is used as the key for this model because
  of its likely uniqueness.
  """

  # Luci project, such as 'chromium'.
  luci_project = ndb.StringProperty(required=True)

  # Buildbucket bucket. Note that this is expected to be the suffix to
  # 'luci.<project>' e.g. For 'luci.chromium.ci' this is expected to be 'ci'.
  bucket = ndb.StringProperty(required=True)

  # For querying by master, important for pre-luci builds
  master_name = ndb.StringProperty(required=True)

  # Name of the builder name whose build configuration the isolated build
  # matches. (It does not have to match the actual builder that compiled it).
  # e.g. 'Linux Builder', use parent_buildername when appropriate.
  builder_name = ndb.StringProperty(required=True)

  # e.g. 'chromium.googlesource.com'.
  git_host = ndb.StringProperty(required=True)

  # e.g. 'chromium/src'. Note that this excludes .git.
  git_project = ndb.StringProperty(required=True)

  # e.g. 'refs/heads/master'. This is the ref that the ci builder builds from.
  git_ref = ndb.StringProperty(required=True)

  # e.g. 'https://ci.chromium.org/p/chromium/builders/luci.chromium.ci/Linux
  # Builder/102460' or as presented by the 'url' field of buildbucket's build
  # response.
  build_url = ndb.StringProperty(required=True)

  # e.g. 'browser_tests' the compile target as named in the output of the
  # isolating step.
  target_name = ndb.StringProperty(required=True)

  # An integer representing the number component of the commit position string.
  # e.g. 557975 for 'refs/heads/master@{#557975}'.
  commit_position = ndb.IntegerProperty(required=True)

  @staticmethod
  def _CreateKey(isolated_hash):
    return ndb.Key(IsolatedTarget, isolated_hash)

  @staticmethod
  def Get(isolated_hash):
    return IsolatedTarget._CreateKey(isolated_hash).get()

  @staticmethod
  def Create(luci_project, bucket, master_name, builder_name, git_host,
             git_project, git_ref, build_url, target_name, isolated_hash,
             commit_position):
    return IsolatedTarget(
        key=IsolatedTarget._CreateKey(isolated_hash),
        luci_project=luci_project,
        bucket=bucket,
        master_name=master_name,
        builder_name=builder_name,
        git_host=git_host,
        git_project=git_project,
        git_ref=git_ref,
        build_url=build_url,
        target_name=target_name,
        commit_position=commit_position)

  @staticmethod
  def FindBefore(luci_project,
                 bucket,
                 builder_name,
                 git_host,
                 git_project,
                 git_ref,
                 target_name,
                 commit_position,
                 limit=1):
    """Get isolates with the matching config built at previous revisions."""
    return IsolatedTarget.query(
        IsolatedTarget.luci_project == luci_project,
        IsolatedTarget.bucket == bucket,
        IsolatedTarget.builder_name == builder_name,
        IsolatedTarget.git_host == git_host,
        IsolatedTarget.git_project == git_project,
        IsolatedTarget.git_ref == git_ref,
        IsolatedTarget.target_name == target_name,
        IsolatedTarget.commit_position < commit_position).order(
            -IsolatedTarget.commit_position).fetch(limit=limit)

  @staticmethod
  def FindBeforeLegacy(master_name,
                       builder_name,
                       git_host,
                       git_project,
                       git_ref,
                       target_name,
                       commit_position,
                       limit=1):
    """Same as FindBefore, but using master_name instead of project + bucket."""
    return IsolatedTarget.query(
        IsolatedTarget.master_name == master_name,
        IsolatedTarget.builder_name == builder_name,
        IsolatedTarget.git_host == git_host,
        IsolatedTarget.git_project == git_project,
        IsolatedTarget.git_ref == git_ref,
        IsolatedTarget.target_name == target_name,
        IsolatedTarget.commit_position < commit_position).order(
            -IsolatedTarget.commit_position).fetch(limit=limit)

  @staticmethod
  def FindAtOrAfter(luci_project,
                    bucket,
                    builder_name,
                    git_host,
                    git_project,
                    git_ref,
                    target_name,
                    commit_position,
                    limit=1):
    """Get isolates with the matching config built at or after the revision."""
    return IsolatedTarget.query(
        IsolatedTarget.luci_project == luci_project,
        IsolatedTarget.bucket == bucket,
        IsolatedTarget.builder_name == builder_name,
        IsolatedTarget.git_host == git_host,
        IsolatedTarget.git_project == git_project,
        IsolatedTarget.git_ref == git_ref,
        IsolatedTarget.target_name == target_name,
        IsolatedTarget.commit_position >= commit_position).order(
            IsolatedTarget.commit_position).fetch(limit=limit)

  @staticmethod
  def FindAtOrAfterLegacy(master_name,
                          builder_name,
                          git_host,
                          git_project,
                          git_ref,
                          target_name,
                          commit_position,
                          limit=1):
    """Same as FindAtOrAfter using master_name instead of project + bucket."""
    return IsolatedTarget.query(
        IsolatedTarget.master_name == master_name,
        IsolatedTarget.builder_name == builder_name,
        IsolatedTarget.git_host == git_host,
        IsolatedTarget.git_project == git_project,
        IsolatedTarget.git_ref == git_ref,
        IsolatedTarget.target_name == target_name,
        IsolatedTarget.commit_position >= commit_position).order(
            IsolatedTarget.commit_position).fetch(limit=limit)
