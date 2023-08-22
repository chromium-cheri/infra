// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { IconButton, TableCell, TableRow, styled } from '@mui/material';
import { useState } from 'react';
import { ArrowDropDownIcon } from '@mui/x-date-pickers';
import { Column, Row } from './DataTable';

export interface DataTableRowProps {
  row: Row,
  depth: number,
  columns: Column[],
}

const StyledTableRow = styled(TableRow)(({ theme }) => ({
  '&:nth-of-type(odd)': {
    backgroundColor: theme.palette.action.hover,
  },
}));

function DataTableRow(props: DataTableRowProps) {
  const [isOpen, setIsOpen] = useState(false);
  const rotate = isOpen ? 'rotate(0deg)' : 'rotate(270deg)';

  function handleOpenToggle() {
    if (!isOpen && props.row.onExpand !== undefined) {
      props.row.onExpand(props.row);
    }
    setIsOpen(!isOpen);
  }
  return (
    <>
      <StyledTableRow
        data-testid={'tablerow-' + props.row.id}
        data-depth={props.depth}
      >
        <TableCell
          align='left'
          data-testid={'tableCell'}
          sx={{ paddingLeft: props.depth * 2 + 2, whiteSpace: 'nowrap' }}>
          {
            props.row.isLeaf ? null : (
              <IconButton
                data-testid={'clickButton-' + props.row.id}
                color="primary"
                size="small"
                onClick={handleOpenToggle}
                style={{ transform: rotate }}
                sx={{ margin: 0, padding: 0, ml: -2 }}
              >
                <ArrowDropDownIcon/>
              </IconButton>
            )
          }
          {props.row.name}
        </TableCell>
        {
          props.columns.map((column, index) => (index !== 0) ?
        <TableCell
          data-testid={'tableCell'}
          key={index}
          align={column.align}
        >
          {column.renderer(column, props.row)}
        </TableCell> : null)
        }
      </StyledTableRow>
      {
      isOpen && props.row.nodes.length > 0 ? (
        props.row.nodes.map(
            (row) => <DataTableRow key={row.id} row={row} depth={props.depth + 1} columns={props.columns} />,
        )
      ) : null
      }
    </>
  );
}

export default DataTableRow;
