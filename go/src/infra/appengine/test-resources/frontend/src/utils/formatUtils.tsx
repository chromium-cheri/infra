// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

export function formatTime(time : number) {
  if (time < 60) {
    return time.toFixed(0) + 's';
  }
  if (time < 3600) {
    const seconds = time % 60;
    return (time / 60).toFixed(0) + 'm ' + seconds.toFixed(0) + 's';
  }
  const min = (time % 3600) / 60;
  return (time / 3600).toFixed(0) + 'h ' + min.toFixed(0) + 'm';
}
