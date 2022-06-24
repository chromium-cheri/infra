package main

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"time"

	pb "go.chromium.org/chromiumos/config/go/test/api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var templates = make(map[string]*template.Template, 2)
var client pb.CrosToolRunnerContainerServiceClient
var clientConn *grpc.ClientConn

func loadTemplates() {
	templateNames := [2]string{"list", "container"}
	for index, name := range templateNames {
		t, err := template.ParseFiles("templates/layout.html", "templates/"+name+".html")
		if err == nil {
			templates[name] = t
			fmt.Println("Loaded template", index, name)
		} else {
			panic(err)
		}
	}
}

func listHandler(writer http.ResponseWriter, request *http.Request) {
	templates["list"].Execute(writer, listContainers())
}

func containerHandler(writer http.ResponseWriter, request *http.Request) {
	templates["container"].Execute(writer, getContainer(request.URL.Query().Get("name")))
}

func webRun() {
	initClient()
	loadTemplates()

	http.HandleFunc("/", listHandler)
	http.HandleFunc("/container", containerHandler)

	defer clientConn.Close()

	fmt.Println("web server available http://localhost:5000")
	err := http.ListenAndServe(":5000", nil)
	if err != nil {
		fmt.Println(err)
	}
}

func initClient() {
	conn, err := grpc.Dial("localhost:1234", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	//defer conn.Close()
	client = pb.NewCrosToolRunnerContainerServiceClient(conn)
}

func listContainers() *pb.ListContainersResponse {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	r, err := client.ListContainers(ctx, &pb.ListContainersRequest{IncludeAll: true})
	if err != nil {
		log.Fatalf("could not ListContainers: %v", err)
	}
	log.Println("got containers", r)
	return r
}

func getContainer(name string) *pb.GetContainerResponse {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	r, err := client.GetContainer(ctx, &pb.GetContainerRequest{Name: name})
	if err != nil {
		log.Fatalf("could not GetContainer: %v", err)
	}
	log.Println("got container", r)
	return r
}
