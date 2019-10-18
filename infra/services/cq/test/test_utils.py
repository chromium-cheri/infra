# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.protobuf import text_format

from infra_internal.services.cq import project_utils
from infra_internal.services.cq.pb import cq_pb2


def _basic_config_template(project):
  return """
  config_groups {
    gerrit {
      url: "https://chromium-review.example.com"
      projects: {
        name: "PROJECT_NAME"
        ref_regexp: "refs/heads/master"
      }
    }
    verifiers {
      gerrit_cq_ability { committer_list: "project-PROJECT_NAME-committers" }
    }
  }
  config_groups {
    gerrit {
      url: "https://chromium-review.example.com"
      projects: {
        name: "PROJECT_NAME"
        ref_regexp: "refs/other/ref"
      }
    }
    verifiers {
      gerrit_cq_ability { committer_list: "project-PROJECT_NAME-committers" }
    }
  }
  """.replace('PROJECT_NAME', project)


def basic_config(
    augment_textpb='',
    revision='deadbeef',
    project='chromium',
    augment_verifiers=None):
  """Creates ProjectConfig based on basic config.

  Arguments:
    augment_textpb (string): text proto applied on top of basic config.
    project (string): CQ project name
    revision (string): LUCI config revision of this config.
    augment_verifiers (string): text proto applied to verifiers in
      each config group.
  Returns:
    project_utils.ProjectConfig
  """
  cfg = cq_pb2.Config()
  text_format.Merge(_basic_config_template(project), cfg)
  text_format.Merge(augment_textpb or '', cfg)
  if augment_verifiers:
    for cg in cfg.config_groups:
      text_format.Merge(augment_verifiers, cg.verifiers)
  return project_utils.ProjectConfig(
      project_proto_config=cfg,
      project=project,
      revision=revision)


def make_config(
    text_proto,
    project='chromium',
    revision='deadbeef'):
  """Creates ProjectConfig completely based on provided config.

  Arguments:
    text_proto (string): text proto completely defining config.
    project (string): CQ project name
    revision (string): LUCI config revision of this config.
  Returns:
    project_utils.ProjectConfig
  """
  cfg = cq_pb2.Config()
  text_format.Merge(text_proto, cfg)
  return project_utils.ProjectConfig(
      project_proto_config=cfg,
      project=project,
      revision=revision)


def make_try_job_config(text_proto):
  """Creates a cq_pb2.Verifiers.Tryjob message from a text protobuf."""
  ret = cq_pb2.Verifiers.Tryjob()
  text_format.Merge(text_proto, ret)
  return ret
