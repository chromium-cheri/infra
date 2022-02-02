echo "${BUILDENV_DEPS}:" | while read -d: -r DRV; do
  if [ "${DRV}" != "${stdenv}" ]; then
    cp -a ${DRV}/* ${out}/
  fi
done

copy_needed() {
  for LIB in $(patchelf --print-needed "$1"); do
    LIB_PATH=$(search_lib "$1" "${LIB}")
    if [ -z "${LIB_PATH}" ]; then
      echo "${LIB} NOT FOUND!!!" >&2
      continue
    fi
    if [ ! -f "${out}/lib/${LIB}" ]; then
      cp "${LIB_PATH}" "${out}/lib"
    fi
    copy_needed ${LIB_PATH}
  done
}

search_lib() {
  echo "$(patchelf --print-rpath $1):" | while read -d: -r RPATH; do
    RPATH=${RPATH//\$ORIGIN/"$(dirname $1)"}
    LIB_PATH=$(find "${RPATH}" -maxdepth 1 -name $2)
    if [ ! -z "${LIB_PATH}" ]; then
      echo "${LIB_PATH}"
      break
    fi
  done
}

copy_needed "${out}/bin/curl"