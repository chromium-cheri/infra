// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// import { nanoid } from 'nanoid';
import React, {
    Fragment,
    ReactNode
} from 'react';

import {
    FailureGroup,
    FailureVariant
} from '../../../tools/failures_tools';
import FailuresTableRows from './failures_table_rows/failures_table_rows';

const renderGroup = (
    group: FailureGroup,
    variants: FailureVariant[]
): ReactNode => {

    return (
        <Fragment>
            <FailuresTableRows
                group={group}
                variants={variants}
            >
                {
                    group.children.map(childGroup => (
                        <Fragment key={childGroup.id}>
                            {renderGroup(childGroup, variants)}
                        </Fragment>
                    ))
                }
            </FailuresTableRows>
        </Fragment>
    );
};

interface Props {
    group: FailureGroup;
    variants: FailureVariant[];
};

const FailuresTableGroup = ({
    group,
    variants
}: Props) => {
    return (
        <>{renderGroup(group, variants)}</>
    );
};

export default FailuresTableGroup;