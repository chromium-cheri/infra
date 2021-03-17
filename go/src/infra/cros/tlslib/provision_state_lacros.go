// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tlslib

import (
	"context"
	"encoding/json"
	"fmt"
	"path"
	"strings"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"golang.org/x/crypto/ssh"
)

const (
	componentsPath         = "/var/lib/imageloader"
	hashtreeFileName       = "hashtree"
	lacrosComponentName    = "lacros"
	lacrosGsImage          = "lacros_compressed.squash"
	lacrosGsMetadataJSON   = "metadata.json"
	lacrosImage            = "image.squash"
	lastestVersionFileName = "latest-version"
	manifestFileName       = "imageloader.json"
	tableFileName          = "table"
)

type lacrosMetadataJSON struct {
	Content struct {
		Version string `json:"version"`
	} `json:"content"`
}

type provisionLacrosState struct {
	s            *Server
	c            *ssh.Client
	dutName      string
	gsPathPrefix string
	metadata     lacrosMetadataJSON
}

func newProvisionLacrosState(s *Server, req *tls.ProvisionLacrosRequest) (*provisionLacrosState, error) {
	p := &provisionLacrosState{
		s:       s,
		dutName: req.Name,
	}

	// Verify the incoming request path oneof is valid.
	switch t := req.GetImage().GetPathOneof().(type) {
	case *tls.ProvisionLacrosRequest_LacrosImage_GsPathPrefix:
		p.gsPathPrefix = req.GetImage().GetGsPathPrefix()
	default:
		return nil, fmt.Errorf("newProvisionStateLacros: unsupported ImagePathOneof in ProvisionLacrosRequest, %T", t)
	}

	return p, nil
}

func (p *provisionLacrosState) connect(ctx context.Context, addr string) (func(), error) {
	c, err := p.s.clientPool.GetContext(ctx, addr)
	if err != nil {
		return nil, fmt.Errorf("connect: DUT unreachable, %s", err)
	}

	p.c = c
	disconnect := func(c *ssh.Client) func() {
		return func() {
			p.s.clientPool.Put(addr, c)
		}
	}(p.c)
	return disconnect, nil
}

func (p *provisionLacrosState) provisionLacros(ctx context.Context) error {
	if err := p.extractLacrosMetadataJSON(ctx); err != nil {
		return fmt.Errorf("provisionLacros: failed to extract Lacros metadata.json, %s", err)
	}

	// Download Lacros as a component.
	lacrosGsImagePath := path.Join(p.gsPathPrefix, lacrosGsImage)
	url, err := p.s.cacheForDut(ctx, lacrosGsImagePath, p.dutName)
	if err != nil {
		return fmt.Errorf("provisionLacros: failed to CacheForDut, %s", err)
	}
	lacrosRootComponentPath := path.Join(componentsPath, lacrosComponentName)
	lacrosComponentPath := path.Join(lacrosRootComponentPath, p.metadata.Content.Version)
	lacrosImagePath := path.Join(lacrosComponentPath, lacrosImage)
	if err := runCmd(p.c, fmt.Sprintf("mkdir -p %s && curl %s --output %s", lacrosComponentPath, url, lacrosImagePath)); err != nil {
		return fmt.Errorf("provisionLacros: failed to install Lacros image from %s, %s", lacrosGsImagePath, err)
	}

	// Get the Lacros image block count.
	lacrosBlocks, err := runCmdOutput(p.c, "echo \"($(stat -c%s "+lacrosImagePath+") + 4096 - 1) / 4096\" | bc")
	if err != nil {
		return fmt.Errorf("provisionLacros: failed to get Lacros squashfs blocks count, %s", err)
	}
	lacrosBlocks = strings.TrimSpace(lacrosBlocks)

	// Generate the verity (hashtree and table) from Lacros squashfs.
	lacrosHashtreePath := path.Join(lacrosComponentPath, hashtreeFileName)
	lacrosTablePath := path.Join(lacrosComponentPath, tableFileName)
	if err := runCmd(p.c,
		fmt.Sprintf("verity mode=create alg=sha256 payload=%s payload_blocks=%s hashtree=%s salt=random > %s",
			lacrosImagePath, lacrosBlocks, lacrosHashtreePath, lacrosTablePath)); err != nil {
		return fmt.Errorf("provisionLacros: failed to generate verity for Lacros image, %s", err)
	}

	// Append the hashtree (merkle tree) onto the end of the Lacros squashfs.
	if err := runCmd(p.c, fmt.Sprintf("cat %s >> %s", lacrosHashtreePath, lacrosImagePath)); err != nil {
		return fmt.Errorf("provisionLacros: failed to append hashtree to Lacros image, %s", err)
	}

	// Get the Lacros image hash. (Must be after appending the hashtree)
	lacrosImageHash, err := runCmdOutput(p.c, fmt.Sprintf("sha256sum %s | cut -d' ' -f1", lacrosImagePath))
	if err != nil {
		return fmt.Errorf("provisionLacros: failed to get Lacros image hash, %s", err)
	}
	lacrosImageHash = strings.TrimSpace(lacrosImageHash)

	// Get the Lacros table hash.
	lacrosTableHash, err := runCmdOutput(p.c, fmt.Sprintf("sha256sum %s | cut -d' ' -f1", lacrosTablePath))
	if err != nil {
		return fmt.Errorf("provisionLacros: failed to get Lacros table hash, %s", err)
	}
	lacrosTableHash = strings.TrimSpace(lacrosTableHash)

	// Create the Lacros manifest file.
	lacrosManifestJSON, err := json.MarshalIndent(struct {
		ManifestVersion int    `json:"manifest-version"`
		FsType          string `json:"fs-type"`
		Version         string `json:"version"`
		ImageSha256Hash string `json:"image-sha256-hash"`
		TableSha256Hash string `json:"table-sha256-hash"`
	}{
		ManifestVersion: 1,
		FsType:          "squashfs",
		Version:         p.metadata.Content.Version,
		ImageSha256Hash: lacrosImageHash,
		TableSha256Hash: lacrosTableHash,
	}, "", "  ")
	if err != nil {
		return fmt.Errorf("provisionLacros: failed to Marshal Lacros manifest json, %s", err)
	}
	lacrosManifestPath := path.Join(lacrosComponentPath, manifestFileName)
	if err := runCmd(p.c, fmt.Sprintf("echo '%s' > %s", lacrosManifestJSON, lacrosManifestPath)); err != nil {
		return fmt.Errorf("provisionLacros: failed to write Lacros manifest json to DUT, %s", err)
	}

	// Write the Lacros version to the latest-version file.
	lacrosLastestVersionPath := path.Join(lacrosRootComponentPath, lastestVersionFileName)
	if err := runCmd(p.c, fmt.Sprintf("echo -n %s > %s", p.metadata.Content.Version, lacrosLastestVersionPath)); err != nil {
		return fmt.Errorf("provisionLacros: failed to write Lacros version to latest-version file, %s", err)
	}

	return nil
}

func (p *provisionLacrosState) extractLacrosMetadataJSON(ctx context.Context) error {
	lacrosGsMetadataJSONPath := path.Join(p.gsPathPrefix, lacrosGsMetadataJSON)
	url, err := p.s.cacheForDut(ctx, lacrosGsMetadataJSONPath, p.dutName)
	if err != nil {
		return fmt.Errorf("extractMetadataJSON: failed to CacheForDut Lacros metadata.json, %s", err)
	}
	metadataJSONStr, err := runCmdOutput(p.c, fmt.Sprintf("curl -s %s", url))
	if err != nil {
		return fmt.Errorf("extractMetadataJSON: failed to read Lacros metadata.json, %s", err)
	}
	metadataJSON := lacrosMetadataJSON{}
	if err := json.Unmarshal([]byte(metadataJSONStr), &metadataJSON); err != nil {
		return fmt.Errorf("extractMetadataJSON: failed to unmarshal Lacros metadata.json, %s", err)
	}
	p.metadata = metadataJSON
	return nil
}
