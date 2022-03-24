import React, { FC } from 'react';
import Tooltip from '@mui/material/Tooltip';
import IconButton from '@mui/material/IconButton';
import HelpOutline from '@mui/icons-material/HelpOutline';

interface Props {
    text: string;
}

const HelpTooltip: FC<Props> = ({text}) => {
    return (
        <Tooltip  arrow title={text}>
            <IconButton aria-label='What is this?'>
                <HelpOutline></HelpOutline>
            </IconButton>
        </Tooltip>
    )
}

export default HelpTooltip;