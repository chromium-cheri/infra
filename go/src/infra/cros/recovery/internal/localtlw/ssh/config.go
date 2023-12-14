// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ssh

// Config encapsulates SSH and TLS configuration and provides functionality
// to import an external SSH config.

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"

	"go.chromium.org/luci/common/errors"
)

const (
	defaultSSHConfig = `Host *
  User root
  StrictHostKeyChecking no
  ConnectTimeout 2`
	DefaultPort = 22
)

type HostKeyCallback int

const (
	HostKeyCallbackUnspecified HostKeyCallback = iota
	InsecureIgnoreHostKey
	FixedHostKey
)

type Config interface {
	Load(sshConfigPath string) error
	GetProxy(host string) *Proxy
	GetSSHConfig(host string) (*ssh.ClientConfig, error)
}

type Proxy struct {
	host   string
	config *tls.Config
}

type section struct {
	ciphers            []string
	hostKeyCallback    HostKeyCallback
	hostname           string
	proxy              *Proxy
	timeout            time.Duration
	user               string
	userKnownHostsFile string
}

type hostConfig struct {
	hostRe  []*regexp.Regexp
	section *section
}

type config struct {
	auth        []ssh.AuthMethod
	hostConfigs []*hostConfig
}

// Load imports the given SSH config file.
func (c *config) Load(sshConfigPath string) error {
	f, err := os.Open(sshConfigPath)
	if err != nil {
		return errors.Annotate(err, "load SSH config").Err()
	}
	defer f.Close()
	return c.load(f)
}

// GetProxy returns Proxy structure that contains jump host and TLS channel configuration.
func (c *config) GetProxy(host string) *Proxy {
	if hc := c.getHostConfig(host); hc != nil {
		return hc.section.proxy
	}
	return nil
}

// GetSSHConfig returns a new instance of SSH client configuration.
func (c *config) GetSSHConfig(host string) (*ssh.ClientConfig, error) {
	if host == "" {
		host = "*"
	}
	hc := c.getHostConfig(host)
	hostKeyCallback, err := c.getHostKeyCallback(host, hc)
	if err != nil {
		return nil, errors.Annotate(err, "get SSH config").Err()
	}
	return &ssh.ClientConfig{
		Config: ssh.Config{
			Ciphers: hc.section.ciphers,
		},
		Auth:            c.auth,
		HostKeyCallback: hostKeyCallback,
		Timeout:         hc.section.timeout,
		User:            hc.section.user,
	}, nil
}

func (c *config) load(r io.Reader) error {
	var hc *hostConfig
	var err error
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		tokens := strings.Fields(line)
		if len(tokens) < 2 {
			return fmt.Errorf("load SSH config: invalid SSH configuration %q", line)
		}
		switch tokens[0] {
		case "Host":
			c.addHostConfig(hc)
			if hc, err = newHostConfig(tokens[1:]); err != nil {
				return errors.Annotate(err, "load SSH config").Err()
			}
		default:
			// Currently, only sections separated by Host specifications are supported.
			// Global directives are not supported.
			if hc == nil {
				return fmt.Errorf("load SSH config: unsupported global directive %q", line)
			}
			if err = hc.section.parse(tokens); err != nil {
				return errors.Annotate(err, "load SSH config").Err()
			}
		}
	}
	c.addHostConfig(hc)
	return nil
}

func newHostConfig(expressions []string) (*hostConfig, error) {
	var hostRe []*regexp.Regexp
	r := strings.NewReplacer(".", "\\.", "*", ".+")
	for _, expr := range expressions {
		re, err := regexp.Compile("^" + r.Replace(expr) + "$")
		if err != nil {
			return nil, errors.Annotate(err, "new SSH host config").Err()
		}
		hostRe = append(hostRe, re)
	}
	return &hostConfig{
		hostRe:  hostRe,
		section: &section{},
	}, nil
}

func (c *config) addHostConfig(hc *hostConfig) {
	if hc == nil {
		return
	}
	if len(c.hostConfigs) > 0 {
		c.hostConfigs = append(c.hostConfigs, c.hostConfigs[len(c.hostConfigs)-1])
		c.hostConfigs[len(c.hostConfigs)-2] = hc
	} else {
		c.hostConfigs = append(c.hostConfigs, hc)
	}
}

func (c *config) getHostKeyCallback(host string, hc *hostConfig) (ssh.HostKeyCallback, error) {
	if hc.section.hostKeyCallback == InsecureIgnoreHostKey || hc.section.userKnownHostsFile == os.DevNull {
		return ssh.InsecureIgnoreHostKey(), nil
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, errors.Annotate(err, "get SSH HostKeyCallback").Err()
	}
	r := strings.NewReplacer("%d", homeDir)
	f, err := os.Open(r.Replace(hc.section.userKnownHostsFile))
	if err != nil {
		return nil, errors.Annotate(err, "get SSH HostKeyCallback").Err()
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	var hostKey ssh.PublicKey
	hostname := hc.getHostname(host)
	for scanner.Scan() {
		fields := strings.Split(scanner.Text(), " ")
		if len(fields) != 3 {
			continue
		}
		if strings.Contains(fields[0], hostname) {
			hostKey, _, _, _, err = ssh.ParseAuthorizedKey(scanner.Bytes())
			if err != nil {
				return nil, errors.Annotate(err, "get SSH HostKeyCallback").Err()
			}
			break
		}
	}
	if hostKey == nil {
		return nil, fmt.Errorf("get SSH HostKeyCallback: no hostkey for %s", host)
	}
	return ssh.FixedHostKey(hostKey), nil
}

func (c *config) getHostConfig(host string) *hostConfig {
	for _, hc := range c.hostConfigs {
		for _, re := range hc.hostRe {
			if re.MatchString(host) {
				return hc
			}
		}
	}
	return nil
}

func (hc *hostConfig) getHostname(host string) string {
	if hc == nil {
		return host
	}
	return hc.section.getHostname(host)
}

func (s *section) parse(tokens []string) error {
	switch tokens[0] {
	case "Ciphers":
		s.ciphers = append(s.ciphers, tokens[1:]...)
	case "ConnectTimeout":
		timeout, err := time.ParseDuration(tokens[1] + "s")
		if err != nil {
			return errors.Annotate(err, "parse SSH config").Err()
		}
		s.timeout = timeout
	case "Hostname":
		s.hostname = tokens[1]
		if c := s.proxy.GetConfig(); c != nil && s.hostname != "" {
			c.ServerName = s.getHostname(c.ServerName)
		}
	case "IdentityFile", "IdentitiesOnly":
		// Ignored, as auth logic is implemented with explicitly passed sshKeyPaths.
	case "Port":
		// Ignored, DefaultPort (22) is used.
	case "ProxyCommand":
		if err := s.parseProxyCommand(tokens[1:]); err != nil {
			return errors.Annotate(err, "parse SSH config").Err()
		}
		if c := s.proxy.GetConfig(); c != nil && s.hostname != "" {
			c.ServerName = s.getHostname(c.ServerName)
		}
	case "StrictHostKeyChecking":
		if err := s.parseStrictHostKeyChecking(tokens[1]); err != nil {
			return errors.Annotate(err, "parse SSH config").Err()
		}
	case "User":
		s.user = tokens[1]
	case "UserKnownHostsFile":
		s.userKnownHostsFile = tokens[1]
	default:
		fmt.Printf("ssh parse: skipped configuration directive %q\n", strings.Join(tokens[:], " "))
	}
	return nil
}

func (s *section) parseProxyCommand(tokens []string) error {
	if len(tokens) > 2 && tokens[0] == "openssl" && tokens[1] == "s_client" {
		s.proxy = &Proxy{
			config: &tls.Config{},
		}
		var readValue bool
		for i := 2; i < len(tokens); i++ {
			if t := tokens[i]; t[0] == '-' {
				switch t {
				case "-CAfile", "-connect", "-servername":
					readValue = true
				case "-verify_return_error":
					s.proxy.config.InsecureSkipVerify = false
				}
				continue
			}
			if readValue {
				switch key, value := tokens[i-1], tokens[i]; key {
				case "-CAfile":
					pem, err := os.ReadFile(value)
					if err != nil {
						return errors.Annotate(err, "parse SSH ProxyCommand").Err()
					}
					rootCAs := x509.NewCertPool()
					if ok := rootCAs.AppendCertsFromPEM(pem); !ok {
						return errors.Annotate(err, "parse SSH ProxyCommand").Err()
					}
					s.proxy.config.RootCAs = rootCAs
				case "-connect":
					s.proxy.host = value
				case "-servername":
					s.proxy.config.ServerName = value
				}
				readValue = false
			}
		}
		return nil
	}
	return fmt.Errorf("parse SSH ProxyCommand: unsupported command %q", strings.Join(tokens[:], " "))
}

func (s *section) parseStrictHostKeyChecking(value string) error {
	switch value {
	case "no", "off":
		s.hostKeyCallback = InsecureIgnoreHostKey
	case "yes":
		s.hostKeyCallback = FixedHostKey
	default:
		return fmt.Errorf("parse SSH StrictHostKeyChecking: unsupported value %q", value)
	}
	return nil
}

func (s *section) getHostname(host string) string {
	if s.hostname == "" || host == "" {
		return host
	}
	r := strings.NewReplacer("%h", host)
	return r.Replace(s.hostname)
}

// GetHostname returns jump hostname.
func (p *Proxy) GetHostname() string {
	if p == nil {
		return ""
	}
	return p.host
}

// GetConfig returns TLS configuration.
func (p *Proxy) GetConfig() *tls.Config {
	if p == nil {
		return nil
	}
	return p.config
}

// NewConfig creates a new instance of Config structure and populates it with
// the given SSH config.
func NewConfig(sshConfig string, keyPaths []string) (Config, error) {
	keySigners := getKeySigners(keyPaths)
	c := &config{
		auth: []ssh.AuthMethod{ssh.PublicKeys(keySigners...)},
	}
	if err := c.load(strings.NewReader(sshConfig)); err != nil {
		return nil, errors.Annotate(err, "new config").Err()
	}
	return c, nil
}

// NewDefaultConfig creates a new instance of Config structure and populates it
// with the default SSH config.
func NewDefaultConfig(keyPaths []string) (Config, error) {
	return NewConfig(defaultSSHConfig, keyPaths)
}
