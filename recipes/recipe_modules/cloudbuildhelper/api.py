# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from collections import namedtuple
from hashlib import sha256

from recipe_engine import recipe_api


class CloudBuildHelperApi(recipe_api.RecipeApi):
  """API for calling 'cloudbuildhelper' tool."""

  # Reference to a docker image uploaded to a registry.
  Image = namedtuple('Image', [
      'image',   # <registry>/<name>
      'digest',  # sha256:...
      'tag',     # its canonical tag, if any
  ])

  # Used in place of Image to indicate that the image builds successfully, but
  # it wasn't uploaded anywhere.
  #
  # This happens if the target manifest doesn't specify a registry to upload
  # the image too. This is rare.
  NotUploadImage = Image(None, None, None)

  def __init__(self, **kwargs):
    super(CloudBuildHelperApi, self).__init__(**kwargs)
    self._cbh_bin = None

  @property
  def command(self):
    """Path to the 'cloudbuildhelper' binary to use.

    If unset on first access, will bootstrap the binary from CIPD. Otherwise
    will return whatever was set previously (useful if 'cloudbuildhelper' is
    part of the checkout already).
    """
    if self._cbh_bin is None:
      cbh_dir = self.m.path['start_dir'].join('cbh')
      self.m.cipd.ensure(cbh_dir, {
          'infra/tools/cloudbuildhelper/${platform}': 'latest',
      })
      self._cbh_bin = cbh_dir.join('cloudbuildhelper')
    return self._cbh_bin

  @command.setter
  def command(self, val):
    """Can be used to tell the module to use an existing binary."""
    self._cbh_bin = val

  def build(self,
            manifest,
            canonical_tag=None,
            build_id=None,
            infra=None,
            labels=None,
            tags=None,
            step_test_image=None):
    """Calls `cloudbuildhelper build <manifest>` interpreting the result.

    Args:
      manifest (str): path to YAML file with definition of what to build.
      canonical_tag (str): tag to push the image to if we built a new image.
      build_id (str): identifier of the CI build to put into metadata.
      infra (str): what section to pick from 'infra' field in the YAML.
      labels ({str: str}): labels to attach to the docker image.
      tags ([str]): tags to unconditionally push the image to.
      step_test_image (Image): image to produce in training mode.

    Returns:
      Image ready for use or None if the YAML doesn't specify a registry.

    Raises:
      StepFailure on failures.
    """
    name, _ = self.m.path.splitext(self.m.path.basename(manifest))

    cmd = [self.command, 'build', manifest]
    if canonical_tag:
      cmd += ['-canonical-tag', canonical_tag]
    if build_id:
      cmd += ['-build-id', build_id]
    if infra:
      cmd += ['-infra', infra]
    for k in sorted(labels or {}):
      cmd += ['-label', '%s=%s' % (k, labels[k])]
    for t in sorted(tags or []):
      cmd += ['-tag', t]
    cmd += ['-json-output', self.m.json.output()]

    # Expected JSON output (may be produced even on failures).
    #
    # {
    #   "error": "...",  # error message on errors
    #   "image": {
    #     "image": "registry/name",
    #     "digest": "sha256:...",
    #     "tag": "its-canonical-tag",
    #   },
    #   "view_image_url": "https://...",  # for humans
    #   "view_build_url": "https://...",  # for humans
    # }
    try:
      res = self.m.step(
          name='cloudbuildhelper build %s' % name,
          cmd=cmd,
          step_test_data=lambda: self.m.json.test_api.output(
              self._step_test_json(step_test_image, name, canonical_tag)
          ),
      )
      if not res.json.output:  # pragma: no cover
        raise recipe_api.InfraFailure(
            'Call succeeded, but didn\'t produce -json-output')
      img = res.json.output.get('image')
      if not img:
        return self.NotUploadImage
      return self.Image(
          image=img['image'],
          digest=img['digest'],
          tag=img.get('tag'),
      )
    finally:
      self._make_step_pretty(self.m.step.active_result)

  @staticmethod
  def _make_step_pretty(r):
    js = r.json.output
    if not js or not isinstance(js, dict):  # pragma: no cover
      return

    if js.get('view_image_url'):
      r.presentation.links['image'] = js['view_image_url']
    if js.get('view_build_url'):
      r.presentation.links['build'] = js['view_build_url']

    if js.get('error'):
      r.presentation.step_text += 'ERROR: %s' % js['error']
    elif js.get('image'):
      img = js['image']
      if img.get('tag'):
        ref = '%s:%s' % (img['image'], img['tag'])
      else:
        ref = '%s@%s' % (img['image'], img['digest'])
      r.presentation.step_text += '\n'.join([
          'Image: %s' % ref,
          'Digest: %s' % img['digest'],
      ])
    else:
      r.presentation.step_text += 'Image builds successfully'

  @staticmethod
  def _step_test_json(img, target, canonical_tag):
    if not img:
      img = CloudBuildHelperApi.Image(
          image='example.com/fake-registry/%s' % target,
          digest='sha256:'+sha256(target).hexdigest()[:16]+'...',
          tag=canonical_tag,
      )
    assert isinstance(img, CloudBuildHelperApi.Image), img

    out = {'view_build_url': 'https://example.com/build/%s' % target}
    if img.image:
      out['image'] = {'image': img.image, 'digest': img.digest, 'tag': img.tag}
      out['view_image_url'] = 'https://example.com/image/%s' % target

    return out
