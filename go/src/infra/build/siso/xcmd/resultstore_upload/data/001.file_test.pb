# devtools.resultstore.v2.UploadBatchRequest
# parent, next_resume_token, resume_token, auth_token will be set.
upload_requests <
  upload_operation: UPDATE
  update_mask: <
    paths: "files"
  >
  invocation: <
   files: <
     uid: "base/version.cc"
     uri: "bytestream://remotebuildexecution.googleapis.com:443/projects/goma-ukai/instances/default_instance/blobs/329c7ff68a56d4c02c24ab394b0834e6ccc2743b04997cb36ea8360976fe3ade/6118"
     length: <
       value: 6118
     >
     content_type: "text/plain"
     description: "test file"
     digest: "329c7ff68a56d4c02c24ab394b0834e6ccc2743b04997cb36ea8360976fe3ade"
     hash_type: SHA256
    >
  >
>
