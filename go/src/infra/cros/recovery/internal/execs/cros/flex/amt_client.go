// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package flex

import (
	"fmt"
)

const (
	addressingUri = "http://schemas.xmlsoap.org/ws/2004/08/addressing"
	anonymousUri = "http://schemas.xmlsoap.org/ws/2004/08/addressing/role/anonymous"
	schemaBase = "http://schemas.dmtf.org/wbem/wscim/1/cim-schema/2"
	soapEnvelope = "http://www.w3.org/2003/05/soap-envelope"
        wsmanXsd = "http://schemas.dmtf.org/wbem/wsman/1/wsman.xsd"
)

type Client struct {
	uri, username, password string
}

func NewClient(hostname string, username string, password string) Client {
	protocol := "http"
	port := 16992
	path := "/wsman"

	uri := fmt.Sprintf("%s://%s:%d%s", protocol, hostname, port, path)

	return Client{uri, username, password}
}
