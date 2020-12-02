# Rubber-Stamper

Rubber-Stamper provides a security-sensitive bot which can provide timely
second-eyes code review by verifying the safety of CLs that it is asked to
review.

See go/chops-rubber-stamp-bot-design for design plans.

## How to use Rubber-Stamper

1. Add a config for your patterns in [config.cfg](https://chrome-internal.googlesource.com/infradata/config/+/refs/heads/master/configs/rubber-stamper/config.cfg). Definition for configs can be found in [config.proto](https://chromium.googlesource.com/infra/infra/+/refs/heads/master/go/src/infra/appengine/rubber-stamper/config/config.proto).
2. Send a review request to xinyuoffline@ and yulanlin@. Once the config change is submitted, the config will be pushed to Rubber-Stamper via luci-config.
3. For every CL that requires Rubber-Stamper's review, add `Rubber Stamper (rubber-stamper@appspot.gserviceaccount.com)` as a reviewer. Rubber-Stamper will automatically respond in ~1 min, either add a `Bot-Commit +1` label or leave a comment providing the reason why this CL shouldn't be passed.
