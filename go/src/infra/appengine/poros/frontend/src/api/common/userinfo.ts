// Copyright 202 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

export interface UserInfo1 {
  firstName: string;
  lastName: string;
  email: string;
}

export const UserInfo = {
  fromJSON(object: any): UserInfo1 {
    return {
      firstName: isSet(object.firstName) ? String(object.firstName) : '',
      lastName: isSet(object.lastName) ? String(object.lastName) : '',
      email: isSet(object.email) ? String(object.email) : '',
    };
  },

  toJSON(message: UserInfo1): unknown {
    const obj: any = {};
    message.firstName !== undefined && (obj.firstName = message.firstName);
    message.lastName !== undefined && (obj.lastName = message.lastName);
    message.email !== undefined && (obj.email = message.email);
    return obj;
  },
};

function isSet(value: any): boolean {
  return value !== null && value !== undefined;
}
