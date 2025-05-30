/* Copyright 2019 The Chromium Authors. All rights reserved.
 * Use of this source code is governed by a BSD-style license that can be
 * found in the LICENSE file.
 */

async function fetchSucceededTestTypes(platform, revision) {
  let url;
  if (platform == 'fuzz') {
    url = 'https://code-coverage-data.storage.googleapis.com/fuzz-targets/libfuzzer/' + revision + '/libfuzzer.json';
  } else {
    url = 'https://code-coverage-data.storage.googleapis.com/fuzz-targets/centipede/' + revision +'/centipede.json';
  }
  const response = await fetch(url, {
    method: 'POST',
    headers: {
      'Accept': 'application/json',
      'Content-Type': 'application/json',
    },
  });
  const data = await response.json();
  return data;
}

async function fetchAllTestTypes(platform) {
  let url;
  if (platform == 'fuzz') {
    url = 'https://code-coverage-data.storage.googleapis.com/fuzz-targets/libfuzzer/libfuzzer_all.json';
  } else {
    url = 'https://code-coverage-data.storage.googleapis.com/fuzz-targets/centipede/centipede_all.json';
  }
  const response = await fetch(url, {
    method: 'POST',
    headers: {
      'Accept': 'application/json',
      'Content-Type': 'application/json',
    },
  });
  const data = await response.json();
  return data;
}

function populateTestTypes(data) {
  const selectElement = document.getElementById('test_suite_type_select');

  data.forEach((item) => {
    const option = document.createElement('option');
    option.value = item.value;
    option.text = item.text;
    selectElement.appendChild(option);
  });
}

/**
 * Form submission function for switching platforms.
 *
 * Allows for #platform_select to optionally populate
 * two fields of the form if '#' is present in the value.
 */
function switchPlatform() { // eslint-disable-line no-unused-vars
  const form = document.getElementById('platform_select_form');
  const select = document.getElementById('platform_select');
  const platform = select.options[select.selectedIndex];
  if ('revision' in platform) {
    const revisionField = document.createElement('input');
    revisionField.setAttribute('type', 'hidden');
    revisionField.setAttribute('name', 'revision');
    revisionField.setAttribute('value', platform.revision);
    form.appendChild(revisionField);
  }

  if (platform.value in ['centipede', 'fuzz']) {
    /**
     * When switch to centipede or fuzz, always display all coverage first,
     * then fetch the per target test type from remote and populate the
     * dropdown select to make it selectable.
     */
    const testTypes = document.getElementById('test_suite_type_select');
    testTypes.forEach((option) => option.remove());
    const option = document.createElement('option');
    option.value = 'any';
    option.text = 'All Tests(Unit+WPT+UI+Browser...literally everything)';
    testTypes.appendChild(option);
    testTypes.value = 'any';
    const revision = document.getElementById('revision').getAttribute('data-revision');
    const TestTypesPromise = fetchSuccessedTestTypes(platform, revision);
    TestTypesPromise.then((data) => {
      populateTestTypes(data);
    }).catch((error) => {
      console.error('Error fetching data:', error);
    });
  } else {
    const testTypes = document.getElementById('test_suite_type_select');
    const numberOfOptions = test_types.options.length;
    if (numberOfOptions > 2) {
      /**
       * When switch away from centipede or libfuzzer, remove all current
       * test types as they only make sense for these two platforms. Add
       * any and unit, and make any the one currently selected.
       */
      testTypes.forEach((option) => option.remove());
      const option = document.createElement('option');
      option.value = 'any';
      option.text = 'All Tests(Unit+WPT+UI+Browser...literally everything)';
      testTypes.appendChild(option);
      option = document.createElement('option');
      option.value = 'unit';
      option.text = 'Unit Tests only';
      testTypes.appendChild(option);
      testTypes.value = 'any';
    }
  }
  form.submit();
}

/**
 * Form submission function for switching test types or View.
 *
 * Allows for #platform_select to optionally populate
 * two fields of the form if '#' is present in the value.
 */
function switchTestTypeOrView() { // eslint-disable-line no-unused-vars
  const form = document.getElementById('platform_select_form');
  const select = document.getElementById('platform_select');
  const option = select.options[select.selectedIndex];
  if ('revision' in option) {
    const revisionField = document.createElement('input');
    revisionField.setAttribute('type', 'hidden');
    revisionField.setAttribute('name', 'revision');
    revisionField.setAttribute('value', option.revision);
    form.appendChild(revisionField);
  }
  form.submit();
}
