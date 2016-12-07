# This should probably be done by build.py but I'm not certain.

# Make sure node_modules directory exists.
pushd .
cd ../go/src/infra/appengine/sheriff-o-matic
npm install
popd

# Build wct CIPD package
cipd create -pkg-def packages/wct.yaml -pkg-var platform:linux-amd64 

# Then do cipd set-ref infra/testing/wct/linux-amd64 -version [...] -ref prod

