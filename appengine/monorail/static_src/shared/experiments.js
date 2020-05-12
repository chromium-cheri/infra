// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

/**
 * @fileoverview Manages the current user's participation in experiments (e.g.
 * phased rollouts).
 *
 * THIS FILE IS AN EARLY PROTOTYPE.
 *
 * The more mature design is under discussion:
 * http://doc/1rtYXq68WSlTNCzVJiSttLWF14CiK5sOlEef2JWAgheg
 */

/**
 * An Enum representing known expreriments.
 *
 * @typedef {string} Experiment
 */

/**
 * @type {Experiment}
 */
export const SLO_EXPERIMENT = 'slo';

/**
 * Gets data associated with the current user for the given experiment.
 *
 * @param {Experiment} experiment The experiment to check.
 * @return {Object} Key-value pairs associated with the experiment.
 */
export const getExperimentData = (experiment) => {
  switch (experiment) {
    case SLO_EXPERIMENT:
      return {'enabled': false};
    default:
      throw Error('Unknown experiment provided');
  }
};
