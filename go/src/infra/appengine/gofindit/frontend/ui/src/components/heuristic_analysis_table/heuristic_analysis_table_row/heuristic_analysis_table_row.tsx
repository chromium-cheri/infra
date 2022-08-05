// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import './heuristic_analysis_table_row.css';

import TableCell from '@mui/material/TableCell';
import TableRow from '@mui/material/TableRow';

import { HeuristicSuspect } from '../../../services/analysis_details';

interface Props {
  suspect: HeuristicSuspect;
}

const getCommitNickname = (commitID: string) => {
  return commitID.substring(0, 7);
};

export const HeuristicAnalysisTableRow = ({ suspect }: Props) => {
  const { commitID, reviewURL, score, confidence, justification } = suspect;
  const reasonCount = justification.length;

  return (
    <>
      <TableRow data-testid='heuristic_analysis_table_row'>
        <TableCell rowSpan={reasonCount} className='overviewCell'>
          <a href={reviewURL}>
            {getCommitNickname(commitID)}
            {/* TODO: Get title of commit */}
          </a>
        </TableCell>
        <TableCell rowSpan={reasonCount} className='overviewCell'>
          {confidence}
        </TableCell>
        <TableCell rowSpan={reasonCount} className='overviewCell' align='right'>
          {score}
        </TableCell>
        {reasonCount > 0 && <TableCell>{justification[0]}</TableCell>}
      </TableRow>
      {justification.slice(1).map((reason) => (
        <TableRow key={reason}>
          <TableCell>{reason}</TableCell>
        </TableRow>
      ))}
    </>
  );
};
