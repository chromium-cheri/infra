// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import dayjs from 'dayjs';
import { Period, SortType } from '../api/resources';
import { Params } from '../features/context/MetricsContext';

export function formatTime(seconds: number) {
  let result = '';

  const day = Math.floor(seconds / 86400);
  if (day >= 1) {
    result += `${day.toFixed(0)}d`;
  }

  const hour = Math.floor(seconds % 86400 / 3600);
  if (hour >= 1) {
    result += ` ${hour.toFixed(0)}h`;
  }

  const min = Math.floor(seconds % 3600 / 60);
  if (day < 1 && min >= 1) {
    result += ` ${min.toFixed(0)}m`;
  }

  const sec = Math.floor(seconds % 60);
  if (hour < 1) {
    result += ` ${sec.toPrecision(2)}s`;
  }

  return result.trimStart();
}

export function formatNumber(num: number) {
  return Number.isNaN(num) ? '-' : new Intl.NumberFormat().format(num);
}

export function formatDate(date : Date) {
  return dayjs(date).format('YYYY-MM-DD');
}

export function createProps(
    param : TestProps) : Params {
  return {
    page: param.page || 0,
    rowsPerPage: param.rowsPerPage || 50,
    filter: param.filter || '',
    date: param.date || new Date(),
    period: param.period || Period.WEEK,
    sort: param.sort || SortType.SORT_NAME,
    ascending: param.ascending || true,
    sortIndex: param.sortIndex || 0,
    timelineView: param.timelineView || false,
    directoryView: param.directoryView || false,
  };
}

type TestProps = {
  page?: number,
  rowsPerPage?: number,
  filter?: string,
  date?: Date,
  period?: Period,
  sort?: SortType,
  ascending?: boolean,
  sortIndex?: number,
  timelineView?: boolean,
  directoryView?: boolean,
}
