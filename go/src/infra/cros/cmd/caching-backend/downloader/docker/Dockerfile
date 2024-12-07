# Copyright 2022 The LUCI Authors. All rights reserved.
# Use of this source code is governed under the Apache License, Version 2.0
# that can be found in the LICENSE file.

# Have to use ubuntu base image because the downloader depends on some file
# system tools/utils not available from the go stdlib.
FROM docker.io/library/ubuntu:22.04

RUN apt-get update && apt-get install -y --no-install-recommends \
  e2fsprogs=1.46.5-2ubuntu1.2 \
  squashfs-tools=1:4.5-3build1 \
  erofs-utils=1.4-1 \
  && rm -rf /var/lib/apt/lists/*

# The binary is built on the host. Copy it into the image.
COPY downloader /app/

USER nobody
ENTRYPOINT ["/app/downloader"]
