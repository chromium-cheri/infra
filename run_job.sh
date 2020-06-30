#!/usr/bin/env bash

BUCKET="luci.infra.try"
CLID=$1
BUILDER="luci-py-try-${2:-xenial-64}"
echo $BUILDER
# win7-64
# win10-64
# mac10.13-64

led get-builder "$BUCKET:$BUILDER" > job.json
led edit-recipe-bundle < job.json > job+recipe.json
led edit-cr-cl https://chromium-review.googlesource.com/c/infra/infra/+/$CLID < job+recipe.json > job+recipie+cl.json
led launch < job+recipie+cl.json
