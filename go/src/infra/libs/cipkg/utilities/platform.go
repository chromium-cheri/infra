package utilities

import (
	"fmt"
	"runtime"
	"strings"
)

type PlatformAttribute struct {
	Key string
	Val string
}

type Platform struct {
	os   string
	arch string

	attributes []PlatformAttribute
}

func NewPlatform(os, arch string) *Platform {
	var info Platform
	info.Add("os", os)
	info.Add("arch", arch)
	return &info
}

func CurrentPlatform() *Platform {
	return NewPlatform(runtime.GOOS, runtime.GOARCH)
}

func (p *Platform) Get(key string) string {
	for _, attr := range p.attributes {
		if attr.Key == key {
			return attr.Val
		}
	}
	return ""
}

func (p *Platform) Add(key, val string) {
	switch key {
	case "os":
		p.os = val
	case "arch":
		p.arch = val
	}

	p.attributes = append(p.attributes, PlatformAttribute{
		Key: key,
		Val: val,
	})
}

func (p *Platform) OS() string {
	return p.os
}

func (p *Platform) Arch() string {
	return p.arch
}

func (p *Platform) String() string {
	attrs := make([]string, 0, len(p.attributes))
	for _, attr := range p.attributes {
		attrs = append(attrs, fmt.Sprintf("%s=%s", attr.Key, attr.Val))
	}
	return strings.Join(attrs, ",")
}
