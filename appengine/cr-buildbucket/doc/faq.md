# Buildbucket FAQ

## How to create a new bucket?

1.  Make sure your repository is
    [registered](/doc/users/services/luci-config/faq.md#How-to-register-a-project).
2.  Create `cr-buildbucket.cfg` file in `infra/config` branch
    ([schema](http://luci-config.appspot.com/schemas/projects:buildbucket.cfg),
    [example](https://chromium.googlesource.com/chromium/src/+/infra/config/cr-buildbucket.cfg))
3.  Wait for ~10 min.

## Where ACL groups are defined?

On [auth service](/doc/users/services/auth/index.md)
