# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Lib for fleet services promotion."""

from abc import ABC, abstractmethod


class FleetPromoter(ABC):

  @classmethod
  @abstractmethod
  def get_image_name(cls, service: str = None) -> str:
    """Get image name.

    Like gcr.io/chops-public-images-prod/fleetconsole.
    """
    pass

  @classmethod
  @abstractmethod
  def get_channels_path(cls, service: str = None) -> str:
    """Get path to channels.json file.

    Like projects/fleet-console/channels.json
    """
    pass

  @classmethod
  def container_tag_to_git_version(cls, tag: str) -> str:
    """Parse the container tag and extract the part of git version.

    The container tag is like ci-2024.12.05-70377-332cc31, where the last part
    is
    the git version.
    """
    return tag.split("-")[-1]

  @classmethod
  def gen_channels_json(cls,
                        service: str = None,
                        staging="v1",
                        canary="v1",
                        stable="v1") -> dict:
    """Get structure of the channels.json file."""
    return {
        "images": {
            cls.get_image_name(service): {
                "canary": canary,
                "stable": stable,
                "staging": staging,
            }
        }
    }

  @classmethod
  def try_update_service(cls, api, service: str) -> dict:
    channels_json = cls.get_channels_path(service)
    image_name = cls.get_image_name(service)

    channels = api.file.read_json(
        "read channels json for service {}".format(service),
        api.context.cwd / channels_json,
        test_data=cls.gen_channels_json(service, canary="v2", stable="v3"),
    )
    versions = channels.get("images", {}).get(image_name, {})
    staging_ver = versions.get("staging")
    canary_ver = versions.get("canary")
    stable_ver = versions.get("stable")
    if staging_ver is None or canary_ver is None or stable_ver is None:
      raise api.step.StepFailure(
          "wrong channels.json format of service {}: {}".format(
              service,
              channels,
          ))

    if stable_ver == canary_ver and canary_ver == staging_ver:
      api.step.empty("all versions are the same for service {}".format(service))
      return None

    # Currently push canary and stable to the same version.
    origin_versions = channels["images"][image_name].copy()
    channels["images"][image_name].update({
        "canary": staging_ver,
        "stable": staging_ver
    })
    content = api.json.dumps(channels, indent=2) + "\n"
    api.file.write_text(
        "update channles json for service {}".format(service),
        api.context.cwd / channels_json,
        content,
    )
    return origin_versions

  @classmethod
  @abstractmethod
  def get_chromium_link(cls, *args) -> str:
    """Get link with for diff between versions.

    Like
    https://chromium.googlesource.com/infra/infra/+log/49313d9..d245015/go/src/infra/fleetconsole
    """
    pass

  @classmethod
  def gen_cl_description(cls, api, service_name: str,
                         original_version: dict) -> str:
    """Generate the CL description and the gitiles link for the changes."""
    tot = cls.container_tag_to_git_version(original_version["staging"])
    stable_base = cls.container_tag_to_git_version(original_version["stable"])

    link = cls.get_chromium_link(stable_base, tot)
    desc = [service_name, link]
    v = api.url.get_json(
        link + "?format=json",
        log=True,
        strip_prefix=api.url.GERRIT_JSON_PREFIX,
        default_test_data={
            "log": [{
                "commit": "aaabbbccc",
                "message": "title\n\ndetails",
                "author": {
                    "name": "AUTHOR"
                },
                "committer": {
                    "time": "2024-01-01"
                },
            }]
        },
    )

    for cl in v.output["log"]:
      desc.append("{}: '{}' by {}@{}".format(
          cl["commit"][:7],
          cl["message"].split("\n")[0],
          cl["author"]["name"],
          cl["committer"]["time"],
      ))
    return "\n".join(desc)
