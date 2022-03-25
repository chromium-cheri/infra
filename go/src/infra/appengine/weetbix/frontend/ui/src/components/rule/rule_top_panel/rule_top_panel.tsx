// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React, { FC } from 'react';
import { useQuery } from 'react-query';

import Grid from '@mui/material/Grid';
import LinearProgress from '@mui/material/LinearProgress';

import { getRulesService } from '../../../services/rules';
import ErrorAlert from '../../error_alert/error_alert';
import TimestampInfoBar from '../../timestamp_info_bar/timestamp_info_bar';
import BugInfo from '../bug_info/bug_info';
import RuleInfo from '../rule_info/rule_info';

interface Props {
    project: string;
    ruleId: string;
}

const rulesService = getRulesService();

const RuleTopPanel: FC<Props> = ({ project, ruleId }: Props) => {
    const { isLoading, isError, data: rule, error } = useQuery(['rule', ruleId], async () => await rulesService.get(
        {
            name: `projects/${project}/rules/${ruleId}`,
        }
    ));
    if (isLoading) {
        return <LinearProgress />;
    }

    if (isError) {
        return <ErrorAlert
        errorText={`An erro occured while fetching the rule: ${error}`}
        errorTitle="Failed to load rule"
        showError
         />;
    }

    return (
        <>
            {rule &&
                <Grid container columnSpacing={2} sx={{ height: '100%' }}>
                    <Grid item xs={12}>
                        <TimestampInfoBar
                            createUsername={rule.createUser}
                            createTime={rule.createTime}
                            updateUsername={rule.lastUpdateUser}
                            updateTime={rule.lastUpdateTime}
                        />
                    </Grid>
                    <Grid item xs={6} sx={{ height: '100%' }}>
                        <RuleInfo project={project} rule={rule} />
                    </Grid>
                    <Grid item xs={6} sx={{ height: '100%' }}>
                        <BugInfo rule={rule} />
                    </Grid>
                </Grid>
            }
        </>
    );
};

export default RuleTopPanel;