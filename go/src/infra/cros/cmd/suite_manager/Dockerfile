FROM golang:1.22

COPY ./tmpdocker/ /infrago/

WORKDIR /infrago/infra/
RUN go mod download

WORKDIR /infrago/infra/cros/cmd/suite_manager/
RUN CGO_ENABLED=0 GOOS=linux go build -o ./suite_manager

ENTRYPOINT ["/infrago/infra/cros/cmd/suite_manager/suite_manager"]

CMD [""]
