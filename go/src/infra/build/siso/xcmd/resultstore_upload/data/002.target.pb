# devtools.resultstore.v2.UploadBatchRequest
# parent, next_resume_token, resume_token, auth_token will be set.
upload_requests <
  id <
    target_id: "target:target",
  >
  upload_operation: CREATE
  target <
    status_attributes <
      status: BUILDING
    >
    timing <
      start_time <
        seconds: 1719384234
      >
    >
    target_attributes <
      type: APPLICATION
      language: NONE
      tags: "target_attr_tag1"
    >
    properties <
      key: "target_prop_key1"
      value: "target_prop_value1"
    >
    visible: true
  >
>
upload_requests <
  id <
    target_id: "target:target"
    configuration_id: "Default"
  >
  upload_operation: CREATE
  configured_target <
    status_attributes <
      status: BUILDING
    >
    timing <
      start_time <
        seconds: 1719384235
      >
    >
    properties <
      key: "configured_target_prop_key1"
      value: "configured_target_prop_key2"
    >
  >
>
upload_requests <
  id <
    target_id: "target:target"
    configuration_id: "Default"
    # expected a-z, A-Z, 0-9, _, and -
    action_id: "action-out"
  >
  upload_operation: CREATE
  action <
    status_attributes <
      status: BUILT
    >
    timing <
      start_time <
        seconds: 1719384235
      >
      duration <
        seconds: 10
      >
    >
    build_action <
      type: "ACTION"
      primary_input_path: "action.in"
      primary_output_path: "action.out"
    >
    action_attributes <
      execution_strategy: LOCAL_PARALLEL
      exit_code: 0
      hostname: "ukai.tok.corp.google.com"
    >
    # action_dependencies
    properties <
      key: "action_prop_key1"
      value: "action_prop_value1"
    >
    files <
      uid: "stdout"
      uri: "bytestream://remotebuildexecution.googleapis.com:443/projects/goma-ukai/instances/default_instance/blobs/329c7ff68a56d4c02c24ab394b0834e6ccc2743b04997cb36ea8360976fe3ade/6118"
     length: <
       value: 6118
      >
      content_type: "text/plain"
      description: "standard output"
      digest: "329c7ff68a56d4c02c24ab394b0834e6ccc2743b04997cb36ea8360976fe3ade"
      hash_type: SHA256

    >
    files <
      uid: "stderr"
      uri: "bytestream://remotebuildexecution.googleapis.com:443/projects/goma-ukai/instances/default_instance/blobs/329c7ff68a56d4c02c24ab394b0834e6ccc2743b04997cb36ea8360976fe3ade/6118"
     length: <
       value: 6118
      >
      content_type: "text/plain"
      description: "standard error"
      digest: "329c7ff68a56d4c02c24ab394b0834e6ccc2743b04997cb36ea8360976fe3ade"
      hash_type: SHA256

    >
    files <
      uid: "action.out"
      uri: "bytestream://remotebuildexecution.googleapis.com:443/projects/goma-ukai/instances/default_instance/blobs/329c7ff68a56d4c02c24ab394b0834e6ccc2743b04997cb36ea8360976fe3ade/6118"
     length: <
       value: 6118
      >
      content_type: "text/plain"
      description: "action output"
      digest: "329c7ff68a56d4c02c24ab394b0834e6ccc2743b04997cb36ea8360976fe3ade"
      hash_type: SHA256

    >
  >
>
upload_requests <
  id <
    target_id: "target:target"
    configuration_id: "Default"
    # expected a-z, A-Z, 0-9, _, and -
    action_id: "action2-out"
  >
  upload_operation: CREATE
  action <
    status_attributes <
      status: BUILT
    >
    timing <
      start_time <
        seconds: 1719384235
      >
      duration <
        seconds: 10
      >
    >
    build_action <
      type: "ACTION"
      primary_input_path: "action2.in"
      primary_output_path: "action2.out"
    >
    action_attributes <
      execution_strategy: REMOTE_SERVICE
      exit_code: 0
      # hostname: "???"
    >
    # action_dependencies
    properties <
      key: "action2_prop_key1"
      value: "action2_prop_value1"
    >
    files <
      uid: "stdout"
      uri: "bytestream://remotebuildexecution.googleapis.com:443/projects/goma-ukai/instances/default_instance/blobs/329c7ff68a56d4c02c24ab394b0834e6ccc2743b04997cb36ea8360976fe3ade/6118"
     length: <
       value: 6118
      >
      content_type: "text/plain"
      description: "standard output"
      digest: "329c7ff68a56d4c02c24ab394b0834e6ccc2743b04997cb36ea8360976fe3ade"
      hash_type: SHA256

    >
    files <
      uid: "stderr"
      uri: "bytestream://remotebuildexecution.googleapis.com:443/projects/goma-ukai/instances/default_instance/blobs/329c7ff68a56d4c02c24ab394b0834e6ccc2743b04997cb36ea8360976fe3ade/6118"
     length: <
       value: 6118
      >
      content_type: "text/plain"
      description: "standard error"
      digest: "329c7ff68a56d4c02c24ab394b0834e6ccc2743b04997cb36ea8360976fe3ade"
      hash_type: SHA256

    >
    files <
      uid: "action2.out"
      uri: "bytestream://remotebuildexecution.googleapis.com:443/projects/goma-ukai/instances/default_instance/blobs/329c7ff68a56d4c02c24ab394b0834e6ccc2743b04997cb36ea8360976fe3ade/6118"
     length: <
       value: 6118
      >
      content_type: "text/plain"
      description: "action output"
      digest: "329c7ff68a56d4c02c24ab394b0834e6ccc2743b04997cb36ea8360976fe3ade"
      hash_type: SHA256

    >
  >
>
upload_requests <
  id <
    target_id: "target:target"
    configuration_id: "Default"
  >
  upload_operation: UPDATE
  update_mask <
    paths: "status_attributes.status"
    paths: "timing.duration"
    paths: "files"
  >
  configured_target <
    status_attributes <
      status: BUILT
    >
    timing <
      duration <
        seconds: 10
      >
    >
    files <
      uid: "configured_target.out"
      uri: "bytestream://remotebuildexecution.googleapis.com:443/projects/goma-ukai/instances/default_instance/blobs/329c7ff68a56d4c02c24ab394b0834e6ccc2743b04997cb36ea8360976fe3ade/6118"
     length: <
       value: 6118
      >
      content_type: "text/plain"
      description: "configured target file"
      digest: "329c7ff68a56d4c02c24ab394b0834e6ccc2743b04997cb36ea8360976fe3ade"
      hash_type: SHA256
    >
  >
>
upload_requests <
  id <
    target_id: "target:target"
    configuration_id: "Default"
  >
  upload_operation: FINALIZE
  configured_target <
  >
>
upload_requests <
  id <
    target_id: "target:target",
  >
  upload_operation: UPDATE
  update_mask <
    paths: "status_attributes.status"
    paths: "timing.duration"
    paths: "files"
  >
  target <
    status_attributes <
      status: BUILT
    >
    timing <
      duration <
        seconds: 10
      >
    >
    files <
      uid: "target.out"
      uri: "bytestream://remotebuildexecution.googleapis.com:443/projects/goma-ukai/instances/default_instance/blobs/329c7ff68a56d4c02c24ab394b0834e6ccc2743b04997cb36ea8360976fe3ade/6118"
     length: <
       value: 6118
      >
      content_type: "text/plain"
      description: "target.out"
      digest: "329c7ff68a56d4c02c24ab394b0834e6ccc2743b04997cb36ea8360976fe3ade"
      hash_type: SHA256
    >
  >
>
upload_requests <
  id <
    target_id: "target:target",
  >
  upload_operation: FINALIZE
  target <
  >
>
