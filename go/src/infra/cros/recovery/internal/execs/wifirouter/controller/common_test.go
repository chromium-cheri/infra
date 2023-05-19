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
