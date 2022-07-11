
// For each variant display last pass, last different failure, first failure
// should be ordered by commit position, but can use time to start with
// need to account for unsubmitted code in presubmit builds
// allow selecting multiple variants to combine the blamelists
// by default, select variant combination that gives the smallest blamelist

import { Accordion, AccordionDetails, AccordionSummary, Alert, Chip, LinearProgress, Table, TableBody, TableCell, TableHead, TableRow, Tooltip, Typography } from "@mui/material";
import dayjs from "dayjs";
import { useState } from "react";
import useFetchFirstFailures from "../../hooks/useFetchAnalysis";
import { FirstVariantFailures, Invocation } from "../../services/analysis";
import { failureLink, historyLink } from "../../tools/urlHandling/links";
import ErrorAlert from "../error_alert/error_alert";
import ExpandMoreIcon from '@mui/icons-material/ExpandMore';
import HelpTooltip from "../help_tooltip/help_tooltip";


interface FirstFailuresProps {
  project: string;
  clusterAlgorithm: string;
  clusterId: string;
}

const FirstFailures = (props: FirstFailuresProps) => {
  const { project, clusterAlgorithm, clusterId } = props;
  const { isLoading, isError, data: variants, error } = useFetchFirstFailures(project, clusterAlgorithm, clusterId);

  if (isLoading) {
    return <LinearProgress />;
  }

  if (isError) {
    return (
      <ErrorAlert
        errorText={`An error occured while fetching the first failures analysis: ${error}`}
        errorTitle="Failed to load first failures analysis"
        showError />
    );
  }
  if (!variants || !variants.variants) {
    return <>No variants to analyze for first failures.</>
  }
  // sort the variants so they are presented in the same order if the page is refreshed.
  variants.variants.sort((a, b) => dayjs(a.firstFailureTime).isAfter(b.firstFailureTime) ? -1 : 1);
  return <>
    {variants.variants.map(v => <Variant variant={v} project={project}></Variant>)}
  </>;
}

interface VariantProps {
  variant: FirstVariantFailures;
  project: string;
}
const Variant = (props: VariantProps) => {
  const { variant } = props;
  const isMissingData = variant.invocations.filter(i => (i.failingResultsInCluster || 0) > (i.failingResults || 0)).length > 0;
  const [displayRows, setDisplayRows] = useState(defaultDisplayRows(variant.invocations));
  const expandRow = (row: DisplayRow) => {
    const newRows = [...displayRows];
    const index = newRows.indexOf(row);
    newRows.splice(index, 1, ...row.invocations.map(i => ({ invocations: [i] })));
    setDisplayRows(newRows);
  }
  const firstFailureTime = dayjs(variant.firstFailureTime);
  const firstFailureUnixTime = firstFailureTime.unix();
  const failureRate = calculateFailureRate(variant.invocations);
  const singleFailure = variant.invocations.filter(i => i.failingResults > 0).length == 1;
  let previousPasses = 0;
  for (let i = 0; i < variant.invocations.length; i++) {
    const inv = variant.invocations[i];
    if (inv.failingResultsInCluster > 0) {
      break;
    }
    if (dayjs(inv.creationTime).unix() - firstFailureTime.unix() > 7*24*60*60) {
      // ignore passes from more than a week before the first failure.
      continue;
    }
    previousPasses += 1;
  }
  const isRecentlyAdded = !isMissingData && !singleFailure && previousPasses <= 7;
  return <Accordion TransitionProps={{ unmountOnExit: true }}>
    <AccordionSummary
      expandIcon={<ExpandMoreIcon />}
      aria-controls="panel1bh-content"
      id="panel1bh-header">
      <div>
        <Typography>
          {variant.testId}
          {' '}{failureRate < 0.97 ? <Chip label={`${Math.round(failureRate * 100)}% Flaky`} /> : null}
          {' '}{singleFailure ? <Chip label={`Single Failure`} /> : null}
          {' '}{isMissingData ? <Chip label={`Passes Expired`} /> : null}
          {' '}{isRecentlyAdded ? <Tooltip title={`This test variant has ${previousPasses} passes recorded in the 7 days prior to the first failure.  It was most likely recently added or enabled.  Look for a CL adding or enabling tests shortly before the first passing build.`}><Chip label={`Recently Added`} /></Tooltip> : null}
        </Typography>
        <Typography sx={{ fontSize: '80%', color: 'var(--greyed-out-text-color)' }}>
          {variant.realm} | {Object.values(variant.variant.def).map(v => v).join(' | ')}
          {' | '}<a href={historyLink(variant.realm, variant.testId, variant.variantHash)} target="_blank">History</a>
        </Typography>
        <Typography sx={{ color: 'text.secondary' }}>First Failure: {firstFailureTime.fromNow()} ({firstFailureTime.format('L LT')})</Typography>
      </div>
    </AccordionSummary>
    <AccordionDetails>
      {isMissingData ? <Alert severity="warning">Warning: test passes for the time range of these failures have expired.  Only failures are being shown.</Alert> : null}
      <Table sx={{ minWidth: 650 }} size="small" aria-label="First failures table">
        <TableHead>
          <TableRow>
            <TableCell>Build <HelpTooltip text="The top level ResultDB invocation holding the results. This is typically a Buildbucket build." /></TableCell>
            <TableCell>Commit Position <HelpTooltip text="The commit position of the tested code.  For CQ runs, this is the commit position of the base code that the CL under test is patched on top of." /></TableCell>
            <TableCell align="right">Failures In Cluster<HelpTooltip text="The number of failures of the test in this build that are part of this cluster." /></TableCell>
            <TableCell align="right">Failures <HelpTooltip text="The number of failures of the test in this build, regardless of which cluster they are in." /></TableCell>
            <TableCell align="right">Total Results <HelpTooltip text="The total number of times the test was executed in this build. If failures is 0 and total results is 1 the test passed in this build. If failures is not zero, but not equal to the total runs, the test was flaky in the build and treated as passing." /></TableCell>
            <TableCell align="right">Relative Build Start Time <HelpTooltip text="The time that the build containing the test results was started, or for builds that are part of a presubmit CV run, the time that the CV run started.  This time is displayed in (+/-)hh:mm:ss relative to the time of the first failure." /></TableCell>
          </TableRow>
        </TableHead>
        <TableBody>
          {displayRows.map(row => {           
            if (row.invocations.length == 1) {
              return <InvocationRow key={row.invocations[0].invocationId} invocation={row.invocations[0]} testId={variant.testId} firstFailureUnixTime={firstFailureUnixTime} />
            } else {
              return <MultipleInvocationRow key={row.invocations[0].invocationId} invocations={row.invocations} onExpand={() => expandRow(row)} />
            }
          })}
        </TableBody>
      </Table>
    </AccordionDetails>
  </Accordion>
}

const calculateFailureRate = (invocations: Invocation[]): number => {
  let failures = 0;
  let total = 0;
  let pastFirstFailure = false;
  for (let inv of invocations) {
    if (inv.failingResults > 0) {
      pastFirstFailure = true;
      failures += 1;
      total += 1;
    } else if (pastFirstFailure) {
      total += 1;
    }
  }
  return failures / total;
}

interface InvocationRowProps {
  invocation: Invocation;
  testId: string;
  firstFailureUnixTime: number;
}
const InvocationRow = (props: InvocationRowProps) => {
  const i = props.invocation;
  const seconds = dayjs(i.creationTime).unix() - props.firstFailureUnixTime;
  const secondsPart = Math.floor(Math.abs(seconds) % 60);
  const minutesPart = Math.floor(Math.abs(seconds) / 60 % 60);
  const hoursPart = Math.floor(Math.abs(seconds) / 60 / 60);
  const timeString = `${seconds < 0 ? '-' : '+'}${hoursPart}:${minutesPart < 10 ? '0' + minutesPart : minutesPart}:${secondsPart < 10 ? '0' + secondsPart : secondsPart}`
  const link = failureLink(props.testId, i.invocationId);
  const isFailingInCluster = (i.failingResultsInCluster && i.failingResultsInCluster > 0);
  const isFailing = isFailingInCluster || (i.failingResults && i.failingResults > 0);
  const isFlaky = isFailing && i.failingResults != i.totalResults && i.failingResultsInCluster != i.totalResults;
  const sx = { fontWeight: isFailingInCluster ? 'bold' : undefined, opacity: isFailing ? undefined : '65%' }
  return <TableRow hover
    sx={{ '&:last-child td, &:last-child th': { border: 0 } }}
  >
    <TableCell component="th" scope="row" sx={sx}>
      <a href={link} target="_blank">{i.invocationId}</a>
      {' '}{isFlaky ? <Chip label="Flaky" /> : null}
      {' '}{i.failingResults && i.failingResultsInCluster && i.failingResultsInCluster < i.failingResults ? <Chip label="Multiple Clusters" /> : null}
      {' '}{seconds == 0 ? <Chip label="First Failure" variant="outlined" /> : null}
    </TableCell>
    <TableCell align="right" sx={sx}>{i.commitPosition || null}</TableCell>
    <TableCell align="right" sx={sx}>{i.failingResultsInCluster || 0}</TableCell>
    <TableCell align="right" sx={sx}>{i.failingResults}</TableCell>
    <TableCell align="right" sx={sx}>{i.totalResults}</TableCell>
    <TableCell align="right" sx={sx}>{timeString}</TableCell>
  </TableRow>;
}

interface MultipleInvocationRowProps {
  invocations: Invocation[];
  onExpand: () => void;
}

const MultipleInvocationRow = (props: MultipleInvocationRowProps) => {
  const { invocations } = props;
  const failuresInCluster = invocations.reduce((sum, i) => sum + (i.failingResultsInCluster || 0), 0);
  const failures = invocations.reduce((sum, i) => sum + (i.failingResults || 0), 0);
  const total = invocations.reduce((sum, i) => sum + i.totalResults, 0);
  const isMissingData = failuresInCluster > failures;
  const status = failures == 0 && failuresInCluster == 0 ? 'passing' : failures == total || failuresInCluster == total ? 'failing' : 'passing and failing';
  const sx = { fontStyle: 'italic', opacity: '65%' }
  return <TableRow hover
    sx={{ '&:last-child td, &:last-child th': { border: 0 } }}
  >
    <TableCell component="th" scope="row" sx={sx}>
      {invocations.length} {status} builds <a href="#" onClick={e => { e.preventDefault(); props.onExpand(); }}>expand</a>
    </TableCell>
    <TableCell align="right" sx={sx}>{invocations[0].commitPosition}..{invocations[invocations.length-1].commitPosition}</TableCell>
    <TableCell align="right" sx={sx}>{failuresInCluster}</TableCell>
    <TableCell align="right" sx={sx}>{isMissingData ? '' : '' + failures}</TableCell>
    <TableCell align="right" sx={sx}>{total}</TableCell>
    <TableCell align="right" sx={sx}></TableCell>
  </TableRow>;
}

interface DisplayRow {
  invocations: Invocation[];
}

const defaultDisplayRows = (invocations: Invocation[]): DisplayRow[] => {
  if (!invocations) {
    return [];
  }
  const displayRows: DisplayRow[] = [];
  let group = [];
  let previousHasFailures = false;
  for (let i = 0; i < invocations.length; i++) {
    const inv = invocations[i];
    const hasFailures = !!inv.failingResults || !!inv.failingResultsInCluster;
    if (previousHasFailures == hasFailures) {
      group.push(inv);
    } else {
      if (group.length > 0) {
        const last = group.pop();
        if (group.length > 0) {
          displayRows.push({ invocations: group });
        }
        displayRows.push({ invocations: [last!] });
      }
      displayRows.push({ invocations: [inv] });
      previousHasFailures = hasFailures;
      group = [];
    }
    if (displayRows.length >= 14 && invocations.length > (i+1)) {
      // group must be empty here because we always clear group when inserting a row.      
      displayRows.push({ invocations: invocations.slice(i + 1) })
      break;
    }
  }
  if (group.length > 0) {
    displayRows.push({ invocations: group })
  }
  return displayRows;
}

export default FirstFailures;