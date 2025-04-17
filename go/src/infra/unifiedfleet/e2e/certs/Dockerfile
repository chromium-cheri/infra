FROM gcr.io/distroless/static:latest AS cert_base

FROM debian:stable-slim
RUN apt-get update && \
  apt-get install -y --no-install-recommends ca-certificates && \
  rm -rf /var/lib/apt/lists/*

COPY mockserver-ca.crt /usr/local/share/ca-certificates/
COPY --from=cert_base /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
RUN update-ca-certificates
