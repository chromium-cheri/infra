export HOME=${PWD}

busybox=${bootstrap-busybox-binary}/*

${busybox} mkdir ${out}/bin
${busybox} cp ${busybox} ${out}/bin/busybox
for APPLET in $(${busybox} --list); do
  ${busybox} ln -s busybox ${out}/bin/${APPLET}
done

${busybox} tar -C ${out} -xf ${bootstrap-patchelf-binary}/*
patchelf=${out}/bin/patchelf

${busybox} dpkg-deb -x ${bootstrap-musl-binary}/* musl

${busybox} tar -xf ${bootstrap-golang-binary}/*
${patchelf} --set-interpreter ${HOME}/musl/lib/ld-musl-x86_64.so.1 ${HOME}/go/bin/go
export GOROOT=${HOME}/go
export GOPATH=${HOME}/gopath
go=${HOME}/go/bin/go

${busybox} tar -xf ${bootstrap-skopeo-source}/*
(cd skopeo-* && CGO_ENABLED=0 ${go} build -mod=vendor -tags "exclude_graphdriver_devicemapper exclude_graphdriver_btrfs containers_image_openpgp" -o ${out}/bin/skopeo ./cmd/skopeo)

${busybox} tar -xf ${bootstrap-umoci-source}/*
(cd umoci-* && CGO_ENABLED=0 ${go} build -mod=vendor -o ${out}/bin/umoci ./cmd/umoci)

${busybox} unzip ${bootstrap-oci_runtime_tools-source}/*
(cd runtime-tools-* && CGO_ENABLED=0 ${go} build -mod=vendor -o ${out}/bin/oci-runtime-tool ./cmd/oci-runtime-tool)

${busybox} cp ${bootstrap-runc-binary}/* ${out}/bin/runc