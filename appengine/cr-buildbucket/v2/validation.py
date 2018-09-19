# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Validates V2 proto messages.

Internally, this module is a bit magical. It keeps a stack of fields currently
being validated per thread. It is used to construct a path to an invalid field
value.
"""

import collections
import contextlib
import re
import threading

from proto import build_pb2
from proto import common_pb2
from proto import step_pb2

import buildtags
import errors


class Error(Exception):
  """Raised on validation errors."""


PUBSUB_USER_DATA_MAX_LENGTH = 4096

# swarming/swarming.py and v2/api.py reserve these properties.
# swarming/swarming.py does a redundant check, see validate_build_parameters().
RESERVED_PROPERTY_PATHS = [
    # Reserved for buildbucket internals.
    ['buildbucket'],

    # Deprecated in favor of api.buildbucket.builder.builder,
    # https://chromium.googlesource.com/infra/luci/recipes-py/+/master/recipe_modules/buildbucket/api.py
    # Prohibited.
    ['buildername'],

    # Deperecated, prohibited.
    ['blamelist'],

    # Deprecated in favor of api.buildbucket.build_input.gitiles_commit,
    # https://chromium.googlesource.com/infra/luci/recipes-py/+/master/recipe_modules/buildbucket/api.py
    # Prohibited.
    ['revision'],
    ['branch'],
    ['repository'],

    # Set to const true.
    ['$recipe_engine/runtime', 'is_luci'],

    # Populated from Build.input.experimental.
    ['$recipe_engine/runtime', 'is_experimental'],
]

################################################################################
# Validation of common.proto messages.
# The order of functions must match the order of messages in common.proto.


def validate_gerrit_change(change):
  """Validates common_pb2.GerritChange."""
  # project is not required.
  _check_truth(change, 'host', 'change', 'patchset')


def validate_gitiles_commit(commit):
  """Validates common_pb2.GitilesCommit."""
  _check_truth(commit, 'host', 'project')
  if not commit.id and not commit.ref:
    _err('id or ref is required')
  if commit.id:
    with _enter('id'):
      _validate_hex_sha1(commit.id)
  if commit.ref:
    if not commit.ref.startswith('refs/'):
      _enter_err('ref', 'must start with "refs/"')
  if commit.position and not commit.ref:
    _err('position requires ref')


def validate_tags(string_pairs, mode):
  """Validates a list of common.StringPair tags.

  For mode, see buildtags.validate_tags docstring.
  """
  for p in string_pairs:
    if ':' in p.key:
      _err('tag key "%s" cannot have a colon', p.key)

  try:
    tags = ['%s:%s' % (p.key, p.value) for p in string_pairs]
    buildtags.validate_tags(tags, mode)
  except errors.InvalidInputError as ex:
    _err(ex.message)


################################################################################
# Validation of build.proto messages.
# The order of functions must match the order of messages in common.proto.


def validate_builder_id(builder_id):
  """Validates build_pb2.BuilderID."""
  _check_truth(builder_id, 'project', 'bucket', 'builder')


################################################################################
# Validation of rpc.proto messages.
# The order of functions must match the order of messages in common.proto.


def validate_get_build_request(req):
  """Validates rpc_pb2.GetBuildRequest."""
  if req.id:
    if req.HasField('builder') or req.build_number:
      _err('id is mutually exclusive with builder and build_number')
  elif req.HasField('builder') and req.build_number:
    validate_builder_id(req.builder)
  else:
    _err('id or (builder and build_number) are required')


def validate_search_builds_request(req):
  """Validates rpc_pb2.SearchBuildRequest."""
  with _enter('predicate'):
    validate_build_predicate(req.predicate)
  _validate_paged_request(req)


def validate_schedule_build_request(req):
  _check_truth(req, 'request_id')

  if not req.HasField('builder') and not req.template_build_id:
    _err('builder or template_build_id is required')

  if req.HasField('builder'):
    with _enter('builder'):
      validate_builder_id(req.builder)

  with _enter('properties'):
    for path in RESERVED_PROPERTY_PATHS:
      if _struct_has_path(req.properties, path):
        _err('property path %r is reserved', path)

  if req.HasField('gitiles_commit'):
    with _enter('gitiles_commit'):
      validate_gitiles_commit(req.gitiles_commit)

  _check_repeated(req, 'gerrit_changes', validate_gerrit_change)

  with _enter('tags'):
    validate_tags(req.tags, 'new')

  _check_repeated(req, 'dimensions', lambda d: _check_truth(d, 'key'))

  if req.priority < 0 or req.priority > 255:
    _enter_err('priority', 'must be in [0, 255]')

  if req.HasField('notify'):  # pragma: no branch
    with _enter('notify'):
      _check_truth(req.notify, 'pubsub_topic')
      if len(req.notify.user_data) > PUBSUB_USER_DATA_MAX_LENGTH:
        _enter_err(
            'user_data', 'must be <= %d bytes', PUBSUB_USER_DATA_MAX_LENGTH
        )


def validate_update_build_request(req):
  """Validates rpc_pb2.UpdateBuildRequest."""
  if not req.HasField('build'):
    _enter_err('build', 'required')

  with _enter('update_mask'):
    if req.update_mask.paths != ['build.steps']:
      _err('update only supports build.steps path currently')

  with _enter('build'):
    step_names = set()
    _check_repeated(
        req.build, 'steps', lambda step: validate_step(step, step_names)
    )

    validate_statuses(req.build)


def validate_step(step, names):
  """Validates a step within a build; checks uniqueness against names param.
  """
  _check_truth(step, 'name')
  if step.name in names:
    _enter_err('name', 'duplicate: %r', step.name)
  names.add(step.name)

  if (step.status not in common_pb2.Status.values() or
      step.status == common_pb2.STATUS_UNSPECIFIED):
    _err('must have buildbucket.v2.Status that is not STATUS_UNSPECIFIED')

  if step.status in [common_pb2.STARTED, common_pb2.SUCCESS, common_pb2.FAILURE
                    ] and not step.HasField('start_time'):
    _enter_err('start_time', 'required')
  elif step.status < common_pb2.STARTED and step.HasField('start_time'):
    _enter_err(
        'start_time', 'invalid for status %s',
        common_pb2.Status.Name(step.status)
    )

  if bool(step.status & common_pb2.ENDED_MASK) ^ step.HasField('end_time'):
    _err('must have both or neither end_time and a terminal status')

  if (step.HasField('end_time') and
      step.start_time.ToDatetime() > step.end_time.ToDatetime()):
    _err('start_time after end_time')

  log_names = set()
  _check_repeated(step, 'logs', lambda log: validate_log(log, log_names))


class StepNode(object):
  """Stores step_pb2.Step along with children nodes mapping name->StepNode.

  Example:
  Given steps with names:
    a
    a|b
    a|b|c
    a|b|d
    a|e
  the corresponding StepNodes look roughly (mod actual step content) like:
    a: StepNode("a", children={
        "b": StepNode("b", children={
            "c": StepNode("a|b|c", children={}),
            "d": StepNode("a|b|d", children={})}),
        "e": StepNode("a|e", children={}),
    })
  """

  def __init__(self, step):
    self.step = step
    self.children = collections.OrderedDict()

  @property
  def children_list(self):
    return self.children.values()

  def __str__(self):  # pragma: no cover
    return 'Step("%s", %s, children: %s)' % (
        self.step.name, common_pb2.Status.Name(self.step.status),
        str({tok: str(self.children[tok]) for tok in self.children})
    )


class BuildNode(object):
  """Stores build_pb2.Build with steps as StepNodes."""

  def __init__(self, build):
    self.build = build
    self.step_nodes = collections.OrderedDict()

  @property
  def steps_list(self):
    return self.step_nodes.values()

  def __str__(self):  # pragma: no cover
    return str({tok: str(self.step_nodes[tok]) for tok in self.step_nodes})


def validate_statuses(build):
  """Validates build's step statuses by generating and checking each subtree."""
  build_node = BuildNode(build)

  # Generate StepNode tree for each step in build.
  for step in build.steps:
    name_path = step.name.split('|')
    depth = len(name_path)

    # Check if we're a top-level parent. (name_path must have at least one token
    # due to earlier truish check of names.) If we are, define the node, else
    # that node should already have been defined.
    if depth == 1:
      build_node.step_nodes[name_path[0]] = StepNode(step)
      continue

    if name_path[0] not in build_node.step_nodes:
      _err('missing all steps up to %s', step.name)

    # Walk the path formed by the tokens in step.name. Each intermediate node
    # should already have been defined.
    step_node = build_node.step_nodes[name_path[0]]
    for i, tok in enumerate(name_path[1:-1]):
      if tok not in step_node.children:
        _err(
            'missing intermediate steps between %s and %s', step_node.step.name,
            step.name
        )

      step_node = step_node.children[tok]

    # At the end of the path, define the node.
    step_node.children[name_path[-1]] = StepNode(step)

  _check_repeated(build_node, 'steps_list', validate_steps_tree)


def _check_status_consistency(parent, child):
  """Returns whether the given statuses are consistent."""
  statuses = [
      common_pb2.SUCCESS,  # best
      common_pb2.FAILURE,
      common_pb2.INFRA_FAILURE,
      common_pb2.CANCELED,  # worst
  ]
  p, c = parent.status, child.status

  if p == common_pb2.SCHEDULED:
    _enter_err('status', 'inconsistent with having children')

  if not bool(c & common_pb2.ENDED_MASK) and p != common_pb2.STARTED:
    _enter_err(
        'status', 'must be STARTED with non-terminal child %s (%s)', child.name,
        common_pb2.Status.Name(c)
    )

  if p in statuses and c in statuses and statuses.index(p) < statuses.index(c):
    _enter_err(
        'status', '%s "better" than child step %s\'s status %s',
        common_pb2.Status.Name(p), child.name, common_pb2.Status.Name(c)
    )


def _check_timing_consistency(parent, child):
  """Returns whether the relative start and end times are consistent."""

  child_start = child.start_time.ToDatetime(
  ) if child.HasField('start_time') else None
  child_end = child.end_time.ToDatetime(
  ) if child.HasField('end_time') else None

  if parent.HasField('start_time'):
    parent_start = parent.start_time.ToDatetime()
    with _enter('start_time'):
      if child_start and parent_start > child_start:
        _err('cannot follow child %s\'s start time', child.name)
      if child_end and parent_start > child_end:
        _err('cannot follow child %s\'s end time', child.name)

  if parent.HasField('end_time'):
    parent_end = parent.end_time.ToDatetime()
    with _enter('end_time'):
      if child_start and parent_end < child_start:
        _err('cannot precede child %s\'s start time', child.name)
      if child_end and parent_end < child_end:
        _err('cannot precede child %s\'s end time', child.name)


def validate_steps_tree(step_node):
  """Validates relative fields of parent and child nodes in the step tree."""
  step = step_node.step
  for child_node in step_node.children_list:
    child = child_node.step
    _check_status_consistency(step, child)
    _check_timing_consistency(step, child)

  if step_node.children_list:
    _check_repeated(step_node, 'children_list', validate_steps_tree)


def validate_log(log, names):
  """Validates a log within a build step; checks uniqueness against names param.
  """
  _check_truth(log, 'name', 'url', 'view_url')

  if log.name in names:
    _enter_err('name', 'duplicate: %r', log.name)
  names.add(log.name)


def validate_build_predicate(predicate):
  """Validates rpc_pb2.BuildPredicate."""
  if predicate.HasField('builder'):
    with _enter('builder'):
      _check_truth(predicate.builder, 'project')
      if predicate.builder.builder and not predicate.builder.bucket:
        _enter_err('bucket', 'required by .builder field')

  _check_repeated(predicate, 'gerrit_changes', validate_gerrit_change)

  if predicate.HasField('output_gitiles_commit'):
    with _enter('output_gitiles_commit'):
      _validate_predicate_output_gitiles_commit(predicate.output_gitiles_commit)

  if predicate.HasField('create_time') and predicate.HasField('build'):
    _err('create_time and build are mutually exclusive')

  with _enter('tags'):
    validate_tags(predicate.tags, 'search')


# List of supported BuildPredicate.output_gitiles_commit field sets.
# It is more restrictied than the generic validate_gitiles_commit because the
# field sets by which builds are indexed are more restricted.
SUPPORTED_PREDICATE_OUTPUT_GITILES_COMMIT_FIELD_SET = {
    tuple(sorted(s)) for s in [
        ('host', 'project', 'id'),
        ('host', 'project', 'ref'),
        ('host', 'project', 'ref', 'position'),
    ]
}


def _validate_predicate_output_gitiles_commit(commit):
  """Validates BuildsPredicate.output_gitiles_commit.

  From rpc_pb2.SearchBuildsRequest.output_gitiles_commit comment:
    One of the following subfield sets must specified:
    - host, project, id
    - host, project, ref
    - host, project, ref, position
  """
  field_set = tuple(sorted(f.name for f, _ in commit.ListFields()))
  if field_set not in SUPPORTED_PREDICATE_OUTPUT_GITILES_COMMIT_FIELD_SET:
    _err(
        'unsupported set of fields %r. Supported field sets: %r', field_set,
        SUPPORTED_PREDICATE_OUTPUT_GITILES_COMMIT_FIELD_SET
    )
  validate_gitiles_commit(commit)


################################################################################
# Internals.


def _struct_has_path(struct, path):
  """Returns True if struct has a value at field path."""
  for p in path:
    f = struct.fields.get(p)
    if f is None:
      return False
    struct = f.struct_value
  return True


def _validate_hex_sha1(sha1):
  pattern = r'[a-z0-9]{40}'
  if not re.match(pattern, sha1):
    _err('does not match r"%s"', pattern)


def _validate_paged_request(req):
  """Validates req.page_size."""
  if req.page_size < 0:
    _enter_err('page_size', 'must be not be negative')


def _check_truth(msg, *field_names):
  """Validates that the field values are truish."""
  for f in field_names:
    if not getattr(msg, f):
      _enter_err(f, 'required')


def _check_repeated(msg, field_name, validator):
  """Validates each element of a repeated field."""
  for i, c in enumerate(getattr(msg, field_name)):
    with _enter('%s[%d]' % (field_name, i)):
      validator(c)


@contextlib.contextmanager
def _enter(name):
  _field_stack().append(name)
  try:
    yield
  finally:
    _field_stack().pop()


def _err(fmt, *args):
  field_path = '.'.join(_field_stack())
  raise Error('%s: %s' % (field_path, fmt % args))


def _enter_err(name, fmt, *args):
  with _enter(name):
    _err(fmt, *args)


def _field_stack():
  if not hasattr(_CONTEXT, 'field_stack'):  # pragma: no cover
    _CONTEXT.field_stack = []
  return _CONTEXT.field_stack


# Validation context of the current thread.
_CONTEXT = threading.local()
