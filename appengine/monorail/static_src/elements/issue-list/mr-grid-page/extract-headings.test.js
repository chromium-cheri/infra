// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {assert} from 'chai';
import {extract} from './extract-headings.js';

const headings = extract.Headings;

describe('extract headings from x and y attributes', () => {
  it('Extract headings from Attachments attribute', () => {
    const extracter = headings.get('Attachments');
    const issues = [
      {'attachmentCount': '1'}, {'attachmentCount': '0'},
      {'attachmentCount': '1'},
    ];
    const headers = [];
    extracter(issues, headers);
    assert.deepEqual(headers, ['0', '1']);
  });

  it('Extract headings from Blocked attribute', () => {
    const extracter = headings.get('Blocked');
    const issues = [
      {'blockedOnIssueRefs': ['testIssue']},
      {'otherIssueProperty': 'issueProperty'},
    ];
    const headers = [];
    extracter(issues, headers);
    assert.deepEqual(headers, ['No', 'Yes']);
  });

  it('Extract headings from BlockedOn attribute', () => {
    const extracter = headings.get('BlockedOn');
    const issues = [
      {'otherIssueProperty': 'issueProperty'},
      {'blockedOnIssueRefs': [
        {'localId': '1', 'projectName': 'test-projectA'}]},
      {'blockedOnIssueRefs': [
        {'localId': '1', 'projectName': 'test-projectA'}]},
      {'blockedOnIssueRefs': [
        {'localId': '3', 'projectName': 'test-projectA'}]},
      {'blockedOnIssueRefs': [
        {'localId': '3', 'projectName': 'test-projectB'}]},
    ];
    const headers = [];
    extracter(issues, headers);
    assert.deepEqual(headers, ['----', 'test-projectA:1',
      'test-projectA:3', 'test-projectB:3']);
  });

  it('Extract headings from Blocking attribute', () => {
    const extracter = headings.get('Blocking');
    const issues = [
      {'otherIssueProperty': 'issueProperty'},
      {'blockingIssueRefs': [
        {'localId': '1', 'projectName': 'test-projectA'}]},
      {'blockingIssueRefs': [
        {'localId': '1', 'projectName': 'test-projectA'}]},
      {'blockingIssueRefs': [
        {'localId': '3', 'projectName': 'test-projectA'}]},
      {'blockingIssueRefs': [
        {'localId': '3', 'projectName': 'test-projectB'}]},
    ];
    const headers = [];
    extracter(issues, headers);
    assert.deepEqual(headers, ['----', 'test-projectA:1',
      'test-projectA:3', 'test-projectB:3']);
  });

  it('Extract headings from Component attribute', () => {
    const extracter = headings.get('Component');
    const issues = [
      {'otherIssueProperty': 'issueProperty'},
      {'componentRefs': [{'path': 'UI'}]},
      {'componentRefs': [{'path': 'API'}]},
      {'componentRefs': [{'path': 'UI'}]},
    ];
    const headers = [];
    extracter(issues, headers);
    assert.deepEqual(headers, ['----', 'API', 'UI']);
  });

  it('Extract headings from Reporter attribute', () => {
    const extracter = headings.get('Reporter');
    const issues = [
      {'reporterRef': {'displayName': 'testA@google.com'}},
      {'reporterRef': {'displayName': 'testB@google.com'}},
    ];
    const headers = [];
    extracter(issues, headers);
    assert.deepEqual(headers, ['testA@google.com', 'testB@google.com']);
  });

  it('Extract headings from Stars attribute', () => {
    const extracter = headings.get('Stars');
    const issues = [
      {'starCount': '1'}, {'starCount': '6'}, {'starCount': '1'},
    ];
    const headers = [];
    extracter(issues, headers);
    assert.deepEqual(headers, ['1', '6']);
  });

  // TODO(juliacordero): sort these like the current grid view (?)
  it('Extract headings from Status attribute', () => {
    const extracter = headings.get('Status');
    const issues = [
      {'statusRef': {'status': 'New'}},
      {'statusRef': {'status': 'Accepted'}},
      {'statusRef': {'status': 'New'}},
    ];
    const headers = [];
    extracter(issues, headers);
    assert.deepEqual(headers, ['Accepted', 'New']);
  });

  it('Extract headings from the Type attribute', () => {
    const extracter = headings.get('Type');
    const issues = [
      {'labelRefs': [{'label': 'Pri-2'}, {'label': 'Milestone-2000Q1'}]},
      {'labelRefs': [{'label': 'Type-Defect'}]},
      {'labelRefs': [{'label': 'Type-Defect'}]},
      {'labelRefs': [{'label': 'Type-Enhancement'}]},
    ];
    const headers = [];
    extracter(issues, headers);
    assert.deepEqual(headers, ['----', 'Defect', 'Enhancement']);
  });
});
