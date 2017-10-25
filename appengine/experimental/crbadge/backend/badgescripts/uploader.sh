#!/bin/bash
DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
export PYTHONPATH=$PYTHONPATH:$DIR/../../third_party
python $1
TMP_DIR=~/.crbadgepw
if [ -d ${TMP_DIR} ]; then
  mkdir ${TMP_DIR}
fi
#python $DIR/../../testdata/upload.py -p `${TMP_DIR}` -u https://crbadge.appspot.com/system/update >(python $@)
