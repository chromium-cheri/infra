// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"reflect"
	"testing"

	"github.com/golang/mock/gomock"
	"infra/cros/recovery/internal/execs/wifirouter/controller/mocks"
	"infra/cros/recovery/tlw"
)

func Test_chromeOSReleaseVersion_String(t *testing.T) {
	tests := []struct {
		name string
		v    chromeOSReleaseVersion
		want string
	}{
		{
			"empty list",
			[]int{},
			"",
		},
		{
			"nil list",
			nil,
			"",
		},
		{
			"single",
			[]int{123},
			"123",
		},
		{
			"normal",
			[]int{123, 456, 789},
			"123.456.789",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v.String(); got != tt.want {
				t.Errorf("String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_isChromeOSReleaseVersionLessThan(t *testing.T) {
	type args struct {
		a chromeOSReleaseVersion
		b chromeOSReleaseVersion
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			"same value - nil",
			args{
				nil, nil,
			},
			false,
		},
		{
			"same value - normal",
			args{
				[]int{123, 456, 789},
				[]int{123, 456, 789},
			},
			false,
		},
		{
			"first is less",
			args{
				[]int{122, 456, 789},
				[]int{123, 456, 789},
			},
			true,
		},
		{
			"second is less",
			args{
				[]int{123, 454, 789},
				[]int{123, 456, 789},
			},
			true,
		},
		{
			"second is greater",
			args{
				[]int{123, 457, 789},
				[]int{123, 456, 789},
			},
			false,
		},
		{
			"b has more parts",
			args{
				[]int{123, 456},
				[]int{123, 456, 789},
			},
			true,
		},
		{
			"b has less parts",
			args{
				[]int{123, 456},
				[]int{123},
			},
			false,
		},
		{
			"second is less, b has more parts",
			args{
				[]int{123, 454},
				[]int{123, 456, 789},
			},
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isChromeOSReleaseVersionLessThan(tt.args.a, tt.args.b); got != tt.want {
				t.Errorf("isChromeOSReleaseVersionLessThan() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_parseChromeOSReleaseVersion(t *testing.T) {
	type args struct {
		version string
	}
	tests := []struct {
		name    string
		args    args
		want    chromeOSReleaseVersion
		wantErr bool
	}{
		{
			"empty string",
			args{
				"",
			},
			nil,
			true,
		},
		{
			"non-integer string",
			args{
				"abc",
			},
			nil,
			true,
		},
		{
			"non-integer string in one part",
			args{
				"123.abc.456",
			},
			nil,
			true,
		},
		{
			"single part",
			args{
				"123",
			},
			[]int{123},
			false,
		},
		{
			"3 parts (normal)",
			args{
				"123.456.789",
			},
			[]int{123, 456, 789},
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseChromeOSReleaseVersion(tt.args.version)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseChromeOSReleaseVersion() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseChromeOSReleaseVersion() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_remoteFileContentsMatch(t *testing.T) {
	type args struct {
		remoteFilePath       string
		matchRegex           string
		expectFileExistsCall bool
		mockFileExistsResult bool
		expectCatFileCall    bool
		mockCatFileResult    string
	}
	tests := []struct {
		name    string
		args    args
		want    bool
		wantErr bool
	}{
		{
			"file does not exist",
			args{
				"some_file.txt",
				"",
				true,
				false,
				false,
				"",
			},
			false,
			false,
		},
		{
			"bad regex",
			args{
				"some_file.txt",
				"???",
				true,
				true,
				false,
				"",
			},
			false,
			true,
		},
		{
			"empty file matches simple regex",
			args{
				"some_file.txt",
				".*",
				true,
				true,
				true,
				"",
			},
			true,
			false,
		},
		{
			"gale match regex",
			args{
				lsbReleaseFilePath,
				lsbReleaseMatchIfGale,
				true,
				true,
				true,
				"SOME_VALUE=\nCHROMEOS_RELEASE_BOARD=gale\nOTHER_VALUE=asd\n",
			},
			true,
			false,
		},
		{
			"openwrt match regex",
			args{
				deviceInfoFilePath,
				deviceInfoMatchIfOpenWrt,
				true,
				true,
				true,
				"SOME_VALUE=\nDEVICE_MANUFACTURER='OpenWrt'\nOTHER_VALUE=asd\n",
			},
			true,
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mockHost := mocks.NewMockApHostAccess(ctrl)
			if tt.args.expectFileExistsCall {
				mockHost.EXPECT().
					FileExists(gomock.Any(), gomock.Eq(tt.args.remoteFilePath)).
					Return(tt.args.mockFileExistsResult, nil)
			}
			if tt.args.expectCatFileCall {
				mockHost.EXPECT().
					CatFile(gomock.Any(), gomock.Eq(tt.args.remoteFilePath)).
					Return(tt.args.mockCatFileResult, nil)
			}
			got, err := remoteFileContentsMatch(context.Background(), mockHost, tt.args.remoteFilePath, tt.args.matchRegex)
			if (err != nil) != tt.wantErr {
				t.Errorf("remoteFileContentsMatch() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("remoteFileContentsMatch() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_replaceInvalidAPFeatures(t *testing.T) {
	tests := []struct {
		name            string
		featuresInitial []tlw.APFeature
		featuresAfter   []tlw.APFeature
	}{
		{
			"empty list",
			[]tlw.APFeature{},
			[]tlw.APFeature{},
		},
		{
			"all valid",
			[]tlw.APFeature{
				tlw.APFeature_AP_FEATURE_IEEE_802_11_AC,
				tlw.APFeature_AP_FEATURE_IEEE_802_11_AX,
			},
			[]tlw.APFeature{
				tlw.APFeature_AP_FEATURE_IEEE_802_11_AC,
				tlw.APFeature_AP_FEATURE_IEEE_802_11_AX,
			},
		},
		{
			"single invalid",
			[]tlw.APFeature{
				-1,
			},
			[]tlw.APFeature{
				tlw.APFeature_AP_FEATURE_INVALID,
			},
		},
		{
			"mixed valid and invalid",
			[]tlw.APFeature{
				tlw.APFeature_AP_FEATURE_IEEE_802_11_AC,
				1234124,
				tlw.APFeature_AP_FEATURE_IEEE_802_11_AX,
				-1,
				-254,
			},
			[]tlw.APFeature{
				tlw.APFeature_AP_FEATURE_IEEE_802_11_AC,
				tlw.APFeature_AP_FEATURE_INVALID,
				tlw.APFeature_AP_FEATURE_IEEE_802_11_AX,
				tlw.APFeature_AP_FEATURE_INVALID,
				tlw.APFeature_AP_FEATURE_INVALID,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			replaceInvalidAPFeatures(tt.featuresInitial)
			if !reflect.DeepEqual(tt.featuresInitial, tt.featuresAfter) {
				t.Errorf("replaceInvalidAPFeatures() got = %v, want %v", tt.featuresInitial, tt.featuresAfter)
			}
		})
	}
}
