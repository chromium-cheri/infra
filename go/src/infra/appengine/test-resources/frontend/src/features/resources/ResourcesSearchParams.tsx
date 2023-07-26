// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { useCallback, useContext, useEffect } from 'react';
import { useSearchParams } from 'react-router-dom';
import { MetricsContext } from '../context/MetricsContext';
import { formatDate } from '../../utils/formatUtils';

export const PAGE = 'page';
export const ROWS_PER_PAGE = 'rows';
export const FILTER = 'filter';
export const DATE = 'date';
export const PERIOD = 'period';
export const SORT_BY = 'sort';
export const ASCENDING = 'asc';
export const TIMELINE_VIEW = 'tl';
export const DIRECTORY_VIEW = 'dir';
export const SORT_INDEX = 'ind';

function ResourcesParamControls() {
  const { params } = useContext(MetricsContext);

  const searchParams = useSearchParams();

  const updateParams = useCallback(() => {
    const search = new URLSearchParams();
    if (params.page > 0 && !params.directoryView) {
      search.set(PAGE, String(params.page));
    }
    if (!params.directoryView) {
      search.set(ROWS_PER_PAGE, String(params.rowsPerPage));
    }
    if (params.filter !== '') {
      search.set(FILTER, params.filter);
    }
    search.set(DATE, formatDate(params.date));
    search.set(PERIOD, String(params.period));
    search.set(SORT_BY, String(params.sort));
    search.set(ASCENDING, String(params.ascending));
    search.set(TIMELINE_VIEW, String(params.timelineView));
    search.set(DIRECTORY_VIEW, String(params.directoryView));
    if (params.timelineView) {
      search.set(SORT_INDEX, String(params.sortIndex));
    }
    // Index of 1 accesses SetURLSearchParams method
    searchParams[1](search);
    // We don't want a dependency on searchParams
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [params]);

  useEffect(() => {
    updateParams();
  }, [updateParams]);

  return (<></>);
}

export default ResourcesParamControls;
