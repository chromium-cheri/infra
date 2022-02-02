package bootstrap

import (
	"crypto"
	_ "embed"

	"infra/tools/buildenv/builtins"
	"infra/tools/buildenv/types"
)

func BusyboxBinary() types.BuildStep {
	return &builtins.FetchURL{
		Name:          "bootstrap-busybox-binary",
		URL:           "https://busybox.net/downloads/binaries/1.31.0-defconfig-multiarch-musl/busybox-x86_64",
		Filename:      "busybox",
		Executable:    true,
		HashAlgorithm: crypto.SHA256,
		HashString:    "51fcb60efbdf3e579550e9ab893730df56b33d0cc928a2a6467bd846cdfef7d8",
	}
}

func PatchELFBinary() types.BuildStep {
	return &builtins.FetchURL{
		Name:          "bootstrap-patchelf-binary",
		URL:           "https://github.com/NixOS/patchelf/releases/download/0.14.3/patchelf-0.14.3-x86_64.tar.gz",
		HashAlgorithm: crypto.SHA256,
		HashString:    "aaf20a22dc6c23086c19272dcac5c7cfbcb2f1a8e8569fa37b7516f8b7763f87",
	}
}

func MuslBinary() types.BuildStep {
	return &builtins.FetchURL{
		Name:          "bootstrap-musl-binary",
		URL:           "https://ftp.debian.org/debian/pool/main/m/musl/musl_1.2.2-1_amd64.deb",
		HashAlgorithm: crypto.SHA256,
		HashString:    "5932c2e94fefcca7779ea454a2c9e94a1f2e5f61483b5c7726734cf56f25ff3f",
	}
}

func GolangBinary() types.BuildStep {
	return &builtins.FetchURL{
		Name:          "bootstrap-golang-binary",
		URL:           "https://go.dev/dl/go1.17.6.linux-amd64.tar.gz",
		HashAlgorithm: crypto.SHA256,
		HashString:    "231654bbf2dab3d86c1619ce799e77b03d96f9b50770297c8f4dff8836fc8ca2",
	}
}

func SkopeoSource() types.BuildStep {
	return &builtins.FetchURL{
		Name:          "bootstrap-skopeo-source",
		URL:           "https://github.com/containers/skopeo/archive/refs/tags/v1.5.2.tar.gz",
		HashAlgorithm: crypto.SHA256,
		HashString:    "e15c189a8134dec62259e6fea2786e9fb55b34e55d26a8924de0d438fd3677c4",
	}
}

func UmociSource() types.BuildStep {
	return &builtins.FetchURL{
		Name:          "bootstrap-umoci-source",
		URL:           "https://github.com/opencontainers/umoci/releases/download/v0.4.7/umoci.tar.xz",
		HashAlgorithm: crypto.SHA256,
		HashString:    "693a3780937c785de8f6dd233786c1ea870bbe8ccba2f6f1e20339329394743b",
	}
}

// TODO: change to a release
func OCIRuntimeToolsSource() types.BuildStep {
	return &builtins.FetchURL{
		Name:          "bootstrap-oci_runtime_tools-source",
		URL:           "https://github.com/opencontainers/runtime-tools/archive/0105384f68e16803891d0a17d9067b1def6a2778.zip",
		HashAlgorithm: crypto.SHA256,
		HashString:    "3e530f2c05744db9eb6efdd90d72f8f723e29e978cf017809851334b2ebd19d0",
	}
}

func RuncBinary() types.BuildStep {
	return &builtins.FetchURL{
		Name:          "bootstrap-runc-binary",
		URL:           "https://github.com/opencontainers/runc/releases/download/v1.1.0/runc.amd64",
		Executable:    true,
		HashAlgorithm: crypto.SHA256,
		HashString:    "ab1c67fbcbdddbe481e48a55cf0ef9a86b38b166b5079e0010737fd87d7454bb",
	}
}
