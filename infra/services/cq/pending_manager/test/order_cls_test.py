# Copyright (c) 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Unit tests for pending_manager.order_cls."""

import datetime
import itertools
import logging
import threading
import unittest

import attr
import mock
from google.protobuf import duration_pb2

from infra_internal.services.cq.pending_manager import base
from infra_internal.services.cq.pending_manager import order_cls
from infra_internal.services.cq.test import gerrit_fakes


class OrderCLsTest(unittest.TestCase):
  def test_one(self):
    cl = gerrit_fakes.cl(dependencies=())
    self.assertEqual(order_cls.optimize([cl]), [cl])

  def test_one_with_bogus_deps(self):
    cl = gerrit_fakes.cl(dependencies=(
      gerrit_fakes.dep(number=3),
    ))
    self.assertEqual(order_cls.optimize([cl]), [cl])

    cl = gerrit_fakes.cl(dependencies=(
      gerrit_fakes.dep(number=3, hard_requirement=True),
    ))
    self.assertEqual(order_cls.optimize([cl]), [cl])

  def test_disjoint(self):
    xCL = gerrit_fakes.cl(13, dependencies=())
    yCL = gerrit_fakes.cl(23, dependencies=())
    self.assertEqual(order_cls.optimize([xCL, yCL]), [xCL, yCL])

    xCL = gerrit_fakes.cl(13, dependencies=(
      gerrit_fakes.dep(23),
    ))
    self.assertEqual(order_cls.optimize([xCL, yCL]), [yCL, xCL])

  def test_2_hard_requirement(self):
    cl24 = gerrit_fakes.cl(24, dependencies=(
      gerrit_fakes.dep(33, hard_requirement=True),
    ))
    cl33 = gerrit_fakes.cl(33, dependencies=())
    self.assertEqual(order_cls.optimize([cl24, cl33]), [cl33, cl24])

  def test_2_hard_requirement_and_soft_cycle(self):
    cl24 = gerrit_fakes.cl(24, dependencies=(
      gerrit_fakes.dep(33, hard_requirement=True),
    ))
    cl33 = gerrit_fakes.cl(33, dependencies=(
      gerrit_fakes.dep(24, hard_requirement=False),
    ))
    self.assertEqual(order_cls.optimize([cl24, cl33]), [cl33, cl24])

  def test_2_hard_requirement_and_hard_cycle(self):
    cl24 = gerrit_fakes.cl(24, dependencies=(
      gerrit_fakes.dep(33, hard_requirement=True),
    ))
    cl33 = gerrit_fakes.cl(33, dependencies=(
      gerrit_fakes.dep(24, hard_requirement=True),
    ))
    with self.assertRaises(ValueError):
      order_cls.optimize([cl24, cl33])

  def test_chain_of_3(self):
    cl24 = gerrit_fakes.cl(24, dependencies=(
      gerrit_fakes.dep(23, hard_requirement=True),
      gerrit_fakes.dep(22, hard_requirement=False),
    ))
    cl23 = gerrit_fakes.cl(23, dependencies=(
      gerrit_fakes.dep(22, hard_requirement=True),
    ))
    cl22 = gerrit_fakes.cl(22, dependencies=())
    self.assertEqual(order_cls.optimize([cl24, cl22, cl23]), [cl22, cl23, cl24])

    # soft cycle is OK.
    cl22 = gerrit_fakes.cl(22, dependencies=(
      gerrit_fakes.dep(24, hard_requirement=False),
    ))
    self.assertEqual(order_cls.optimize([cl24, cl22, cl23]), [cl22, cl23, cl24])

  def test_soft_satisfiable(self):
    cl24 = gerrit_fakes.cl(24, dependencies=(
      gerrit_fakes.dep(23, hard_requirement=False),
      gerrit_fakes.dep(25, hard_requirement=False),
    ))
    cl23 = gerrit_fakes.cl(23, dependencies=(
      gerrit_fakes.dep(25, hard_requirement=False),
    ))
    cl25 = gerrit_fakes.cl(25, dependencies=())
    self.assertEqual(order_cls.optimize([cl24, cl23, cl25]), [cl25, cl23, cl24])

  def test_ignore_soft_deps(self):
    cl24 = gerrit_fakes.cl(24, dependencies=(
      gerrit_fakes.dep(23, hard_requirement=True),
    ))
    cl23 = gerrit_fakes.cl(23, dependencies=(
      gerrit_fakes.dep(55),
    ))
    cl55 = gerrit_fakes.cl(55, dependencies=(
      gerrit_fakes.dep(24),
    ))
    self.assertEqual(order_cls.optimize([cl24, cl23, cl55]), [cl55, cl23, cl24])

    # Order of input args shouldn't matter.
    self.assertEqual(order_cls.optimize([cl55, cl24, cl23]), [cl55, cl23, cl24])

  def test_pathologic(self):
    # Simulates a complete digraph with N CLs s.t. hard_requirement=True edges
    # forming a linked chain {1 <- 2 <- 3 <- ... <- N}.
    # Total edges: N*(N-1), of which chain is length of (N-1).
    N = 10  # On tandrii@ workstation, N=40 burns 1s of CPU.
    cls = []
    for n in xrange(1, N+1):
      deps = tuple(gerrit_fakes.dep(d, hard_requirement=(d+1 == n))
                   for d in xrange(1, N+1) if d != n)
      cls.append(gerrit_fakes.cl(n, dependencies=deps))

    ordered, ignored_edges_count = order_cls._optimize(cls)
    self.assertEqual(ordered, cls)
    self.assertEqual(ignored_edges_count, (N-1)**2)
