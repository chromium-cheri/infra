// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import '@testing-library/jest-dom';
import { render, screen } from '@testing-library/react';

import { Analysis } from '../../services/gofindit';
import { AnalysisOverview } from './analysis_overview';
import { getMockAnalysis } from '../../testing_tools/mocks/analysis_mock';

describe('Test AnalysisOverview component', () => {
  test('if all analysis summary details are displayed', async () => {
    const mockAnalysis = getMockAnalysis('1');

    render(<AnalysisOverview analysis={mockAnalysis} />);

    await screen.findByTestId('analysis_overview_table_body');

    const expectedStaticFields = [
      ['analysis ID', 'analysisId'],
      ['status', 'status'],
      ['buildbucket ID', 'firstFailedBbid'],
      ['builder', 'builder'],
      ['failure type', 'failureType'],
    ];

    // check static field labels and values are displayed
    expectedStaticFields.forEach(([label, property]) => {
      const fieldLabel = screen.getByText(new RegExp(`^(${label})$`, 'i'));
      expect(fieldLabel).toBeInTheDocument();
      expect(fieldLabel.nextSibling?.textContent).toBe(
        `${mockAnalysis[property as keyof Analysis]}`
      );
    });

    // check the suspect range is displayed correctly
    const suspectRangeLabel = screen.getByText(
      new RegExp('^(suspect range)$', 'i')
    );
    expect(suspectRangeLabel).toBeInTheDocument();
    // const suspectRange = mockAnalysis.nthSectionResult?.remainingNthSectionRange?.lastPassed;
    // const suspectRangeEnd = mockAnalysis.nthSectionResult?.remainingNthSectionRange?.firstFailed;
    // const suspectRangeValue = mockAnalysis.suspectRange.linkText;
    // expect(suspectRangeLabel.nextElementSibling?.textContent).toBe(
    //   suspectRangeValue
    // );
    // expect(screen.getByText(suspectRangeValue).getAttribute('href')).toBe(
    //   mockAnalysis.suspectRange.url
    // );

    // check related bug links are displayed
    expect(
      screen.getByText(new RegExp('^(related bugs)$', 'i'))
    ).toBeInTheDocument();
    mockAnalysis.culpritAction?.forEach((action) => {
      if (action.bugUrl) {
        expect(screen.getByText(action.bugUrl).getAttribute('href')).toBe(
          action.bugUrl
        );
      }
    });
  });

  test('if there are no bugs, then related bugs section is not shown', async () => {
    let mockAnalysis = getMockAnalysis('2');
    mockAnalysis.culpritAction = [];

    const { container } = render(<AnalysisOverview analysis={mockAnalysis} />);

    await screen.findByTestId('analysis_overview_table_body');

    // check there are no bug links
    expect(screen.queryByText('Related bugs')).not.toBeInTheDocument();
    expect(container.getElementsByClassName('bugLink')).toHaveLength(0);
  });
});
