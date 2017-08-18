package mock_proto

//go:generate mockgen -destination=milo_mock.go go.chromium.org/luci/milo/api/proto BuildbotServer,BuildInfoServer
