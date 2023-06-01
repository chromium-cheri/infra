// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

export function formatTime(seconds: number) {
  const sec = seconds % 60;
  const min = seconds / 60;
  const hour = seconds / 3600;
  return (hour > 1 ? hour.toFixed(0) + 'h' : '') + (min > 1 ? min.toFixed(0) + 'm' : '') + sec.toPrecision(2) + 's';
}
