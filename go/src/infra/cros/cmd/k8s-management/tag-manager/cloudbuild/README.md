# How to run `tag-manager `

We run `tag-manager` via [Google Cloud Build][1]. We also set up an [Google
Cloud Scheduler][2] to regularly trigger the cloud build.

We can also run `tag-manager` manually by the below command in the current
directly:

```
gcloud --project cros-lab-servers  builds submit .
```

## Setup details

### Service account and permission

We need a service account to run `tag-manager` because it needs to 
access Google Container Registry of images. Though we can use
the default Cloud Build service account, it's better to create a dedicated
[user-specified service account][3].

In order to run Cloud Build, the service account must have "Logs Writer",
"Storage Admin" and "Storage Object Admin" roles.

Then we need to authenticate the service account on each GCR projects, e.g.
`chromeos-drone-images`, to grant it "Storage Admin" and "Storage Object Admin"
roles.

### Cloud build trigger

The [trigger][1] is set up manually. The service account created must be
specified in the trigger (the service account specified in the inline build
config file will be ignored.)


### Cloud scheduler

It is also set up manually. The target URL is copied from the Cloud Build. The
HTTP method must be `POST` and the body must be "{}".


[1]:
https://pantheon.corp.google.com/cloud-build/triggers/edit/73a3fbda-141a-4666-b096-1c2ea25b837f?project=cros-lab-servers
[2]:
https://pantheon.corp.google.com/cloudscheduler/jobs/edit/us-west2/tag-manager?project=cros-lab-servers
[3]:
https://cloud.google.com/build/docs/securing-builds/configure-user-specified-service-accounts
