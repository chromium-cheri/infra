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

func TestAsusWrtAPController_Features(t *testing.T) {
	type fields struct {
		state *tlw.AsusWrtAPControllerState
	}
	tests := []struct {
		name    string
		fields  fields
		want    []tlw.APFeature
		wantErr bool
	}{
		{
			"no state",
			fields{},
			nil,
			true,
		},
		{
			"no model",
			fields{
				state: &tlw.AsusWrtAPControllerState{},
			},
			nil,
			true,
		},
		{
			"no features for model",
			fields{
				state: &tlw.AsusWrtAPControllerState{
					AsusModel: "fake model name",
				},
			},
			[]tlw.APFeature{
				tlw.APFeature_AP_FEATURE_UNKNOWN,
			},
			false,
		},
		{
			"got features for model",
			fields{
				state: &tlw.AsusWrtAPControllerState{
					AsusModel: "RT-AX92U",
				},
			},
			asuswrtModelToFeatures["RT-AX92U"],
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &AsusWrtAPController{
				state: tt.fields.state,
			}
			got, err := c.Features()
			if (err != nil) != tt.wantErr {
				t.Errorf("Features() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Features() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_hostRunNvramShowForKey(t *testing.T) {
	type args struct {
		nvramKey              string
		mockNvramShowExitCode int32
		mockNvramShowStdout   string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			"non-zero exit code",
			args{
				"anything",
				1,
				"",
			},
			"",
			true,
		},
		{
			"key not in response",
			args{
				"anything",
				0,
				"",
			},
			"",
			true,
		},
		{
			"key in response",
			args{
				"some_key",
				0,
				"some_key=abc",
			},
			"abc",
			false,
		},
		{
			"correct key parsed",
			args{
				"some_key",
				0,
				"otherkey=\nanother=asdsd\nmore=some_key\nsome_key=abc\nfoo=bar",
			},
			"abc",
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mockApHostAccess := mocks.NewMockApHostAccess(ctrl)
			mockApHostAccess.
				EXPECT().
				Run(gomock.Any(), gomock.Any()).
				Return(&tlw.RunResult{
					ExitCode: tt.args.mockNvramShowExitCode,
					Stdout:   tt.args.mockNvramShowStdout,
				})
			got, err := hostRunNvramShowForKey(context.Background(), mockApHostAccess, tt.args.nvramKey)
			if (err != nil) != tt.wantErr {
				t.Errorf("hostRunNvramShowForKey() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("hostRunNvramShowForKey() got = %v, want %v", got, tt.want)
			}
		})
	}
}
