# RE API platform properties used in Siso

Siso basically just sends platform properties to RE backend
as it is specified in `siso_config["platforms"][platform_ref]`.

There are some platform properties that are specially handled in Siso.

## OSFamily

`OSFamily` is used to determine OS used on RE worker, i.e. filename is
case sensitive or not.
e.g. "Linux", "Windows".

## InputRootAbsolutePath

Siso will set exec root's absolute path to `InputRootAbsolutePath`,
if step config sets `input_root_absolute_path` to `true`,
where inputs of the action will be mounted in.

## dockerRuntime

Siso will set `dockerRuntime=runsc` when `SISO_EXPERIMENTS=gvisor`.

## dockerChrootPath

`dockerChrootPath=.` will work as chroot mode. i.e. exec root becomes `/`.
Other `dockerChrootPath` value is unsupported.

