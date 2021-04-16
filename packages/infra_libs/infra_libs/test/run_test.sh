testcase=$1
infra="$HOME/chrome_infra_internal/infra"

echo "running test in Python2"
export PYTHONPATH=${infra}/packages/infra_libs/infra_libs/test/../..:${infra}/appengine/third_party/oauth2client/:${infra}/luci/client/third_party:${infra}/luci/client/third_party/httplib2/python2
echo $PYTHONPATH
vpython -vpython-spec ./.vpython -m unittest $testcase

echo "running test in Python3"
export PYTHONPATH=${infra}/packages/infra_libs/infra_libs/test/../..:${infra}/appengine/third_party/oauth2client/:${infra}/luci/client/third_party:${infra}/luci/client/third_party/httplib2/python3
vpython3 -vpython-spec ./.vpython3 -m unittest $testcase
