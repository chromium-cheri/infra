// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testmetrics

import (
	"strings"

	"go.chromium.org/luci/common/errors"
)

func parseStanza(filter string) (string, string, error) {
	var terms []string
	if strings.Contains(filter, "=") {
		terms = strings.Split(filter, "=")
		if len(terms) != 2 {
			return "", "", errors.Reason("Received a bad filter term %s", filter).Err()
		}
		return strings.TrimSpace(terms[0]), strings.TrimSpace(terms[1]), nil
	} else if strings.Contains(filter, "~") {
		terms = strings.Split(filter, "~")
		if len(terms) != 2 {
			return "", "", errors.Reason("Received a bad filter term %s", filter).Err()
		}
		return strings.TrimSpace(terms[0]) + "_regex", strings.TrimSpace(terms[1]), nil
	}
	return "", "", errors.Reason("Received a bad filter term %s", filter).Err()
}

func AddFilterStringParameters(filter string, parameters map[string]interface{}) error {
	stanzas := strings.Split(filter, "&&")
	for _, stanza := range stanzas {
		if stanza == "" {
			continue
		}
		key, value, err := parseStanza(stanza)
		if err != nil {
			return err
		}
		parameters[key] = value
	}
	return nil
}
