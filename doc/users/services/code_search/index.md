# Code Search

Searches and navigates code. 

* Location: [cs.chromium.org](http://cs.chromium.org)

[TOC]

## Current Offering

Code coverage:

* chromium/src
* chromium/tools/build
* chromium/tools/chrome-devtools-frontend
* chromium/tools/chromium-jobqueue
* chromium/tools/chromium-shortener
* chromium/tools/command_wrapper/bin
* chromium/tools/depot_tools
* chromium/tools/deps2git
* chromium/tools/gsd_generate_index
* chromium/tools/perf
* infra/infra

Services provided:

* *Search* for all covered code.
* *Code Visualization* (Syntax highlighting and formatting) for C++, Python,
  JavaScript, Java, ObjC, Go, Proto.
* *Cross-references* (Use-Def links) for C++/Linux.

If you experience problems with code search please report issues to
[chrome-troopers].

## Road Map

Our main priority is to keep the [Current Offering] stable, see current
[stability bugs]. Second to that, we want to improve code search.

Based on a user survey, users are missing git integration and support for
cross references for non-Linux platforms the most. Hence, for the the next
generation of code search, we are working on better integration with Git,
support for C++ cross references on more platforms (Win, Android, Mac, iOS),
and overall performance improvements in the backend.

[chrome-troopers]: https://chromium.googlesource.com/infra/infra/+/master/doc/users/contacting_troopers.md
[stability bugs]: https://bugs.chromium.org/p/chromium/issues/list?can=2&q=component%3AInfra%3ECodesearch+label%3AStability&sort=type&colspec=ID+Pri+M+Stars+ReleaseBlock+Component+Status+Owner+Summary+OS+Modified+Type&x=m&y=releaseblock&cells=ids
[git bugs]: https://bugs.chromium.org/p/chromium/issues/list?can=2&q=component%3AInfra%3ECodesearch+label%3AGit&sort=type&colspec=ID+Pri+M+Stars+ReleaseBlock+Component+Status+Owner+Summary+OS+Modified+Type&x=m&y=releaseblock&cells=ids
[xrefs bugs]: https://bugs.chromium.org/p/chromium/issues/list?can=2&q=component%3AInfra%3ECodesearch+label%3AXrefs&sort=type&colspec=ID+Pri+M+Stars+ReleaseBlock+Component+Status+Owner+Summary+OS+Modified+Type&x=m&y=releaseblock&cells=ids

