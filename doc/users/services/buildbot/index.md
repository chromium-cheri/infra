# Buildbot

Runs builds and tests. Enables Chromium CI and tryserver.

*   Locations
    *   Chromium: [master.chromium.win], [master.tryserver.chromium.linux], etc
    *   v8: [master.client.v8], [master.tryserver.v8], etc
    *   [go/chrome-infra-mastermap] for the full list
*   [External documentation](http://docs.buildbot.net/0.8.4p1/)
    *   Note that Chrome Infra uses a
        [modified](https://chromium.googlesource.com/chromium/tools/build/+log/master/third_party/buildbot_8_4p1)
        version of buildbot.
*   Safe to use for internal projects: yes
*   Owner: infra-dev@chromium.org, chrome-infrastructure-team@google.com

## See also

* [go/botmap]: list of all build slaves.
* [FAQ](faq.md)
* [builders.pyl](builders.pyl.md): simpler builder configuration
* [Infra steps in the builds](steps.md)

[master.chromium.win]: https://build.chromium.org/p/chromium.win
[master.tryserver.chromium.linux]: https://build.chromium.org/p/tryserver.chromium.linux
[master.clint.v8]: https://build.chromium.org/p/clint.v8
[master.tryserver.v8]: https://build.chromium.org/p/tryserver.v8
[go/chrome-infra-mastermap]: http://go/chrome-infra-mastermap
[go/botmap]: http://go/botmap
