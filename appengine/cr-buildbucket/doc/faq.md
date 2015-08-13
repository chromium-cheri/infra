# Buildbucket FAQ

## How to create a new bucket?

1.  Make sure your repository is
    [registered](/appengine/users/services/luci-config/faq.md#How-to-register-a-project).
2.  Create `cr-buildbucket.cfg` file in `infra/config` branch
    ([schema](http://luci-config.appspot.com/schemas/projects:buildbucket.cfg),
    [example](https://chromium.googlesource.com/infra/infra/+/infra/config/cr-buildbucket.cfg))

## Where ACL groups are defined?

On [chrome-infra-auth](https://chrome-infra-auth.appspot.com).
