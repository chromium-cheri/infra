mkdir bundle build

env > bundle/envfile

BUILD_DIR="$(pwd)/build"
oci-runtime-tool generate \
	--oci-version 1.0.2 \
	--args "${stdenv}/bin/sh" \
  --args "${DOCKCROSS_CMD}" \
	--hostname "dockcross" \
  --process-cwd '/root' \
	--process-rlimits-remove-all \
  --env-file bundle/envfile \
	--env "CROSS_TRIPLE=x86_64-linux-gnu" \
	--env "CROSS_ROOT=/usr/bin" \
	--env "AS=/usr/bin/x86_64-linux-gnu-as" \
	--env "AR=/usr/bin/x86_64-linux-gnu-ar" \
	--env "CC=/usr/bin/x86_64-linux-gnu-gcc" \
	--env "CPP=/usr/bin/x86_64-linux-gnu-cpp" \
	--env "CXX=/usr/bin/x86_64-linux-gnu-g++" \
	--env "LD=/usr/bin/x86_64-linux-gnu-ld" \
	--env "FC=/usr/bin/x86_64-linux-gnu-gfortran" \
	--env "CMAKE_TOOLCHAIN_FILE=/usr/lib/x86_64-linux-gnu/Toolchain.cmake" \
	--env "HOME=/root" \
	--mounts-remove "/dev/pts" \
	--mounts-add '{"destination": "/dev/pts", "type": "devpts", "source": "devpts", "options": ["nosuid", "noexec", "newinstance", "ptmxmode=0666", "mode=0620"]}' \
	--mounts-add '{"destination": "/tmp", "type": "tmpfs", "source": "shm", "options": ["nosuid", "noexec", "nodev", "mode=1777", "size=65536k"]}' \
	--mounts-add '{"destination": "/root", "type": "bind", "source": "'${BUILD_DIR}'", "options": ["rbind", "rw"]}' \
	--mounts-add '{"destination": "'${DERIVATION_STORAGE_DIR}'", "type": "bind", "source": "'${DERIVATION_STORAGE_DIR}'", "options": ["rbind", "rw"]}' \
	--linux-uidmappings "$(id -u):0:1" \
	--linux-gidmappings "$(id -g):0:1" \
	--rootfs-path "${dockcross-image}/rootfs" \
	--rootfs-readonly "true" \
  > bundle/config.json

runc --rootless true --root ./runc run -b ./bundle build