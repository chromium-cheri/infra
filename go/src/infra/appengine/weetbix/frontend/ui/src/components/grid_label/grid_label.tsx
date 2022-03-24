// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React, { FC } from 'react';

import Grid from '@mui/material/Grid';
import Typography from '@mui/material/Typography';

interface Props {
    text?: string;
    children?: React.ReactNode,
    xs?: number;
}

const GridLabel: FC<Props> = ({
    text,
    children,
    xs = 4,
}) => {
    return (
        <Grid container item xs={xs} alignItems="center">
            {
                text && (
                    <Typography sx={{ fontWeight: 600, mr: 1 }}>{text}</Typography>                    
                )
            }
            {children}
        </Grid>
    );
}

export default GridLabel;