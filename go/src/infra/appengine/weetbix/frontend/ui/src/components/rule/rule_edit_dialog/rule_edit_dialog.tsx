// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React, {
    ChangeEvent,
    Dispatch,
    SetStateAction,
    useState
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
import TextField from '@mui/material/TextField';

import {
    getRulesService,
    Rule,
    UpdateRuleRequest
} from '../../../services/rules';
import ErrorAlert from '../../error_alert/error_alert';

interface Props {
    open: boolean;
    setOpen: Dispatch<SetStateAction<boolean>>;
    rule: Rule;
}


const RuleEditDialog = ({
    open = false,
    setOpen,
    rule,
}: Props) => {
    const ruleService = getRulesService();

    const [currentRuleDefinition, setCurrentRuleDefinition] = useState(rule.ruleDefinition);

    const queryClient = useQueryClient();
    const mutateRule = useMutation((updateRuleRequest: UpdateRuleRequest) => ruleService.update(updateRuleRequest), {
        onSuccess: (data) => {
            queryClient.setQueryData(['rule', rule.ruleId], data);
            setOpen(false);
        }
    });

    const handleDefinitionChange = (e: ChangeEvent<HTMLTextAreaElement>) => {
        setCurrentRuleDefinition(e.target.value);
    };

    const handleClose = () => {
        setCurrentRuleDefinition(() => rule.ruleDefinition);
        setOpen(() => false);
    };

    const handleSave = () => {
        const request: UpdateRuleRequest = {
            rule: {
                name: rule.name,
                ruleDefinition: currentRuleDefinition,
            },
            updateMask: 'ruleDefinition',
            etag: rule.etag,
        };
        mutateRule.mutate(request);
    };

    return (
        <Dialog
            open={open}
            fullWidth
        >
            <DialogTitle>Edit rule definition</DialogTitle>
            <DialogContent>
                {mutateRule.isError && (
                    <ErrorAlert
                        errorTitle="Failed to save rule!"
                        errorText={`Failed to save rule due to: ${mutateRule.error}`}
                        showError={mutateRule.isError}
                        onErrorClose={() => mutateRule.reset()}
                    />
                )}

                <TextField
                    id="rule-definition-input"
                    label="Definition"
                    multiline
                    margin="dense"
                    rows={4}
                    value={currentRuleDefinition}
                    onChange={handleDefinitionChange}
                    fullWidth
                    variant="filled"
                    autoFocus
                    inputProps={{ 'data-testid':'rule-input' }}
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
};

export default RuleEditDialog;