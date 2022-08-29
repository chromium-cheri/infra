To run a program as a Windows Service, it must call `StartServiceCtrlDispatcher` and other Windows APIs to manage its state.

This `cmdsupport/service` package handles this for Windows, and is a no-op on other platforms.

Based on the golang supplemental `golang.org/x/sys/windows/svc` package [example](https://pkg.go.dev/golang.org/x/sys/windows/svc/example).
