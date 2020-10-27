package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"google.golang.org/grpc"
)

func main() {

	var (
		addr    string = "localhost:7152"
		dutName string = "chromeos1-row2-rack5-host1.cros"
	)
	conn, err := grpc.Dial(addr, grpc.WithInsecure())
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	c := tls.NewWiringClient(conn)
	ctx := context.Background()

	// Start a service inside RTD to bind to a local port.
	s := http.Server{}
	http.HandleFunc("/foo", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "Hello world!\n")
	})
	// Use port "0" to request OS to assign an unused port number.
	ln, _ := net.Listen("tcp", ":8080")
	go func() {
		s.Serve(ln)
	}()
	defer s.Shutdown(context.Background())

	resp, err := c.ExposePortToDut(ctx, &tls.ExposePortToDutRequest{
		DutName: dutName,
		// LocalPort: int32(ln.Addr().(*net.TCPAddr).Port),
		LocalPort: 8080,
	})
	if err != nil {
		panic(fmt.Sprintf("RPC error: %s", err))
	}
	fmt.Println(resp.ExposedAddress)
	fmt.Println(resp.ExposedPort)

	ExecDutCommandFunc(resp.ExposedAddress, resp.ExposedPort)
	fmt.Println("Good.")
}

func ExecDutCommandFunc(dutAddr string, dutPort int32) {
	var (
		addr    string = "localhost:7151"
		dutName string = "chromeos1-row2-rack5-host1.cros"
	)
	fmt.Println("THERE")
	fmt.Println(dutAddr)
	fmt.Println(dutPort)
	conn, err := grpc.Dial(addr, grpc.WithInsecure())
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	c := tls.NewCommonClient(conn)
	ctx := context.Background()
	req := tls.ExecDutCommandRequest{
		Name:    dutName,
		Command: "curl",
		Args:    []string{fmt.Sprintf("http://%s:%d/foo", dutAddr, dutPort)},
	}
	stream, err := c.ExecDutCommand(ctx, &req)
	if err != nil {
		fmt.Println(err)
		panic("RPC error")
	}
	// Handle stream in various ways.
	_ = stream
	var exitInfo *tls.ExecDutCommandResponse_ExitInfo
readStream:
	for {
		resp, err := stream.Recv()
		switch err {
		case nil:
			if v := resp.GetExitInfo(); v != nil {
				exitInfo = v
			}
		case io.EOF:
			break readStream
		default:
			fmt.Println(err)
			panic("RPC error 2")
		}
	}
	if exitInfo.GetStatus() != 0 {
		fmt.Println("status is: ", exitInfo.GetStatus())
		panic("command failed")
	}
	fmt.Println("good")
}
