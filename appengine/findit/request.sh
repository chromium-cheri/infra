curl \
    --request POST \
    --header "Content-Type: application/json" \
    --data '{"project":"chromium", "bucket": "try", "builder":"linux-rel"}' \
    http://localhost:8080/_ah/api/findit/v1/get_cq_flakes
