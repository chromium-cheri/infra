// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { SummaryNode } from '../../../api/coverage';

export const mockSummaryByComponentsObject: object = {
  'summary': [
    {
      'dirs': [
        {
          'name': 'dir1/',
          'path': '//dir/dir1',
          'summaries': [
            {
              'covered': 20,
              'name': 'line',
              'total': 100,
            },
          ],
        },
        {
          'name': 'dir2/',
          'path': '//dir/dir2',
          'summaries': [
            {
              'covered': 45,
              'name': 'line',
              'total': 100,
            },
          ],
        },
      ],
      'files': [
        {
          'name': 'file1.ext',
          'path': '//file1.ext',
          'summaries': [
            {
              'covered': 70,
              'name': 'line',
              'total': 100,
            },
          ],
        },
      ],
      'path': 'C1',
      'summaries': [
        {
          'covered': 135,
          'name': 'line',
          'total': 300,
        },
      ],
    },
  ],
};

export const mockSummaryNodes: SummaryNode[] = [
  {
    'name': 'dir/',
    'path': '//dir/',
    'isDir': true,
    'children': [
      {
        'name': 'dir1/',
        'path': '//dir/dir1/',
        'isDir': true,
        'children': [],
        'summaries': [
          {
            'name': 'line',
            'covered': 20,
            'total': 100,
          },
        ],
      },
      {
        'name': 'dir2/',
        'path': '//dir/dir2/',
        'isDir': true,
        'children': [],
        'summaries': [
          {
            'name': 'line',
            'covered': 45,
            'total': 100,
          },
        ],
      },
    ],
    'summaries': [
      {
        'name': 'line',
        'covered': 65,
        'total': 200,
      },
    ],
  },
  {
    'name': 'file.ext',
    'path': '//file.ext',
    'isDir': false,
    'children': [],
    'summaries': [
      {
        'name': 'line',
        'covered': 70,
        'total': 100,
      },
    ],
  },
];
