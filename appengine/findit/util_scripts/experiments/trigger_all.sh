#!/bin/bash
export SWARMING_PY=~/infra/infra/luci/client/swarming.py
for filename in ./experiment*.json; do
  python trigger_tasks.py $filename
done
