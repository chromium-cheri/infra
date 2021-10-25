import os


BUILD_BUCKET_NAME = "chrome-unsigned"
BUILD_BUCKET_PATH = "desktop-5c0tCh/%s/mac64/devtools-frontend.zip"

# staging: chrome-devtools-frontend-extracted-dev
LOCAL_BUCKET_NAME = os.getenv("LOCAL_BUCKET")

CHROMIUM_DASH_URL = "https://chromiumdash.appspot.com/fetch_commit?commit="