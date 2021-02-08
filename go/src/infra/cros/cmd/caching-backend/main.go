// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command common-tls implements the shared high level test lab services (TLS) API.
// This depends on a separate implementation of the low level TLS wiring API.
package main

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"os"
)

func main() {
	data, err := getNginxConfingurableData()
	if err != nil {
		panic("Something went wrong")
	}
	buildConfig(data)
}

func buildConfig(data *nginxConfingurableData) {
	tmpl, err := template.New("nginxConf").Parse(nginxTemplate)
	if err != nil {
		panic(err)
	}
	buf := &bytes.Buffer{}
	err = tmpl.Execute(buf, data)
	if err != nil {
		panic(err)
	}
	nginxTmplContent := buf.String()

	f, err := os.Create("/tmp/nginx_conf_storage/nginx.conf")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	_, err2 := f.WriteString(nginxTmplContent)
	if err2 != nil {
		log.Fatal(err2)
	}
	fmt.Println("done")
}
