set -e
set -x
set -o pipefail

export PATH=${PATH}:/usr/bin
export LDFLAGS='-Wl,-rpath,\$$ORIGIN:\$$ORIGIN/../lib:${BUILDENV_LD_LIBRARY_PATH}'

UnpackPhase() {
  tar -xf ${src}/*
  if [ $(ls | wc -l) == 1 ]; then
    cd *
  fi
}

ConfigurePhase() {
  ./configure --prefix "${out}"
}

BuildPhase() {
  make -j "$(nproc)"
}

InstallPhase() {
  make install
}

exec_step() {
  # If step is defined from environment
  if [ ! -z "$(printenv $1)" ]; then
    eval "$(printenv $1)"
    return
  fi

  # If step is provided from script
  # TODO

  # Default
  if [ "$(type -t $1)" == "$1" ]; then
    eval "$1"
  fi
}

exec_step PreUnpackPhase
exec_step UnpackPhase

exec_step PatchPhase

exec_step PreConfigurePhase
exec_step ConfigurePhase

exec_step PreBuildPhase
exec_step BuildPhase

exec_step PreInstallPhase
exec_step InstallPhase

exec_step FixupPhase
