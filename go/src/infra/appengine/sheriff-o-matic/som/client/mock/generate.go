package mock

//go:generate go install github.com/golang/mock/mockgen
//go:generate mockgen -destination=milo_mock.go go.chromium.org/luci/milo/api/proto BuildbotClient,BuildInfoClient
