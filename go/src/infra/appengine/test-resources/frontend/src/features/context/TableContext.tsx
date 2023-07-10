// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { createContext, useState } from 'react';

type TableContextProviderProps = {
    children: React.ReactNode
  }

export interface TableContextValue {
    isTimelineView: boolean,
    apiTable: Api,
}

export interface Api {
    updateIsTimelineView: (isTimeline: boolean) => void,
}

export const TableContext = createContext<TableContextValue>(
    {
      isTimelineView: false,
      apiTable: {
        updateIsTimelineView: () => {/**/},
      },
    },
);

export const TableContextProvider = ({ children } : TableContextProviderProps) => {
  let [isTimelineView, setIsTimelineView] = useState(false);
  const apiTable: Api = {
    updateIsTimelineView: (isTimeline: boolean) => {
      isTimelineView = isTimeline;
      setIsTimelineView(isTimeline);
    },
  };
  return (
    <TableContext.Provider value={{ isTimelineView, apiTable }}>
      { children }
    </TableContext.Provider>
  );
};

export default TableContext;
