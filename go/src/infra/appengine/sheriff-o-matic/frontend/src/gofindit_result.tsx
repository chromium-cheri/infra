import React from 'react';

import { render } from 'react-dom';
import { CacheProvider } from '@emotion/react';
import createCache, { EmotionCache } from '@emotion/cache';
import Tooltip from '@mui/material/Tooltip';
import IconButton from '@mui/material/IconButton';
import HelpOutline from '@mui/icons-material/HelpOutline';
import Table from '@mui/material/Table';
import TableBody from '@mui/material/TableBody';
import TableCell from '@mui/material/TableCell';
import TableContainer from '@mui/material/TableContainer';
import TableHead from '@mui/material/TableHead';
import TableRow from '@mui/material/TableRow';
import Link from '@mui/material/Link';

interface GoFinditResultProps {
  result: GoFinditAnalyis[];
}

interface GoFinditAnalyis {
  analysis_id: string;
  heuristic_result: HeuristicAnalysis;
}

interface HeuristicAnalysis {
  suspects: HeuristicSuspect[];
}

interface HeuristicSuspect {
  reviewUrl: string;
  justification: string;
  score: number;
}


function createRowData(
  cl: string,
  score: number,
  justification: string,
) {
  return { cl, score, justification };
}

export const GoFinditResult = (props: GoFinditResultProps) => {
  if (props.result == null) {
    return <></>
  }
  var suspects = []
  props.result.forEach((r) => {
    if (r.heuristic_result && r.heuristic_result.suspects) {
      suspects.push(...r.heuristic_result.suspects)
    }
  });
  if (suspects.length == 0) {
    return <></>;
  }

  var rows = suspects.map((s) => {
    return createRowData(s.reviewUrl, s.score, s.justification);
  })

  const tooltipTitle = "GoFindit (http://go/gofindit) has identified the following CLs as suspects.\nThis was based on best-guess effort, so it may not be 100% accurate."
  return <>
    Suspected CLs
    <Tooltip title={tooltipTitle} placement="top-end" arrow>
      <IconButton>
        <HelpOutline></HelpOutline>
      </IconButton>
    </Tooltip>

    <TableContainer>
      <Table sx={{ border: "1px solid black" }}>
        <TableHead>
          <TableRow>
            <TableCell align="left">CL</TableCell>
            <TableCell align="left">Score</TableCell>
            <TableCell align="left">
              Justification
            </TableCell>
          </TableRow>
        </TableHead>
        <TableBody>
          {rows.map((row) => (
            <TableRow>
              <TableCell align="left">
                <Link href={row.cl} target="_blank" rel="noopener">{row.cl}</Link>
              </TableCell>
              <TableCell align="left">{row.score}</TableCell>
              <TableCell align="left"><pre>{row.justification}</pre></TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </TableContainer>
  </>
}

export class SomGoFinditResult extends HTMLElement {
  cache: EmotionCache;
  child: HTMLDivElement;
  props: GoFinditResultProps = {
    result: [],
  };

  constructor() {
    super();
    const root = this.attachShadow({ mode: 'open' });
    this.child = document.createElement('div');
    root.appendChild(this.child);
    this.cache = createCache({
      key: 'gofindit-result',
      container: this.child,
    });
  }

  connectedCallback() {
    this.render();
  }

  set result(result: GoFinditAnalyis[]) {
    this.props.result = result;
    this.render();
  }

  render() {
    if (!this.isConnected) {
      return;
    }
    render(
      <CacheProvider value={this.cache}>
        <GoFinditResult {...this.props} />
      </CacheProvider>,
      this.child
    );
  }
}

customElements.define('som-gofindit-result', SomGoFinditResult);