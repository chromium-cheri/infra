// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ssh

import (
	"crypto/tls"
	"reflect"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
	"golang.org/x/crypto/ssh"
)

func TestFromSSHConfig(t *testing.T) {
	t.Parallel()

	Convey("FromSSHConfig", t, func() {
		Convey("Default host directive", func() {
			sshConfig := `Host *`
			c, err := FromSSHConfig(sshConfig, nil)

			So(err, ShouldBeNil)
			Convey("Returns SSH client config for empty hostname", func() {
				clientConfig := c.GetSSHConfig("")
				So(clientConfig, ShouldNotBeNil)
				So(clientConfig.Auth, ShouldEqual, c.(*config).auth)
				So(reflect.TypeOf(clientConfig.HostKeyCallback), ShouldEqual, reflect.TypeOf(ssh.InsecureIgnoreHostKey()))
				So(clientConfig.Timeout, ShouldBeZeroValue)
				So(clientConfig.User, ShouldBeEmpty)
			})
			Convey("Returns SSH client config for non-empty hostname", func() {
				clientConfig := c.GetSSHConfig("anyHostname")
				So(clientConfig, ShouldNotBeNil)
				So(clientConfig.Auth, ShouldEqual, c.(*config).auth)
				So(reflect.TypeOf(clientConfig.HostKeyCallback), ShouldEqual, reflect.TypeOf(ssh.InsecureIgnoreHostKey()))
				So(clientConfig.Timeout, ShouldBeZeroValue)
				So(clientConfig.User, ShouldBeEmpty)
			})
		})
		Convey("Restricted host directive", func() {
			sshConfig := `Host cr-*`
			c, err := FromSSHConfig(sshConfig, nil)

			So(err, ShouldBeNil)
			Convey("Returns nil for empty hostname", func() {
				So(c.GetSSHConfig(""), ShouldBeNil)
			})
			Convey("Returns nil for non-matching hostname", func() {
				So(c.GetSSHConfig("anyHostname"), ShouldBeNil)
			})
			Convey("Returns SSH client config for matching hostname", func() {
				clientConfig := c.GetSSHConfig("cr-anyHostname")
				So(clientConfig, ShouldNotBeNil)
				So(clientConfig.Auth, ShouldEqual, c.(*config).auth)
				So(reflect.TypeOf(clientConfig.HostKeyCallback), ShouldEqual, reflect.TypeOf(ssh.InsecureIgnoreHostKey()))
				So(clientConfig.Timeout, ShouldBeZeroValue)
				So(clientConfig.User, ShouldBeEmpty)
			})
		})
		Convey("SSH config with no Proxy command", func() {
			sshConfig := `Host *
	User root
	StrictHostKeyChecking no
  Ciphers 3des-cbc blowfish-cbc cast128-cbc
	ConnectTimeout 2`
			c, err := FromSSHConfig(sshConfig, nil)

			So(err, ShouldBeNil)
			Convey("Returns SSH client config with populated values", func() {
				clientConfig := c.GetSSHConfig("")
				So(clientConfig, ShouldNotBeNil)
				So(clientConfig.Auth, ShouldEqual, c.(*config).auth)
				So(reflect.TypeOf(clientConfig.HostKeyCallback), ShouldEqual, reflect.TypeOf(ssh.InsecureIgnoreHostKey()))
				So(clientConfig.Ciphers, ShouldEqual, []string{"3des-cbc", "blowfish-cbc", "cast128-cbc"})
				So(clientConfig.Timeout, ShouldEqual, 2*time.Second)
				So(clientConfig.User, ShouldEqual, "root")
			})
			Convey("Returns nil ProxyConfig", func() {
				So(c.GetProxy(""), ShouldBeNil)
			})
		})
		Convey("SSH config with Proxy command", func() {
			sshConfig := `Host *
  Hostname %h.google.com
  ProxyCommand openssl s_client -connect 1.2.3.4:443 -servername %h`
			c, err := FromSSHConfig(sshConfig, nil)

			So(err, ShouldBeNil)
			Convey("Returns SSH client config", func() {
				clientConfig := c.GetSSHConfig("")
				So(clientConfig, ShouldNotBeNil)
				So(clientConfig.Auth, ShouldEqual, c.(*config).auth)
				So(reflect.TypeOf(clientConfig.HostKeyCallback), ShouldEqual, reflect.TypeOf(ssh.InsecureIgnoreHostKey()))
			})
			Convey("Returns ProxyConfig", func() {
				proxyConfig := c.GetProxy("test")
				So(proxyConfig, ShouldNotBeNil)
				So(proxyConfig.GetAddr(), ShouldEqual, "1.2.3.4:443")
				So(proxyConfig.GetConfig(), ShouldResemble, &tls.Config{
					ServerName: "test.google.com",
				})
			})
		})
	})
}

func TestFromClientConfig(t *testing.T) {
	t.Parallel()
	Convey("FromClientConfig", t, func() {
		originalClientConfig := &ssh.ClientConfig{
			Config: ssh.Config{
				Ciphers: []string{"aes128-ctr"},
			},
			Timeout: 5 * time.Second,
			User:    "user",
		}
		c, err := FromClientConfig(originalClientConfig, nil)
		So(err, ShouldBeNil)
		Convey("Returns SSH client config with populated values", func() {
			clientConfig := c.GetSSHConfig("")
			So(clientConfig, ShouldNotBeNil)
			So(clientConfig.Auth, ShouldEqual, c.(*config).auth)
			So(reflect.TypeOf(clientConfig.HostKeyCallback), ShouldEqual, reflect.TypeOf(ssh.InsecureIgnoreHostKey()))
			So(clientConfig.Ciphers, ShouldEqual, []string{"aes128-ctr"})
			So(clientConfig.Timeout, ShouldEqual, 5*time.Second)
			So(clientConfig.User, ShouldEqual, "user")
		})
		Convey("Returns nil ProxyConfig", func() {
			So(c.GetProxy(""), ShouldBeNil)
		})
	})
}

func TestNewDefaultConfig(t *testing.T) {
	t.Parallel()
	Convey("NewDefaultConfig", t, func() {
		c, err := NewDefaultConfig(nil)
		So(err, ShouldBeNil)
		Convey("Returns default SSH client config", func() {
			clientConfig := c.GetSSHConfig("")
			So(reflect.TypeOf(clientConfig.HostKeyCallback), ShouldEqual, reflect.TypeOf(ssh.InsecureIgnoreHostKey()))
			So(clientConfig.Timeout, ShouldEqual, 2*time.Second)
			So(clientConfig.User, ShouldEqual, "root")
		})
		Convey("Returns nil ProxyConfig", func() {
			So(c.GetProxy(""), ShouldBeNil)
		})
	})
}
