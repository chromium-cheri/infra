# Copyright (c) 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from infra_internal.services.cq.pb import cq_pb2
from infra_internal.services.cq.verification import cqlinter
from infra_internal.services.cq.verification import fake
from infra_internal.services.cq.verification import gerrit_cq_ability
from infra_internal.services.cq.verification import tree_status
from infra_internal.services.cq.verification import tryjob


def create_from_config(cfg, rpc_clients, attempt):
  """Creates Verifier objects from a Verifiers proto message.

  Args:
    cfg (cq_pb2.Verfiers): verifiers config for this attempt.
    rpc_clients (service_util.RPCClients): clients for use by veriifers.
    attempt (verifications.base.Verified): attempt on which to work.

  Returns:
    A list of Verifier objects.
  """

  instances = []

  def add(cls, verifier_config):
    v = cls.from_config(verifier_config, rpc_clients, attempt)
    assert v is not None
    instances.append(v)

  # Special fake verifier, used only in tests.
  if cfg.HasField('fake'):
    add(fake.FakeVerifier, cfg.fake)

  if cfg.HasField('cqlinter'):
    add(cqlinter.CQLinterVerifier, cfg.cqlinter)
  if cfg.HasField('gerrit_cq_ability'):
    add(gerrit_cq_ability.GerritCQAbilityVerifier, cfg.gerrit_cq_ability)
  if cfg.HasField('tree_status'):
    add(tree_status.TreeStatusVerifier, cfg.tree_status)

  if cfg.HasField('tryjob'):
    # tryjob cfg is tricky - we have to split the experimental builders
    # out (if any) and create a ExperimentalTryjobVerifier for them.

    experimental = cq_pb2.Verifiers.Tryjob()
    normal = cq_pb2.Verifiers.Tryjob()

    experimental.retry_config.CopyFrom(cfg.tryjob.retry_config)
    normal.retry_config.CopyFrom(cfg.tryjob.retry_config)

    for builder in cfg.tryjob.builders:
      to = normal
      if builder.experiment_percentage > 0:
        to = experimental
      to.builders.add().CopyFrom(builder)

    if experimental.builders:
      add(tryjob.ExperimentalTryjobVerifier, experimental)
    if normal.builders:
      add(tryjob.TryjobVerifier, normal)

  return instances
