# Chromium Buildbot FAQ

[TOC]

## How to setup a new buildbot master?

[go/new-master](http://go/new-master)

1.  To set up a new master, you need three ports. File an
    [Infra-Labs ticket](https://code.google.com/p/chromium/issues/entry?labels=Type-Bug,Pri-2,Infra-Labs,Restrict-View-Google)
    requesting ports for a new master and ask which VLAN your master should
    be on (and hence which `master_base_class` you should use). The port numbers
    and `master_base_class` settings go into your `builders.pyl` config file
    (see below).
1.  Create a new master directory in
    [build/masters](https://chromium.googlesource.com/chromium/tools/build/+/master/masters/) or
    [build_internal/masters](https://chrome-internal.googlesource.com/chrome/tools/build/+/master/masters/)
1.  Create a [builders.pyl file](builders.pyl.md) in the master directory
    describing the builders on this master. Set the port numbers and
    `master_base_class` to the values you got in step 1.
1.  File an
    [Infra-Labs ticket](https://code.google.com/p/chromium/issues/entry?labels=Type-Bug,Pri-2,Infra-Labs,Restrict-View-Google)
    for build slaves, and specify how many of each configuration you will need.
    After slaves are allocated, specify them in the
    `builders.pyl` file.
1.  Use [buildbot-tool](https://chromium.googlesource.com/chromium/tools/build/+/master/scripts/tools/buildbot-tool)
    to generate the rest of the master configuration.
1.  Add your new master to the long list in
    [masters_test.py](/chromium/tools/build/+/master/tests/masters_test.py):
    `'master.foo.bar': 'FooBar',`. You can find the class name `FooBar` in the
    `master_site_config.py` that was generated in your master directory.
1.  Commit what you have, then file a third, final
    [Infra-Labs ticket](https://code.google.com/p/chromium/issues/entry?labels=Type-Bug,Pri-2,Infra-Labs)
    asking for the appropriate URLs to be set up for your master, and a database
    configuration.

## How to run buildbot locally for testing?

Commit your changes to a local branch. Many builders will `git reset --hard
HEAD` which will wipe out your local changes.

    $ cd build/masters/master.foo.bar
    $ make restart

To run a test slave locally to run the build:

    $ cd build/slave
    $ TESTING_MASTER=FooBar TESTING_MASTER_HOST=localhost TESTING_SLAVENAME=FooSlave make restart

'FooBar' is the same class name pulled from 'master_site_config.py' above.
'FooSlave' is a slave listed in the builders.pyl, or slaves.cfg that you want to
impersonate locally.

## How to restart a buildbot master?

[Contact a trooper](https://chromium.googlesource.com/infra/infra/+/master/doc/users/contacting_troopers.md).

## How to schedule builds on buildbot from an external system?

Use [buildbucket](/appengine/cr-buildbucket/README.md) to schedule builds and
check their status:

1.  [Create a build bucket](/appengine/cr-buildbucket/doc/faq.md#How-to-create-a-new-bucket)
2.  Set `buildbucket_bucket` attribute in your [builders.pyl](builders.pyl.md)
3.  Call [buildbucket.put](https://cr-buildbucket.appspot.com/_ah/api/explorer/#p/buildbucket/v1/buildbucket.put).
4.  Check that your build was created using [buildbucket.get] or
    [buildbucket.search].
5.  Buildbot master will poll the build and schedule it on buildbot.
6.  When the buildbot build is completed, buildbucket build will be updated.

## How to write a build/test script?

Use [recipes](../../recipes.md)

[buildbucket.put]: https://cr-buildbucket.appspot.com/_ah/api/explorer/#p/buildbucket/v1/buildbucket.put
[buildbucket.get]: https://cr-buildbucket.appspot.com/_ah/api/explorer/#p/buildbucket/v1/buildbucket.get
[buildbucket.search]: https://cr-buildbucket.appspot.com/_ah/api/explorer/#p/buildbucket/v1/buildbucket.search
[go/bug-a-trooper]: http://go/bug-a-trooper
