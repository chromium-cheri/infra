# Luci-config

Stores a registery of projects.
Imports config files from repos and provides unified API to read them.

*   Locations
    *   Prod instance: [luci-config.appspot.com](http://luci-config.appspot.com)
*   [Documentation](doc.md)
*   [Design Doc](http://go/luci-config)
*   [API](https://luci-config.appspot.com/_ah/api/explorer#p/config/v1/)
*   Safe to use for internal projects: yes, has ACLs.
*   Has SLA: no.
*   Crbug label: [Infra-Config](https://code.google.com/p/chromium/issues/list?q=Infra%3DConfig)
*   Owner: nodir@

[TOC]

## Import

Luci-config imports config files from
[Gitiles](https://code.google.com/p/gitiles/) every 10 min:

* Service configs are imported from
  [infradata/config repo](https://chrome-internal.googlesource.com/infradata/config/+/master/configs/)
* Project configs are imported from project repositories. They are either in
  the root of `infra/config` branch
  (example: [infra.git](https://chromium.googlesource.com/infra/infra/+/infra/config)) or
  `infra/project-config` dir of `master` branch (example:
  [chromium/src.git](https://chromium.googlesource.com/chromium/src/+/master/infra/project-config))
* Ref configs are typically imported from `infra/config` directory of a branch.

ConfigSet->Location mapping can be found by calling
[get_mapping API](https://luci-config.appspot.com/_ah/api/explorer#p/config/v1/config.get_mapping).

### Validation

* luci-config validates
  [its owns configs](https://chrome-internal.googlesource.com/infradata/config/+/master/configs/luci-config),
  including
  [the project registry](https://chrome-internal.googlesource.com/infradata/config/+/master/configs/luci-config/projects.cfg).
* [chrome-infra-auth](https://chrome-infra-auth.appspot.com) and
  [buildbucket](https://cr-buildbucket.appspot.com) expose a
  [metadata endpoint](https://apis-explorer.appspot.com/apis-explorer/?base=https://cr-buildbucket.appspot.com/_ah/api#p/config/v1/config.get_metadata)
  that specify that they can validate their configs. The metadata endpoints are
  registered in
  [services/luci-config:services.cfg](https://chrome-internal.googlesource.com/infradata/config/+/master/configs/luci-config/services.cfg).
  Luci-Config discovers and talks to them to delegate the validation.

Invalid configs are **NOT** imported into luci-config. Entire config set
revision (all files) is rejected if at least one file is invalid. Services that
consume configs through luci-config are guaranteed not to receive invalid
configs, as long as they make backward-compatible changes to validation code.

As of 2015-07-09, when an invalid config is not imported, an error is emitted
in [luci-config logs](https://console.developers.google.com/project/luci-config/logs?service=appengine.googleapis.com&key1=backend&minLogLevel=500)
and ereporter2 sends an email to
[config-ereporeter2-config group](https://chrome-infra-auth.appspot.com/auth/groups#config-ereporter2-reports)
with max an hour latency. The plan is to implement presubmit check for configs
through luci-config API, and maybe send an email to a commit author.

## Security

A project declares its visibility in `project.cfg` configuration file in
`infra/config` branch:

    access: "group:all"

Means the project is public. If not set, it is visible only to a whitelist of
trusted services.

## See also

* [FAQ](faq.md)
