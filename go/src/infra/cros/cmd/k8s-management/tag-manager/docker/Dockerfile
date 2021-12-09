# Copyright 2021 The LUCI Authors. All rights reserved.
# Use of this source code is governed under the Apache License, Version 2.0
# that can be found in the LICENSE file.

# We depend on gcloud CLI to auth on GKE.
FROM google/cloud-sdk:slim

WORKDIR /
USER root

# The binary is built on the host. Copy it into the image.
COPY tag-manager .
ENTRYPOINT ["./tag-manager"]
