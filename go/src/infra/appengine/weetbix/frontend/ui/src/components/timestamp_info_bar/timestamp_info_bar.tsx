// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import './styles.css';

import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';
import React, { FC } from 'react';

import Grid from '@mui/material/Grid';
import Link from '@mui/material/Link';

dayjs.extend(relativeTime);

interface Props {
    createUsername: string | undefined;
    createTime: string | undefined;
    updateUsername: string | undefined;
    updateTime: string | undefined;
}

interface FormattedUsernameProps {
    username: string | undefined;
}

const FormattedUsername: FC<FormattedUsernameProps> = ({ username }) => {
    if(!username) {
        return <></>;
    }
    if (username == 'weetbix') {
        return <>Weetbix</>;
    } else if (username.endsWith("@google.com")) {
        var ldap = username.substring(0, username.length - "@google.com".length)
        return <Link target="_blank" href={`http://who/${ldap}`}>{ldap}</Link>;
    } else {
        return <>{username}</>;
    }
}

const TimestampInfoBar: FC<Props> = ({
    createUsername,
    createTime,
    updateUsername,
    updateTime
}) => {
    return (
        <Grid container>
            <Grid item>
                <small data-testid="timestamp-info-bar" className='timestamp_text'>Created by {<FormattedUsername username={createUsername} />} {dayjs(createTime).fromNow()}. | 
                Last modified by {<FormattedUsername username={updateUsername} />} {dayjs(updateTime).fromNow()}.</small>
            </Grid>
        </Grid>
    );
}

export default TimestampInfoBar;