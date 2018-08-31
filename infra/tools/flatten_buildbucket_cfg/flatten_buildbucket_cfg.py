from . import flatten_swarmingcfg
from . import multiline_proto
from . import project_config_pb2
from google.protobuf import text_format


def _normalize_acls(acls):
  """Normalizes a RepeatedCompositeContainer of Acl messages."""
  for a in acls:
    if a.identity and ':' not in a.identity:
      a.identity = 'user:%s' % a.identity
  sort_key = lambda a: (a.role, a.group, a.identity)
  acls.sort(key=sort_key)
  for i in xrange(len(acls) - 1, 0, -1):
    if sort_key(acls[i]) == sort_key(acls[i - 1]):
      del acls[i]


def flatten(orig):
  pbtext = multiline_proto.parse_multiline(orig)
  project_cfg = project_config_pb2.BuildbucketCfg()
  text_format.Merge(pbtext, project_cfg)
  acl_sets_by_name = {a.name: a for a in project_cfg.acl_sets}
  builder_mixins_by_name = {m.name: m for m in project_cfg.builder_mixins}
  for bucket_cfg in project_cfg.buckets:
    # Inline ACL sets.
    for name in bucket_cfg.acl_sets:
      acl_set = acl_sets_by_name.get(name)
      if not acl_set:
        raise ValueError(
            'referenced acl_set not found.\n'
            'Bucket: %r\n'
            'ACL set name: %r\n'
            'Project id: %r\n'
            'Config revision: %r', bucket_cfg.name, name, project_id, revision
        )
      bucket_cfg.acls.extend(acl_set.acls)
    del bucket_cfg.acl_sets[:]
    _normalize_acls(bucket_cfg.acls)
    if bucket_cfg.HasField('swarming'):
      # Pull builder defaults out and apply default pool.
      defaults = bucket_cfg.swarming.builder_defaults
      bucket_cfg.swarming.ClearField('builder_defaults')
      if not any(d.startswith('pool:') for d in defaults.dimensions):
        defaults.dimensions.append('pool:' + bucket_cfg.name)
      for b in bucket_cfg.swarming.builders:
        flatten_swarmingcfg.flatten_builder(b, defaults, builder_mixins_by_name)
      # Sort builders by name
      bucket_cfg.swarming.builders.sort(key=lambda x: x.name)
  # Sort top-level entries by name
  project_cfg.buckets.sort(key=lambda x: x.name)
  project_cfg.acl_sets.sort(key=lambda x: x.name)
  project_cfg.builder_mixins.sort(key=lambda x: x.name)
  return text_format.MessageToString(project_cfg, as_utf8=True)
