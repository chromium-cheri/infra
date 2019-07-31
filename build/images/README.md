Docker images on Infra CI
=========================

*** note
**THIS IS WORK IN PROGRESS**
***

This directory contains definitions of docker images built and pushed
automatically by Infra CI system.

*** note
TODO(vadimsh): Explain what the recipe does when it exists.
***


Adding an image
---------------

*** note
**TL;DR** Add a new YAML referring to a Dockerfile to `deterministic/` or
`TODO` subdirectory. See [../../go/src/infra/cmd/cloudbuildhelper/README](here)
for structure of this YAML (or use some existing one as a template).
***

The initial assumption is that you already have a Dockerfile and can build the
image locally. Additionally, all `COPY` statements in the Dockerfile refer to
either committed files in the repository, or to binaries built from Go code
from infra Go workspace.

Next we need to figure out how often to build this image on CI. This depends on
whether the Dockerfile is "deterministic" or not. A Dockerfile is considered
deterministic if it can be understood as a **pure** function that takes the base
image, the context directory and produces a new image.

Examples of things that make Dockerfile *not* deterministic:
  * Using `RUN apt-get` or any other remote calls to non-pinned resources.
  * Cloning repositories from `master` ref (or similar).
  * Fetching external resources using `RUN curl` or `RUN wget`.

Deterministic images are attempted to be built on *every commit*, but because
they are deterministic, there's often no need to build anything new because
inputs do not change.

Non-deterministic images are built once per day. Building them on every commit
is generally very wasteful, since each new commit will produce a new image, even
if nothing really has changed.

If your image is **deterministic**, create a new YAML in `deterministic/`
subdirectory (name it after your image name):

```yaml
name: <image-name-excluding-registry>
extends: ../base.yaml

dockerfile: <path-to-Dockerfile-related-to-this-yaml>
deterministic: true

# Optional list of build steps to execute prior to launching docker build.
build:
  ...
```

If your image is **non-deterministic**, then:

*** note
TODO(vadimsh): Set this up.
***
