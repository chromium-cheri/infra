REMOTE_DIGEST=$(skopeo inspect ${IMAGE_NAME} | grep Digest | cut -d '"' -f 4)
if ! echo ${REMOTE_DIGEST} | grep "^${IMAGE_DIGEST}"; then
  echo IMAGE_DIGEST mismatch: expected: ${IMAGE_DIGEST}, result: ${REMOTE_DIGEST}
  exit 1
fi

skopeo --insecure-policy copy ${IMAGE_NAME} oci:build:${REMOTE_DIGEST}
umoci unpack --rootless --image build:${REMOTE_DIGEST} ${out}
mkdir -p ${out}/rootfs/root/build \
         ${out}/rootfs/root/output \
         ${out}/rootfs/${DERIVATION_STORAGE_DIR}