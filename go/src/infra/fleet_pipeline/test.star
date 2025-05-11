#!/usr/bin/env lucicfg
load("/pipeline.star", "driver", "pipeline", "source", "transformer", "trigger")

lucicfg.config(
    config_dir = "./generated",
)

pipeline.new(
    name = "demo",
    owners = ["peep-fleet-infra-sw@google.com"],
    description = "A demo pipeline keep Chrome Swarming bot state sync w/ UFS",
    trigger = trigger.cron("*/30 * * * *"),
    definition = pipeline.definition(
        source.fetch(
            source.swarming(
                "chromium-swarm.appspot.com",
            ),
            select = ["BotId"],
            where = source.dimensions(
                pool = "chromium.tests.gpu",
                quarantined = "TRUE",
                gce = "0",
                isDead = "FALSE",
            ),
        ),
        transformers = [
            transformer.join(
                how = "LEFT_EXCLUSIVE",
                right = source.ufs(
                    prod = True,
                    namespace = "browser",
                    ufs_resource = "machinelse",
                    fields = ["Name"],
                ),
                left_key = "BotId",
                right_key = "Name",
            ),
        ],
        drivers = [
            driver.file(
                "gs://fleet-pipeline/demo-pipeline/browser-UFS-mismatch.csv",
            ),
        ],
    ),
)
# pipeline.new(
#     name = "demo",
#     owners = ["peep-fleet-infra-sw@google.com"],
#     description = "A demo pipeline keep Chrome Swarming bot state sync w/ UFS",
#     trigger = trigger.cron("* * * * *"),
#     definition = pipeline.definition(
#         source.fetch(
#             source.swarming(
#                 "chromium-swarm.appspot.com",
#             ),
#             select = ["BotId"],
#             where = source.dimensions(
#                 pool = "chromium.tests.gpu",
#                 quarantined = "TRUE",
#                 gce = "0",
#             ),
#         ),
#         transformers = [
#             transformer.join(
#                 type_ = "CROSS",
#                 right = source.fetchfile(
#                     content = "dut_state\nneeds_repair",
#                     content_type = "text/csv",
#                 ),
#             ),
#         ],
#         drivers = [
#             driver.ufs(
#                 prod = True,
#                 namespace = "browser",
#                 ufs_resource = "machinelse",
#                 resource_key = "BotId",
#                 attribute_map = {"state": "dut_state"},
#             ),
#         ],
#     ),
# )

# pipeline.new(
#     name = "swarming-bot-pipeline",
#     owners = ["swarming-admin@example.com"],
#     description = "A pipeline to extract bot data from Swarming and store it in UFS.",
#     trigger = trigger.cron("*/2 * * * *"),
#     definition = pipeline.definition(
#         source.fetch(
#             source.swarming("chromium-swarm.appspot.com"),
#             select = ["BotId"],
#             where = source.dimensions(
#                 pool = "chromium.tests.gpu",
#                 os = "Linux",
#                 cpu = "x86-64",
#                 quarantined = "TRUE",
#                 gce = "0",
#             ),
#         ),
#         transformers = [
#             transformer.join(
#                 type_ = "CROSS",
#                 right = source.fetchfile(
#                     content = "dut_state\nneed_manual_repair",
#                     content_type = "text/csv",
#                 ),
#             ),
#         ],
#         drivers = [
#             driver.ufs(
#                 prod = False,
#                 namespace = "browser",
#                 ufs_resource = "machinelse",
#                 resource_key = "BotId",
#                 attribute_map = {"state": "dut_state"},
#             ),
#         ],
#     ),
# )
