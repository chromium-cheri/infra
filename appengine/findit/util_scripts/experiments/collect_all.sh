#!/bin/bash
for filename in ./experiment*.json; do
  python collect_result.py $filename
done
