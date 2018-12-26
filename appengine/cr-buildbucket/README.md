# Buildbucket

Buildbucket is a generic build queue. A build requester can schedule a build
and wait for a result. A building system, such as Buildbot, can lease it, build
it and report a result back.

*   Documentation: [go/buildbucket](http://go/buildbucket)
*   Original design doc: [go/buildbucket-design](http://go/buildbucket-design),
    also documents V1 API.
*   Deployments:
    *   Prod: [cr-buildbucket.appspot.com](https://cr-buildbucket.appspot.com) [[API](https://cr-buildbucket.appspot.com/_ah/api/explorer)]
    *   Dev: [cr-buildbucket-dev.appspot.com](https://cr-buildbucket-dev.appspot.com) [[API](https://cr-buildbucket-dev.appspot.com/_ah/api/explorer)]
*   Bugs: [Infra>Platform>Buildbucket component](https://crbug.com?q=component:Infra>Platform>Buildbucket)
*   Contact: nodir@
