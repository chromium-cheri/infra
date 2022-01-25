// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// this const is used on issue wizard lading page for render user role  options
export enum IssueWizardPersona {
  EndUser = 0,
  Developer = 1,
  Contributor = 2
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

export const OPERATING_SYSTEM_DETAIL = Object.freeze({
  [OperatingSystemList.Unknown]: {

  }
})

export enum BrowserList {
  Unknown = 0,
  Firefox = 1,
  Samsung = 2,
  Opera = 3,
  Explorer = 4,
  Trident = 5,
  EdgeLegacy = 6,
  EdgeChromium = 7,
  Chrome = 8,
  Safari = 9
}