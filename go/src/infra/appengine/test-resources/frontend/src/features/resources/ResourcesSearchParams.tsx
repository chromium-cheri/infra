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

function setSearchIfPresent(search: URLSearchParams, param: string, value: string) {
  if (value !== '') {
    search.set(param, value);
  }
}

function ResourcesParamControls() {
  const { params } = useContext(MetricsContext);

  const [search, setSearchParams] = useSearchParams();

  const updateParams = useCallback(() => {
    search.delete(PAGE);
    search.delete(ROWS_PER_PAGE);
    search.delete(FILTER);
    search.delete(DATE);
    search.delete(PERIOD);
    search.delete(SORT_BY);
    search.delete(ASCENDING);
    search.delete(TIMELINE_VIEW);
    search.delete(DIRECTORY_VIEW);
    search.delete(SORT_INDEX);
    setSearchIfPresent(search, PAGE, String(params.page));
    setSearchIfPresent(search, ROWS_PER_PAGE, String(params.rowsPerPage));
    setSearchIfPresent(search, FILTER, params.filter);
    setSearchIfPresent(search, DATE, formatDate(params.date));
    setSearchIfPresent(search, PERIOD, String(params.period));
    setSearchIfPresent(search, SORT_BY, String(params.sort));
    setSearchIfPresent(search, ASCENDING, String(params.ascending));
    setSearchIfPresent(search, TIMELINE_VIEW, String(params.timelineView));
    setSearchIfPresent(search, DIRECTORY_VIEW, String(params.directoryView));
    setSearchIfPresent(search, SORT_INDEX, String(params.sortIndex));
    setSearchParams(search);
  }, [search, setSearchParams, params]);

  useEffect(() => {
    updateParams();
  }, [updateParams]);

  return (<></>);
}

export default ResourcesParamControls;
