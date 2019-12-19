// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {ISSUE} from './constants-issue.js';
import {USER_REF} from './constants-user.js';
import 'shared/typedef.js';

/** @type {HotlistRef} */
export const HOTLIST_REF = {
  owner: USER_REF,
  name: 'Hotlist-Name',
};

/** @type {Hotlist} */
export const HOTLIST = {
  ownerRef: USER_REF,
  name: 'Hotlist-Name',
  summary: 'Summary',
  description: 'Description',
  defaultColSpec: 'Rank ID Summary',
  isPrivate: false,
};

/** @type {HotlistItem} */
export const HOTLIST_ITEM = {
  issue: ISSUE,
  rank: 1,
  adderRef: USER_REF,
  addedTimestamp: 1575000000,
  note: 'Note',
};

/** @type {HotlistItem} */
export const HOTLIST_ITEM_DIFFERENT_PROJECT = {
  issue: {
    projectName: 'other-project-name',
    localId: 1234,
  },
  rank: 1,
  adderRef: USER_REF,
  addedTimestamp: 1575000000,
  note: 'Note',
};

/** @type {string} */
export const HOTLIST_REF_STRING = '12345678:Hotlist-Name';

/** @type {Object.<string, Hotlist>} */
export const HOTLISTS = {[HOTLIST_REF_STRING]: HOTLIST};

/** @type {Object.<string, Array<HotlistItem>>} */
export const HOTLIST_ITEMS = {
  [HOTLIST_REF_STRING]: [HOTLIST_ITEM],
};
