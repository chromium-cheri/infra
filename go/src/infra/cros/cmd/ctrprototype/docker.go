package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
	"strconv"
	"strings"
	"time"

	pb "go.chromium.org/chromiumos/config/go/test/api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
	"infra/cros/cmd/ctrprototype/common"
	"infra/cros/cmd/ctrprototype/json"
)

type server struct {
	pb.UnimplementedCrosToolRunnerContainerServiceServer
}

// Holds names of containers that are started by ctr service
var containerNames = make(map[string]string, 64)

func (s *server) StartContainer(ctx context.Context, req *pb.StartContainerRequest) (*pb.StartContainerResponse, error) {
	if _, ok := containerNames[req.Name]; ok {
		return &pb.StartContainerResponse{Error: "already running?"}, nil
	}

	dockerRun := []string{"run", "-d", "--rm", "--name", req.Name, "-P"}
	args := append(append(append(dockerRun, req.AdditionalOptions...), req.ContainerImage), req.StartCommand...)

	cmd := exec.Command("docker", args...)

	out, se, err := common.RunWithTimeout(ctx, cmd, time.Hour, true)
	if err != nil {
		log.Println(json.MarshallToString(req), args, string(se), err.Error())
		return &pb.StartContainerResponse{Error: err.Error()}, nil
	}

	log.Println(json.MarshallToString(req), args, string(out))
	containerNames[req.Name] = fmt.Sprintf("docker %s", strings.Join(args, " "))
	return &pb.StartContainerResponse{Container: &pb.Container{Name: req.Name}}, nil
}
func (s *server) StopContainers(ctx context.Context, req *pb.StopContainersRequest) (*pb.StopContainersResponse, error) {
	return &pb.StopContainersResponse{Results: stopContainers(req.Names)}, nil
}
func stopContainers(names []string) []string {
	log.Println("stopContainers requested:", names)
	results := make([]string, len(names))
	for i, name := range names {
		if _, ok := containerNames[name]; ok {
			out, err := exec.Command("docker", "container", "stop", name).Output()
			if err != nil {
				results[i] = err.Error()
				continue
			}
			results[i] = string(out)
			delete(containerNames, name)
		} else {
			results[i] = fmt.Sprintf("skip because the container %s was not started by me", name)
		}
	}
	log.Println("stopContainers status:", results)
	return results
}
func (s *server) StartTemplatedContainer(ctx context.Context, req *pb.StartTemplatedContainerRequest) (*pb.StartContainerResponse, error) {
	var convertedRequest *pb.StartContainerRequest
	switch req.Type {
	case pb.TemplatedContainerType_CROS_DUT:
		convertedRequest, _ = convertCrosDutRequest(req)
	case pb.TemplatedContainerType_CROS_PROVISION:
		convertedRequest, _ = convertCrosProvisionRequest(req, s, ctx)
	case pb.TemplatedContainerType_CROS_TEST:
		return nil, status.Errorf(codes.Unimplemented, "TemplatedContainerType_CROS_TEST not implemented")
	default:
		return nil, status.Errorf(codes.InvalidArgument, "Unknown TemplatedContainerType is not supported")
	}
	return s.StartContainer(ctx, convertedRequest)
}
func (s *server) StartTemplatedContainers(ctx context.Context, req *pb.StartTemplatedContainersRequest) (*pb.StartTemplatedContainersResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method StartTemplatedContainers not implemented")
}
func (s *server) ListContainers(ctx context.Context, req *pb.ListContainersRequest) (*pb.ListContainersResponse, error) {
	out, err := exec.Command("docker", "container", "ls", "--format", "{{.Names}}").Output()
	if err != nil {
		return &pb.ListContainersResponse{Error: err.Error()}, nil
	}
	names := splitLines(string(out))
	containers := make([]*pb.Container, len(names))

	for i, name := range names {
		_, startedByCTR := containerNames[name]
		if req.IncludeAll || startedByCTR {
			containers[i] = &pb.Container{Name: name, ContainerRunCommand: containerNames[name],
				State: strconv.FormatBool(startedByCTR)}
		}
	}

	return &pb.ListContainersResponse{Containers: containers}, nil
}
func (s *server) GetContainer(ctx context.Context, req *pb.GetContainerRequest) (*pb.GetContainerResponse, error) {
	name := req.Name
	_, startedByCTR := containerNames[name]
	out, err := exec.Command("docker", "container", "port", name).Output()
	if err != nil {
		return &pb.GetContainerResponse{Error: err.Error()}, nil
	}
	portMapping := parsePortOutput(string(out))

	container := &pb.Container{Name: name, ContainerRunCommand: containerNames[name],
		State: strconv.FormatBool(startedByCTR), PortMapping: portMapping}
	return &pb.GetContainerResponse{Container: container}, nil
}

func run() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt)
	go func() {
		<-ch
		log.Printf("Interrupt detected, exiting gracefully")
		stopContainers(getKeysOfMap(containerNames))
		os.Exit(0)
	}()

	fmt.Println("Starting grpc server")
	lis, err := net.Listen("tcp", ":1234")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	pb.RegisterCrosToolRunnerContainerServiceServer(s, &server{})
	reflection.Register(s)
	log.Printf("server listening at %v", lis.Addr())

	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

func parsePortOutput(outputString string) map[string]string {
	m := make(map[string]string)
	for _, line := range splitLines(outputString) {
		ports := parsePortSingleLine(line)
		m[ports[1]] = ports[2]
	}
	return m
}

func parsePortSingleLine(str string) []string {
	r := regexp.MustCompile("([0-9]+)/.*:([0-9]+)")
	return r.FindStringSubmatch(str)
}

func splitLines(lines string) []string {
	trimmed := strings.Trim(lines, "\n")
	if len(trimmed) == 0 {
		return []string{}
	}
	log.Println("output", trimmed)
	return strings.Split(trimmed, "\n")
}

func parseContainerName(str string) string {
	return strings.TrimPrefix(str, "docker://")
}

/*func getValuesOfMap[K any, V any](m map[K]V) []V {
	values := make([]V, len(m))
	for _, v := range m {
		values = append(values, v)
	}
	return values
}*/

func getValuesOfMap(m map[string]string) []string {
	values := make([]string, 0)
	for _, v := range m {
		values = append(values, v)
	}
	return values
}

func getKeysOfMap(m map[string]string) []string {
	values := make([]string, 0)
	for v, _ := range m {
		values = append(values, v)
	}
	return values
}
