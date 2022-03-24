// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React, {
    Dispatch,
    FC,
    SetStateAction,
    useReducer
} from 'react';
import {
    useMutation,
    useQueryClient
} from 'react-query';

import LoadingButton from '@mui/lab/LoadingButton';
import Button from '@mui/material/Button';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';

import {
    bugEditReducer,
    ModifyBugActionType
} from '../../../actions/bug_edit_actions';
import {
    getRulesService,
    Rule,
    UpdateRuleRequest
} from '../../../services/rules';
import BugPicker from '../../bug_picker/bug_picker';

interface Props {
    open: boolean;
    setOpen: Dispatch<SetStateAction<boolean>>;
    rule: Rule;
}

const ruleService = getRulesService();

const BugEditDialog: FC<Props> = ({
    open,
    setOpen,
    rule,
}) => {
    const initialBugState = {
        bugId: rule.bug.id,
        bugSystem: rule.bug.system,
    };

    const [bugEditState, dispatch] = useReducer(bugEditReducer, initialBugState);

    const queryClient = useQueryClient();
    const mutateRule = useMutation(async (updateRuleRequest: UpdateRuleRequest) => ruleService.update(updateRuleRequest), {
        onSuccess: (data) => {
            queryClient.setQueryData(['rule', rule.ruleId], data);
            setOpen(false);
        }
    });

    const handleBugChanged = (bugSystem: string, bugId: string) => {
        dispatch({
            type: ModifyBugActionType.MODIFY_BUG,
            payload: {
                bugSystem,
                bugId
            }
        })
    }

    const handleClose = () => {
        dispatch({
            type: ModifyBugActionType.MODIFY_BUG,
            payload: initialBugState
        })
        setOpen(false);
    };

    const handleSave = () => {
        const request: UpdateRuleRequest = {
            rule: {
                name: rule.name,
                bug: {
                    system: bugEditState.bugSystem,
                    id: bugEditState.bugId,
                },
            },
            updateMask: "bug",
            etag: rule.etag,
        }
        mutateRule.mutate(request);
    }


    return (
        <Dialog open={open} fullWidth>
            <DialogTitle>Edit bug</DialogTitle>
            <DialogContent sx={{ mt: 1 }}>
                <BugPicker
                    bugSystem={bugEditState.bugSystem}
                    bugId={bugEditState.bugId}
                    handleBugChanged={handleBugChanged}
                />
            </DialogContent>
            <DialogActions>
                <Button variant="outlined" onClick={handleClose}>Cancel</Button>
                <LoadingButton
                    variant="outlined"
                    onClick={handleSave}
                    loading={mutateRule.isLoading}
                >
                    Save
                </LoadingButton>
            </DialogActions>
        </Dialog>
    );
}

export default BugEditDialog;