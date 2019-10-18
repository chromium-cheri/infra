# Copyright (c) 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import unittest

import mock
from google.protobuf import text_format

from infra_internal.services.cq import service_util
from infra_internal.services.cq.pb import cq_pb2
from infra_internal.services.cq.test import mocks
from infra_internal.services.cq.verification import base
from infra_internal.services.cq.verification import cqlinter
from infra_internal.services.cq.verification import factory
from infra_internal.services.cq.verification import fake
from infra_internal.services.cq.verification import gerrit_cq_ability
from infra_internal.services.cq.verification import tree_status
from infra_internal.services.cq.verification import tryjob


def make_verifiers_config(text_proto):
  cfg = cq_pb2.Verifiers()
  text_format.Merge(text_proto, cfg)
  return cfg


class FactoryTest(unittest.TestCase):
  def setUp(self):
    self.mock_rpc_clients = service_util.RPCClients(
        mock.Mock(), mock.Mock(), mock.Mock(), mock.Mock())
    self.attempt = mocks.AttemptMock()

  def test_fake(self):
    config = make_verifiers_config(
        'fake { eventual_state: "failed"\n delay: 2\nname: "fakename"}')
    verifiers = factory.create_from_config(
        config, self.mock_rpc_clients, self.attempt)
    self.assertEqual(1, len(verifiers))
    f = verifiers[0]
    self.assertIsInstance(f, fake.FakeVerifier)
    self.assertEqual(f.name, 'fakename')
    self.assertEqual(f._eventual_state, base.VerifierState.FAILED)
    self.assertEqual(f._delay, 2)

  def test_cqlinter(self):
    config = make_verifiers_config('cqlinter {}')
    verifiers = factory.create_from_config(
        config, self.mock_rpc_clients, self.attempt)
    self.assertEqual(1, len(verifiers))
    self.assertIsInstance(verifiers[0], cqlinter.CQLinterVerifier)
    self.assertIs(verifiers[0]._attempt, self.attempt)

  def test_gerrit_cq_ability(self):
    config = make_verifiers_config('''
        gerrit_cq_ability {
          committer_list: "bar"
          dry_run_access_list: "foo"
        }
    ''')
    verifiers = factory.create_from_config(
        config, self.mock_rpc_clients, self.attempt)

    self.assertEqual(1, len(verifiers))
    self.assertIsInstance(verifiers[0],
        gerrit_cq_ability.GerritCQAbilityVerifier)

  def test_tree_status(self):
    config = make_verifiers_config('tree_status {}')
    verifiers = factory.create_from_config(
        config, self.mock_rpc_clients, self.attempt)

    self.assertEqual(1, len(verifiers))
    self.assertIsInstance(verifiers[0], tree_status.TreeStatusVerifier)

  def test_try_job_no_experiment(self):
    config = make_verifiers_config('''
        tryjob {
          builders {
            name: "*/foo/bar"
          }
          retry_config {single_quota: 1234}
        }
    ''')
    verifiers = factory.create_from_config(
        config, self.mock_rpc_clients, self.attempt)

    self.assertEqual(1, len(verifiers))
    self.assertIsInstance(verifiers[0], tryjob.TryjobVerifier)
    self.assertEqualProtos(config.tryjob, verifiers[0]._config)

  def test_try_job_only_experiment(self):
    config = make_verifiers_config('''
        tryjob {
          builders {
            name: "*/foo/bar"
            experiment_percentage: 42.0
          }
          retry_config {}
        }
    ''')
    verifiers = factory.create_from_config(
        config, self.mock_rpc_clients, self.attempt)

    self.assertEqual(1, len(verifiers))
    self.assertIsInstance(verifiers[0], tryjob.ExperimentalTryjobVerifier)
    self.assertEqualProtos(config.tryjob, verifiers[0]._config)

  def test_try_job_both(self):
    config = make_verifiers_config('''
        tryjob {
          builders {
            name: "*/foo/bar"
          }
          builders {
            name: "*/foo/baz"
            experiment_percentage: 42.0
          }
          retry_config {single_quota: 1234}
        }
    ''')
    verifiers = factory.create_from_config(
        config, self.mock_rpc_clients, self.attempt)

    self.assertEqual(2, len(verifiers))
    experimental = verifiers[0]
    normal = verifiers[1]
    self.assertIsInstance(experimental, tryjob.ExperimentalTryjobVerifier)
    self.assertIsInstance(normal, tryjob.TryjobVerifier)

    self.assertEqual(make_verifiers_config('''
        tryjob {
          builders {
            name: "*/foo/baz"
            experiment_percentage: 42.0
          }
          retry_config {single_quota: 1234}
        }
    ''').tryjob, experimental._config)
    self.assertEqualProtos(make_verifiers_config('''
        tryjob {
          builders {
            name: "*/foo/baz"
            experiment_percentage: 42.0
          }
          retry_config {single_quota: 1234}
        }
    ''').tryjob, experimental._config)

  def assertEqualProtos(self, a, b):
    self.assertEqual(str(a).splitlines(), str(b).splitlines())
