// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {
  useParams,
} from 'react-router-dom';
import { Container, IconButton, InputAdornment, Popover, TextField } from '@mui/material';
import { useState } from 'react';
import HelpOutline from '@mui/icons-material/HelpOutline';
import Search from '@mui/icons-material/Search';

const FilterHelp = () => {
  // TODO: more styling on this.
  return <>
    <p>Searching will display clusters and cluster impact based only on test failures that match your search.</p>
    <p>Searching supports a subset of <a href="https://google.aip.dev/160">AIP-160 filtering</a>.</p>
    <p>A bare value is searched for in the columns test_id and failure_reason.  Values are case-sensitive. E.g. <b>ninja</b> or <b>"test failed"</b></p>
    <p>You can use AND, OR and NOT (case sensitive) logical operators, along with grouping. '-' is equivalent to NOT. Multiple bare values are considered to be AND separated.  These are equivalent: <b>hello world</b> and <b>hello AND world</b>.
      More examples: <b>a OR b</b> or <b>a AND NOT(b or -c)</b></p>
    <p>You can search particular columns with '=', '!=' and ':' (has) operators. The right hand side of the operator must be a simple value. E.g. <b>test_id:telemetry</b>, <b>-failure_reason:Timeout</b> or <b>ingested_invocation_id="build-8822963500388678513"</b></p>
    <p>Supported columns to search on:
      <ul>
        <li>test_id</li>
        <li>failure_reason</li>
        <li>realm</li>
        <li>ingested_invocation_id</li>
        <li>cluster_algorithm</li>
        <li>cluster_id</li>
        <li>variant_hash</li>
        <li>test_run_id</li>
        <li>presubmit_run_owner</li>
      </ul>
    </p>
  </>;
}

const ClusterTableWrapper = () => {
  const { project } = useParams();
  const [filter, setFilter] = useState('');
  const [filterHelpAnchorEl, setFilterHelpAnchorEl] = useState<HTMLButtonElement | null>(null);

  return <Container sx={{ mt: 2 }} maxWidth={false}>
    <TextField fullWidth placeholder={'Filter test failures in project ' + project} variant='outlined' InputProps={{
      startAdornment: (
        <InputAdornment position="start">
          <Search />
        </InputAdornment>),
      endAdornment: (
        <InputAdornment position="end">
          <IconButton
            aria-label="toggle search help"
            edge="end"
            onClick={e => setFilterHelpAnchorEl(e.currentTarget)}
          >
            {<HelpOutline />}
          </IconButton>
        </InputAdornment>)
    }} value={filter} onChange={e => setFilter(e.target.value)} />

    <Popover open={Boolean(filterHelpAnchorEl)} anchorEl={filterHelpAnchorEl} onClose={() => setFilterHelpAnchorEl(null)} anchorOrigin={{
      vertical: 'bottom',
      horizontal: 'right',
    }}>
      <FilterHelp />
    </Popover>
  </Container>;
};

export default ClusterTableWrapper;

// type ImpactType = 'nominal' | 'preWeetbix' | 'preExoneration';

// type MetricName = 'presubmitRejects' | 'ingestedInvocationFailures' | 'testRunFailures' | 'failures';

// // Cluster is the cluster information sent by the server.
// interface Cluster {
//   clusterId: ClusterId;
//   title: string;
//   bugLink: BugLink;
//   presubmitRejects: number;
//   ingestedInvocationFailures: number;
//   testRunFailures: number;
//   failures: number;
// }

// interface BugLink {
//   name: string;
//   url: string;
// }

// interface ClusterId {
//   algorithm: string;
//   id: string;
// }

// interface Counts {
//   nominal: number;
//   preWeetbix: number;
//   preExoneration: number;
//   residual: number;
//   residualPreWeetbix: number;
//   residualPreExoneration: number;
// }