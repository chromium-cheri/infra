// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

export interface BugEditState {
    bugId: string;
    bugSystem: string;
};

export enum ModifyBugActionType {
    MODIFY_BUG = "MODIFY_BUG",
};

export interface ModifyBugAction {
    type: ModifyBugActionType;
    payload: BugEditState;
};

export const bugEditReducer = (_: BugEditState, action: ModifyBugAction) => {
    switch(action.type) {
        case ModifyBugActionType.MODIFY_BUG: {
            return action.payload;
        }
        default: {
            throw new Error(`Unknown action type: ${action.type}`);
        }
    }
}