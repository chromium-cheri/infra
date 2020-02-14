// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {ISSUE, ISSUE_OTHER_PROJECT} from './constants-issue.js';
import {USER_REF} from './constants-user.js';
import 'shared/typedef.js';

/** @type {string} */
export const NAME = 'hotlists/1234';

/** @type {HotlistV1} */
export const HOTLIST = Object.freeze({
  name: NAME,
  displayName: 'Hotlist-Name',
  owner: 'users/1',
  editors: ['users/2', 'users/3'],
  summary: 'Summary',
  description: 'Description',
  defaultColumns: [{column: 'Rank'}, {column: 'ID'}, {column: 'Summary'}],
  hotlistPrivacy: 1,
});

/** @type {HotlistItemV1} */
export const HOTLIST_ITEM = Object.freeze({
  name: NAME + '/items/56',
  issue: ISSUE,
  rank: 1,
  adderRef: USER_REF,
  addedTimestamp: 1575000000,
  note: 'Note',
});

/** @type {HotlistItemV1} */
export const HOTLIST_ITEM_OTHER_PROJECT = Object.freeze({
  name: NAME + '/items/78',
  issue: ISSUE_OTHER_PROJECT,
  rank: 2,
  adderRef: USER_REF,
  addedTimestamp: 1575000000,
  note: 'Note',
});

/** @type {Object.<string, HotlistV1>} */
export const HOTLISTS = Object.freeze({[NAME]: HOTLIST});

/** @type {Object.<string, Array<HotlistItemV1>>} */
export const HOTLIST_ITEMS = Object.freeze({
  [NAME]: [HOTLIST_ITEM],
});
