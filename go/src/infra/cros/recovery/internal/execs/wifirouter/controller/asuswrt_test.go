// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"reflect"
	"testing"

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
			[]tlw.APFeature{
				tlw.APFeature_AP_FEATURE_UNKNOWN,
			},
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

//
//func TestAsusWrtAPController_FetchAsusModel(t *testing.T) {
//	type fields struct {
//		log            logger.Logger
//		host           ApHostAccess
//		wifiRouterHost *tlw.WifiRouterHost
//		state          *tlw.AsusWrtAPControllerState
//	}
//	type args struct {
//		ctx context.Context
//	}
//	tests := []struct {
//		name    string
//		fields  fields
//		args    args
//		wantErr bool
//	}{
//		// TODO: Add test cases.
//	}
//	for _, tt := range tests {
//		t.Run(tt.name, func(t *testing.T) {
//			c := &AsusWrtAPController{
//				log:            tt.fields.log,
//				host:           tt.fields.host,
//				wifiRouterHost: tt.fields.wifiRouterHost,
//				state:          tt.fields.state,
//			}
//			if err := c.FetchAsusModel(tt.args.ctx); (err != nil) != tt.wantErr {
//				t.Errorf("FetchAsusModel() error = %v, wantErr %v", err, tt.wantErr)
//			}
//		})
//	}
//}
//
//func TestAsusWrtAPController_Log(t *testing.T) {
//	type fields struct {
//		log            logger.Logger
//		host           ApHostAccess
//		wifiRouterHost *tlw.WifiRouterHost
//		state          *tlw.AsusWrtAPControllerState
//	}
//	tests := []struct {
//		name   string
//		fields fields
//		want   logger.Logger
//	}{
//		// TODO: Add test cases.
//	}
//	for _, tt := range tests {
//		t.Run(tt.name, func(t *testing.T) {
//			c := &AsusWrtAPController{
//				log:            tt.fields.log,
//				host:           tt.fields.host,
//				wifiRouterHost: tt.fields.wifiRouterHost,
//				state:          tt.fields.state,
//			}
//			if got := c.Log(); !reflect.DeepEqual(got, tt.want) {
//				t.Errorf("Log() = %v, want %v", got, tt.want)
//			}
//		})
//	}
//}
//
//func TestAsusWrtAPController_Model(t *testing.T) {
//	type fields struct {
//		log            logger.Logger
//		host           ApHostAccess
//		wifiRouterHost *tlw.WifiRouterHost
//		state          *tlw.AsusWrtAPControllerState
//	}
//	tests := []struct {
//		name    string
//		fields  fields
//		want    string
//		wantErr bool
//	}{
//		// TODO: Add test cases.
//	}
//	for _, tt := range tests {
//		t.Run(tt.name, func(t *testing.T) {
//			c := &AsusWrtAPController{
//				log:            tt.fields.log,
//				host:           tt.fields.host,
//				wifiRouterHost: tt.fields.wifiRouterHost,
//				state:          tt.fields.state,
//			}
//			got, err := c.Model()
//			if (err != nil) != tt.wantErr {
//				t.Errorf("Model() error = %v, wantErr %v", err, tt.wantErr)
//				return
//			}
//			if got != tt.want {
//				t.Errorf("Model() got = %v, want %v", got, tt.want)
//			}
//		})
//	}
//}
//
//func TestAsusWrtAPController_Reboot(t *testing.T) {
//	type fields struct {
//		log            logger.Logger
//		host           ApHostAccess
//		wifiRouterHost *tlw.WifiRouterHost
//		state          *tlw.AsusWrtAPControllerState
//	}
//	type args struct {
//		ctx context.Context
//	}
//	tests := []struct {
//		name    string
//		fields  fields
//		args    args
//		wantErr bool
//	}{
//		// TODO: Add test cases.
//	}
//	for _, tt := range tests {
//		t.Run(tt.name, func(t *testing.T) {
//			c := &AsusWrtAPController{
//				log:            tt.fields.log,
//				host:           tt.fields.host,
//				wifiRouterHost: tt.fields.wifiRouterHost,
//				state:          tt.fields.state,
//			}
//			if err := c.Reboot(tt.args.ctx); (err != nil) != tt.wantErr {
//				t.Errorf("Reboot() error = %v, wantErr %v", err, tt.wantErr)
//			}
//		})
//	}
//}
//
//func TestAsusWrtAPController_WifiRouterHost(t *testing.T) {
//	type fields struct {
//		log            logger.Logger
//		host           ApHostAccess
//		wifiRouterHost *tlw.WifiRouterHost
//		state          *tlw.AsusWrtAPControllerState
//	}
//	tests := []struct {
//		name   string
//		fields fields
//		want   *tlw.WifiRouterHost
//	}{
//		// TODO: Add test cases.
//	}
//	for _, tt := range tests {
//		t.Run(tt.name, func(t *testing.T) {
//			c := &AsusWrtAPController{
//				log:            tt.fields.log,
//				host:           tt.fields.host,
//				wifiRouterHost: tt.fields.wifiRouterHost,
//				state:          tt.fields.state,
//			}
//			if got := c.WifiRouterHost(); !reflect.DeepEqual(got, tt.want) {
//				t.Errorf("WifiRouterHost() = %v, want %v", got, tt.want)
//			}
//		})
//	}
//}
//
//func Test_hostIsAsusWrtAP(t *testing.T) {
//	type args struct {
//		ctx        context.Context
//		log        logger.Logger
//		hostAccess tlw.Access
//	}
//	tests := []struct {
//		name    string
//		args    args
//		want    bool
//		wantErr bool
//	}{
//		// TODO: Add test cases.
//	}
//	for _, tt := range tests {
//		t.Run(tt.name, func(t *testing.T) {
//			got, err := hostIsAsusWrtAP(tt.args.ctx, tt.args.log, tt.args.hostAccess)
//			if (err != nil) != tt.wantErr {
//				t.Errorf("hostIsAsusWrtAP() error = %v, wantErr %v", err, tt.wantErr)
//				return
//			}
//			if got != tt.want {
//				t.Errorf("hostIsAsusWrtAP() got = %v, want %v", got, tt.want)
//			}
//		})
//	}
//}
//
//func Test_hostRunNvramShowForKey(t *testing.T) {
//	type args struct {
//		ctx      context.Context
//		host     ApHostAccess
//		nvramKey string
//	}
//	tests := []struct {
//		name    string
//		args    args
//		want    string
//		wantErr bool
//	}{
//		// TODO: Add test cases.
//	}
//	for _, tt := range tests {
//		t.Run(tt.name, func(t *testing.T) {
//			got, err := hostRunNvramShowForKey(tt.args.ctx, tt.args.host, tt.args.nvramKey)
//			if (err != nil) != tt.wantErr {
//				t.Errorf("hostRunNvramShowForKey() error = %v, wantErr %v", err, tt.wantErr)
//				return
//			}
//			if got != tt.want {
//				t.Errorf("hostRunNvramShowForKey() got = %v, want %v", got, tt.want)
//			}
//		})
//	}
//}
//
//func Test_newAsusWrtAPController(t *testing.T) {
//	type args struct {
//		log            logger.Logger
//		hostAccess     tlw.Access
//		wifiRouterHost *tlw.WifiRouterHost
//		state          *tlw.AsusWrtAPControllerState
//	}
//	tests := []struct {
//		name string
//		args args
//		want *AsusWrtAPController
//	}{
//		// TODO: Add test cases.
//	}
//	for _, tt := range tests {
//		t.Run(tt.name, func(t *testing.T) {
//			if got := newAsusWrtAPController(tt.args.log, tt.args.hostAccess, tt.args.wifiRouterHost, tt.args.state); !reflect.DeepEqual(got, tt.want) {
//				t.Errorf("newAsusWrtAPController() = %v, want %v", got, tt.want)
//			}
//		})
//	}
//}
