// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bytes"
	"html/template"
	"os"
)

var (
	nginxConfigFilePath = os.Getenv("NGINX_CONFIG_FILE_PATH")
)

func main() {
	data := getNginxConfingurableData()
	buildConfig(data)
}

// buildConfig creates the nginx.conf file.
func buildConfig(data *nginxConfingurableData) {
	tmpl, err := template.New("nginxConf").Parse(nginxTemplate)
	if err != nil {
		panic(err.Error())
	}
	buf := &bytes.Buffer{}
	err = tmpl.Execute(buf, data)
	if err != nil {
		panic(err.Error())
	}
	nginxTmplContent := buf.String()
	f, err := os.Create(nginxConfigFilePath)
	if err != nil {
		panic(err.Error())
	}
	defer f.Close()
	_, err = f.WriteString(nginxTmplContent)
	if err != nil {
		panic(err.Error())
	}
}
