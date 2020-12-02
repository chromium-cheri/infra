# Rubber-Stamper

Rubber-Stamper provides a security-sensitive bot which can provide timely
second-eyes code review by verifying the safety of CLs that it is asked to
review.

See go/chops-rubber-stamp-bot-design for design plans.

## How to use Rubber-Stamper?

### Set up configuration for your patterns

1. Add a config for your patterns in [config.cfg](https://chrome-internal.googlesource.com/infradata/config/+/refs/heads/master/configs/rubber-stamper/config.cfg).
Definition for configs can be found in [config.proto](https://chromium.googlesource.com/infra/infra/+/refs/heads/master/go/src/infra/appengine/rubber-stamper/config/config.proto).
2. Send a review request to xinyuoffline@ and yulanlin@. Once the config change
is submitted, the config will be pushed to Rubber-Stamper via luci-config.

### Have Rubber-Stamper review your CLs
For every CL that requires Rubber-Stamper's review, add `Rubber Stamper (rubber-stamper@appspot.gserviceaccount.com)`
as a reviewer. Rubber-Stamper will automatically respond in ~1 min, either add
a `Bot-Commit +1` label or leave a comment providing the reason why this CL
should not be submitted. The `Bot-Commit +1` label is not sticky, which means
it will be dropped any time a new patchset is uploaded. 

For CLs that does not meet Rubber-Stamper's requirements, you can upload a new
patchset and add Rubber-Stamper as a reviewer again.

## Found a bug!

Please file a bug in [crbug.com](http://crbug.com) under the Infra>Security
component for support.
