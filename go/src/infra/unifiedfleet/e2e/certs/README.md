# TLS/SSL configuration needed to mock services

Copy the ca-certificates.crt out from the base image (gcr.io/distroless/static)
and append the mockserver
[root CA](https://github.com/mock-server/mockserver/blob/master/mockserver-core/src/main/resources/org/mockserver/socket/CertificateAuthorityCertificate.pem)
at the end.
