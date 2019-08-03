# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from collections import namedtuple
from recipe_engine import recipe_api

from PB.recipes.infra import images_builder as images_builder_pb

DEPS = [
    'recipe_engine/buildbucket',
    'recipe_engine/commit_position',
    'recipe_engine/file',
    'recipe_engine/json',
    'recipe_engine/path',
    'recipe_engine/properties',
    'recipe_engine/step',
    'recipe_engine/time',

    'depot_tools/gerrit',

    'cloudbuildhelper',
    'infra_checkout',
]


PROPERTIES = images_builder_pb.Inputs


# Metadata is returned by _checkout_* and applied to built images.
Metadata = namedtuple('Metadata', [
    'canonical_tag',  # str or None
    'labels',         # {str: str}
    'tags',           # [str]
])


def RunSteps(api, properties):
  try:
    _validate_props(properties)
  except ValueError as exc:
    raise recipe_api.InfraFailure('Bad input properties: %s' % exc)

  # Checkout either the committed code or a pending CL, depending on the mode.
  # This also calculates metadata (labels, tags) to apply to images built from
  # this code.
  if properties.mode == 'ci':
    co, meta = _checkout_ci(api, properties.project)
  elif properties.mode == 'cl':
    co, meta = _checkout_cl(api, properties.project, properties.patch_root)
  else:
    raise recipe_api.InfraFailure('%s is not implemented ywt' % properties.mode)
  co.gclient_runhooks()

  # Discover what *.yaml manifests (full paths to them) we need to build.
  manifests = _discover_manifests(api, co.path, properties.manifests)
  if not manifests:  # pragma: no cover
    raise recipe_api.InfraFailure('Found no manifests to build')

  with co.go_env():
    # Use 'cloudbuildhelper' that comes with the infra checkout (it's in PATH),
    # to make sure builders use same version as developers.
    api.cloudbuildhelper.command = 'cloudbuildhelper'

    # Build, tag and upload corresponding images.
    fails = []
    for m in manifests:
      # TODO(vadimsh): Run this in parallel when it's possible.
      try:
        api.cloudbuildhelper.build(
            manifest=m,
            canonical_tag=meta.canonical_tag,
            build_id=api.buildbucket.build_url(),
            infra=properties.infra,
            labels=meta.labels,
            tags=meta.tags,
        )
      except api.step.StepFailure:
        fails.append(api.path.basename(m))

  if fails:
    raise recipe_api.StepFailure('Failed to build: %s' % ', '.join(fails))


def _validate_props(p):  # pragma: no cover
  if p.mode not in ('ci', 'ts', 'cl'):
    raise ValueError('unknown mode %r' % p.mode)
  if p.project not in ('infra', 'infra_internal'):
    raise ValueError('unsupported project %r' % p.project)
  if not p.infra:
    raise ValueError('infra property is required')
  if p.mode == 'cl' and not p.patch_root:
    raise ValueError('patch_root property is required in cl mode')
  if p.mode != 'cl' and p.patch_root:
    raise ValueError('patch_root must not be used in %r mode' % p.mode)
  if not p.manifests:
    raise ValueError('manifests is required')


def _checkout_ci(api, project):
  """Checks out some committed revision (based on Buildbucket properties).

  Args:
    api: recipes API.
    project: either 'infra' or 'infra_internal'.

  Returns:
    (infra_checkout.Checkout, Metadata).
  """
  assert project in ('infra', 'infra_internal')
  co = api.infra_checkout.checkout(
      gclient_config_name=project,
      internal=(project == 'infra_internal'))

  repo_url = {
    'infra': 'https://chromium.googlesource.com/infra/infra',
    'infra_internal':
        'https://chrome-internal.googlesource.com/infra/infra_internal',
  }[project]

  rev = co.bot_update_step.presentation.properties['got_revision']
  cp = co.bot_update_step.presentation.properties['got_revision_cp']

  return co, Metadata(
      canonical_tag='ci-%s-%d-%s' % (
          _date(api),
          api.commit_position.parse(cp)[1],
          rev[:7],
      ),
      labels={
          'org.opencontainers.image.source': repo_url,
          'org.opencontainers.image.revision': rev,
      },
      tags=['latest'])


def _checkout_cl(api, project, patch_root):
  """Checks out some pending CL (based on Buildbucket properties).

  Args:
    api: recipes API.
    project: either 'infra' or 'infra_internal'.
    patch_root: a path within gclient solution to apply the CL to.

  Returns:
    (infra_checkout.Checkout, Metadata).
  """
  assert project in ('infra', 'infra_internal')

  co = api.infra_checkout.checkout(
      gclient_config_name=project,
      patch_root=patch_root,
      internal=(project == 'infra_internal'))
  co.commit_change()

  # Grab information about this CL (in particular who wrote it).
  cl = api.buildbucket.build.input.gerrit_changes[0]
  repo_url = 'https://%s/%s' % (cl.host, cl.project)
  rev_info = api.gerrit.get_revision_info(repo_url, cl.change, cl.patchset)
  author = rev_info['commit']['author']['email']

  # TODO(vadimsh): Examine footers in rev_info['commit']['message'] to detect
  # what images to build and what trial deployments to kick off.

  return co, Metadata(
      canonical_tag=None,
      labels={
          'org.chromium.build.cl.repo': repo_url,
          'org.chromium.build.cl.ref': rev_info['commit']['ref'],
      },
      tags=[
          # An "immutable" tag that identifies how the image was built.
          'cl-%s-%d-%d-%s' % (
              _date(api),
              cl.change,
              cl.patchset,
              author.split('@')[0],
          ),
          # A movable tag for "a latest image produced from this CL". It is
          # intentionally simple, so that developers can "guess" it just knowing
          # the CL number.
          'cl-%d' % cl.change,
      ])


def _date(api):
  """Returns UTC YYYY.MM.DD to use in tags."""
  return api.time.utcnow().strftime('%Y.%m.%d')


def _discover_manifests(api, root, dirs):
  """Returns a list with paths to all manifests we need to build.

  Args:
    api: recipes API.
    root: gclient solution root.
    dirs: list of path relative to the solution root to scan.

  Returns:
    [Path].
  """
  paths = []
  for d in dirs:
    found = api.file.listdir('list %s' % d, root.join(d), ['target.yaml'])
    paths.extend(found)
  return found


def GenTests(api):
  def try_props(project, cl, patch_set):
    return (
        api.buildbucket.try_build(
            project=project,
            change_number=cl,
            patch_set=patch_set) +
        api.override_step_data(
            'gerrit changes',
            api.json.output([{
                'project': project,
                '_number': cl,
                'revisions': {
                    '184ebe53805e102605d11f6b143486d15c23a09c': {
                        '_number': patch_set,
                        'commit': {
                            'message': 'Commit message',
                            'ref': 'refs/changes/../../..',
                            'author': {'email': 'author@example.com'},
                        },
                    },
                },
            }]),
        )
    )


  yield (
      api.test('try-infra') +
      api.properties(
          mode='cl',
          project='infra',
          infra='dev',
          patch_root='infra',
          manifests=['infra/build/images/deterministic'],
      ) +
      try_props('infra/infra', 123456, 7)
  )

  yield (
      api.test('try-luci-go') +
      api.properties(
          mode='cl',
          project='infra',
          infra='dev',
          patch_root='infra/go/src/go.chromium.org/luci',
          manifests=['infra/build/images/deterministic'],
      ) +
      try_props('infra/luci/luci-go', 123456, 7)
  )

  yield (
      api.test('try-infra-internal') +
      api.properties(
          mode='cl',
          project='infra_internal',
          infra='dev',
          patch_root='infra_internal',
          manifests=['infra_internal/build/images/deterministic'],
      ) +
      try_props('infra/infra_internal', 123456, 7)
  )

  yield (
      api.test('ci-infra') +
      api.properties(
          mode='ci',
          project='infra',
          infra='prod',
          manifests=['infra/build/images/deterministic'],
      )
  )

  yield (
      api.test('ci-infra-internal') +
      api.properties(
          mode='ci',
          project='infra_internal',
          infra='prod',
          manifests=['infra_internal/build/images/deterministic'],
      )
  )

  # TODO(vadimsh): Not implemented yet.
  yield (
      api.test('ts-infra') +
      api.properties(
          mode='ts',
          project='infra',
          infra='prod',
          manifests=['infra/build/images/deterministic'],
      )
  )

  yield (
      api.test('build-failure') +
      api.properties(
          mode='ci',
          project='infra',
          infra='prod',
          manifests=['infra/build/images/deterministic'],
      ) +
      api.step_data(
          'cloudbuildhelper build target',
          api.cloudbuildhelper.error_output('Boom'),
          retcode=1)
  )

  yield (
      api.test('bad-props') +
      api.properties(mode='unsupported')
  )
