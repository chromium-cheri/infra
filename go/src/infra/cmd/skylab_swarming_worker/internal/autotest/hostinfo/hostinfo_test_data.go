package hostinfo

const hostinfo1V1JSON = `
	{
		"labels": [
			"cros-version:lumpy-release/R66-0.0.0.0",
			"another-label"
		],
		"attributes": {
			"job_repo_url": "http://127.0.0.1"
		},
		"serializer_version": 1
	}`

const hostinfo1V2JSON = `
	{
		"labels": [
			"cros-version:lumpy-release/R66-0.0.0.0",
			"another-label"
		],
		"attributes": {
			"job_repo_url": "http://127.0.0.1"
		},
		"stable_versions": {
		},
		"serializer_version": 2
	}`

var hostinfo1Parsed *HostInfo = &HostInfo{
	Labels: []string{
		"cros-version:lumpy-release/R66-0.0.0.0",
		"another-label",
	},
	Attributes: map[string]string{
		"job_repo_url": "http://127.0.0.1",
	},
	StableVersions: map[string]string{},
}

const hostinfo2JSONV1 = `
{
	"serializer_version": 1
}
`

const hostinfo2JSONV2 = `
{
	"serializer_version": 2
}
`

var hostinfo2Parsed *HostInfo = &HostInfo{}

const badHostinfo3 = `
{
	"serializer_version": 0
}
`
