# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""
Promote the fleet Device Manager to canary/prod.

The recipe parse the channel.json to update the canary/prod docker image to the
same version w/ the staging.
"""

from PB.go.chromium.org.luci.buildbucket.proto import common as common_pb
from PB.recipe_engine import result as result_pb2
from recipe_engine import post_process
from RECIPE_MODULES.infra.fleet import fleet_promoter

DEPS = [
    "depot_tools/bot_update",
    "depot_tools/gclient",
    "depot_tools/git",
    "depot_tools/git_cl",
    "recipe_engine/cipd",
    "recipe_engine/context",
    "recipe_engine/file",
    "recipe_engine/json",
    "recipe_engine/path",
    "recipe_engine/step",
    "recipe_engine/url",
    "fleet",
]


class DeviceManagerPromoter(fleet_promoter.FleetPromoter):

  @classmethod
  def get_image_name(cls, service: str = None) -> str:
    return "gcr.io/chops-public-images-prod/device-manager/{}".format(service)

  @classmethod
  def get_channels_path(cls, service: str = None) -> str:
    return "projects/device-manager/{}/channels.json".format(service)

  @classmethod
  def get_chromium_link(cls, *args) -> str:
    link_template = "https://chromium.googlesource.com/infra/infra/+log/{}..{}/go/src/infra/device_manager"
    return link_template.format(*args)


def RunSteps(api):
  api.gclient.set_config("infradata_cloud_run")
  update_result = api.bot_update.ensure_checkout()
  source_dir = update_result.source_root.path

  packages_dir = api.path.cleanup_dir / "packages"
  ensure_file = api.cipd.EnsureFile()
  ensure_file.add_package("infra/tools/luci/lucicfg/${platform}", "latest")
  api.cipd.ensure(packages_dir, ensure_file)

  with api.context(cwd=source_dir):
    with api.step.nest("create local branch"):
      api.git("branch", "-D", "fleet_device_manager_promoter", ok_ret=(0, 1))
      api.git("checkout", "-t", "origin/main", "-b",
              "fleet_device_manager_promoter")

    with api.step.nest("check/update channels json"):
      device_lease_versions = DeviceManagerPromoter.try_update_service(
          api, "device-lease-service")
      notifier_versions = DeviceManagerPromoter.try_update_service(
          api, "notifier-service")
      if device_lease_versions is None and notifier_versions is None:
        api.step("Skip the push due to no changes", cmd=None)
        return result_pb2.RawResult(
            status=common_pb.SUCCESS,
            summary_markdown="push skipped due to no changes",
        )

    api.step("generate files", cmd=["lucicfg", "generate", "main.star"])

    with api.step.nest("upload CL") as upload_step:
      # The git repo is not cloned directly. Instead, it's initialized as an
      # empty repo and then fetch from the origin, which results in different
      # remote fetch URL (a local directory) and push URL (the URL of the repo)
      # and cause uploading issue. To fix this, we need to reset the fetch URL
      # with the push URL.
      repo_url = api.git.config_get("remote.origin.pushurl")
      # The git command used by recipe doesn't support `git config set`
      api.git("remote", "set-url", "origin", repo_url.decode("utf-8"))

      api.git("add", ".")
      desc = ["device-manager: push to prod", ""]
      desc.append(
          DeviceManagerPromoter.gen_cl_description(api, "device-lease-service",
                                                   device_lease_versions))
      desc.append("")
      desc.append(
          DeviceManagerPromoter.gen_cl_description(api, "notifier-service",
                                                   notifier_versions))
      api.git("commit", "-m", "\n".join(desc))
      api.git_cl.upload(
          "\n".join(desc),
          name="git cl upload",
          upload_args=[
              "--force",
              "--bypass-hooks",
              "--use-commit-queue",
              "--set-bot-commit",
          ],
      )
      # Put a link to the uploaded CL.
      step = api.git_cl(
          "issue",
          ["--json", api.json.output()],
          name="git cl issue",
          step_test_data=lambda: api.json.test_api.output({
              "issue": 123456789,
              "issue_url": "https://chromium-review.googlesource.com/c/1234567",
          }),
      )
      out = step.json.output
      step.presentation.links["Issue %s" % out["issue"]] = out["issue_url"]
      upload_step.links["Issue {}".format(out["issue"])] = out["issue_url"]

    api.step.empty("device manager push to prod: done")
    return result_pb2.RawResult(
        status=common_pb.SUCCESS,
        # summary_markdown has a 4000 bytes limit.
        summary_markdown="\n".join(desc)[:4000],
    )


def GenTests(api):
  yield api.test(
      "basic",
      api.post_process(post_process.DropExpectation),
  )

  yield api.test(
      "wrong channels.json format",
      api.override_step_data(
          "check/update channels json.read channels json for service"
          " device-lease-service",
          api.file.read_json({}),
      ),
      api.expect_status("FAILURE"),
  )

  yield api.test(
      "no update",
      api.override_step_data(
          "check/update channels json.read channels json for service"
          " device-lease-service",
          api.file.read_json(
              DeviceManagerPromoter.gen_channels_json("device-lease-service")),
      ),
      api.override_step_data(
          "check/update channels json.read channels json for service"
          " notifier-service",
          api.file.read_json(
              DeviceManagerPromoter.gen_channels_json("notifier-service")),
      ),
      api.post_process(post_process.SummaryMarkdown,
                       "push skipped due to no changes"),
      api.expect_status("SUCCESS"),
      api.post_process(post_process.DropExpectation),
  )
