// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// this const is used on issue wizard lading page for render user role  options
export enum IssueWizardPersona {
  EndUser = "EndUser",
  Developer = "Developer",
  Contributor = "Contributor",
};


export const ISSUE_WIZARD_PERSONAS_DETAIL  = Object.freeze({
  [IssueWizardPersona.EndUser]: {
    name: 'End User',
    description: 'I am a user trying to do something on a website.',
  },
  [IssueWizardPersona.Developer]: {
    name: 'Web Developer',
    description: 'I am a web developer trying to build something.',
  },
  [IssueWizardPersona.Contributor]: {
    name: 'Chromium Contributor',
    description: 'I know about a problem in specific tests or code.',
  }
});

export enum CustomQuestionType {
  EMPTY, // this is used to define there is no subquestions
  Text,
  Input,
  Select,
}
export type CustomQuestion = {
  type: CustomQuestionType,
  question: string,
  options?: string[],
  subQuestions?: CustomQuestion[],
};

export type IssueCategory = {
  name: string,
  persona: IssueWizardPersona,
  enabled: boolean,
  customQuestions?: CustomQuestion[],
};

export enum OperatingSystemList {
  Unknown = 0,
  MacOS = 1,
  iOS = 2,
  Windows = 3,
  Android = 4,
  Linux = 5
}

export const OS_LIST = [
  {
    value: 'Unknown/Other',
    label: 'Unknown/Other',
  },
  {
    value: 'Mac OS',
    label: 'Mac OS',
  },
  {
    value: 'iOS',
    label: 'iOS',
  },
  {
    value: 'Windows',
    label: 'Windows',
  },
  {
    value: 'Android',
    label: 'Android',
  },
  {
    value: 'Linux',
    label: 'Linux',
  },

]

export const BROWSER_LIST = [
  {
    value: 'Mozilla Firefox',
    label: 'Mozilla Firefox',
  },
  {
    value: 'Samsung Internet',
    label: 'Samsung Internet',
  },
  {
    value: 'Opera',
    label: 'Opera',
  },
  {
    value: 'Microsoft Internet Explorer',
    label: 'Microsoft Internet Explorer',
  },
  {
    value: 'Microsoft Edge (Legacy)',
    label: 'Microsoft Edge (Legacy)',
  },
  {
    value: 'Microsoft Edge (Chromium)',
    label: 'Microsoft Edge (Chromium)',
  },
  {
    value: 'Google Chrome or Chromium',
    label: 'Google Chrome or Chromium',
  },
  {
    value: 'Apple Safari',
    label: 'Apple Safari',
  },
]