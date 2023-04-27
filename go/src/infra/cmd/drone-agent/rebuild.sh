# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
pod=skylab-drone-deployment-otel-test-7dc9c68f6b-t7fpl
export CGO_ENABLED=0
go build .
scp drone-agent kube10-e:ayatane/
ssh kube10-e kubectl cp ayatane/drone-agent skylab/$pod:/tmp -c drone
