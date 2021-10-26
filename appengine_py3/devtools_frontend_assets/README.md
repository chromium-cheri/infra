# DevTools Frontend
DevTools Frontend serves static assets at chrome-devtools-frontend.appspot.com for three primary reasons:

1. *Remote debugging.* A user [remote-debugging](https://developer.chrome.com/docs/devtools/remote-debugging/) Chrome on Android needs to use a version of DevTools that is compatible with the Chrome version they are debugging. (Canary DevTools isn’t necessarily compatible with Stable Chrome, and vice versa). In this situation, all the files for the DevTools UI are loaded from GAE.
2. *DevTools remote modules.* Some components of DevTools are considered too large to ship by default (and increase Chrome’s binary size). These “remote modules” (such as device images, the 3rd party lookup database) are fetched from this service on demand. 
3. *Localisation files.* Most localisation files are excluded from DevTools and only loaded on demand.

## How the system works
For incoming user requests, the app (1) matches the requested revision to the earliest chrome version, (2) downloads the archive from the Google internal `chrome-unsigned` bucket to this app, (3) extracts the requested file and (4) returns it to the user.

The file – requested once – will be stored on a local bucket to speed up subsequent requests.

## Testing
From the command line, run:
```
vpython3 -m pytest
```

## Development
From the command line, run:
```
export NO_CLOUD=1; vpython3 main.py  
```

## Third-party libraries
If more third-party libraries are added, make sure to add them to `.vpython3` for CI validation and `requirements.txt` for deployment.