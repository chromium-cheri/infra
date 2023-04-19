// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package sheet

import (
	"context"
	"net/http"

	"go.chromium.org/luci/common/errors"
	"google.golang.org/api/sheets/v4"
)

// Client consists of resources needed for querying gitiles and gerrit.
type Client struct {
	ss *sheets.Service
}

// ClientInterface is the public API of a Google spreadsheet client git client
type ClientInterface interface {
	Get(ctx context.Context, sheetID string, ranges []string) (*sheets.Spreadsheet, error)
	UpdateValue(ctx context.Context, sheetID, rangeID string, rb *sheets.ValueRange) error
	GetValue(ctx context.Context, spreadsheetID, rangeID, valueRenderOption, dateTimeRenderOption string) error
	ClearValue(ctx context.Context, spreadsheetID, rangeID string) error
	CreateSheet(ctx context.Context, sheetID string, rb *sheets.BatchUpdateSpreadsheetRequest) error
}

// NewClient produces a new client using only simple types available in a command line context
func NewClient(ctx context.Context, hc *http.Client) (*Client, error) {
	c := &Client{}
	sheetsService, err := sheets.New(hc)
	if err != nil {
		return nil, err
	}
	c.ss = sheetsService
	return c, nil
}

// Get returns the content of a spreadsheet's range
func (c *Client) Get(ctx context.Context, sheet string, ranges []string) (*sheets.Spreadsheet, error) {
	if c.ss == nil {
		return nil, errors.Reason("please run NewClient first to initialize the sheets service").Err()
	}
	return c.ss.Spreadsheets.Get(sheet).Ranges(ranges...).IncludeGridData(true).Context(ctx).Do()
}

func (c *Client) UpdateValue(ctx context.Context, spreadsheetID, rangeID, valueInputOption, insertDataOption string, rb *sheets.ValueRange) error {
	if c.ss == nil {
		return errors.Reason("please run NewClient first to initialize the sheets service").Err()
	}
	_, err := c.ss.Spreadsheets.Values.Append(spreadsheetID, rangeID, rb).ValueInputOption(valueInputOption).InsertDataOption(insertDataOption).Context(ctx).Do()
	return err
}

func (c *Client) GetValue(ctx context.Context, spreadsheetID, rangeID, valueRenderOption, dateTimeRenderOption string) (*sheets.ValueRange, error) {
	if c.ss == nil {
		return nil, errors.Reason("please run NewClient first to initialize the sheets service").Err()
	}
	return c.ss.Spreadsheets.Values.Get(spreadsheetID, rangeID).ValueRenderOption("FORMATTED_VALUE").DateTimeRenderOption("FORMATTED_STRING").Context(ctx).Do()
}

func (c *Client) ClearValue(ctx context.Context, spreadsheetID, rangeID string) error {
	if c.ss == nil {
		return errors.Reason("please run NewClient first to initialize the sheets service").Err()
	}
	_, err := c.ss.Spreadsheets.Values.Clear(spreadsheetID, rangeID, &sheets.ClearValuesRequest{}).Context(ctx).Do()
	return err
}

func (c *Client) CreateSheet(ctx context.Context, sheetID string, rb *sheets.BatchUpdateSpreadsheetRequest) error {
	if c.ss == nil {
		return errors.Reason("please run NewClient first to initialize the sheets service").Err()
	}
	_, err := c.ss.Spreadsheets.BatchUpdate(sheetID, rb).Context(ctx).Do()
	return err
}
