/* Copyright 2019 The Chromium Authors. All rights reserved.
 * Use of this source code is governed by a BSD-style license that can be
 * found in the LICENSE file.
 */

/**
 * Form submission function for switching platforms.
 *
 * Allows for #platform_select to optionally populate
 * two fields of the form if '#' is present in the value.
 */
function switchPlatform() { // eslint-disable-line no-unused-vars
  const form = document.getElementById('platform_select_form');
  const select = document.getElementById('platform_select');
  const option = select.options[select.selectedIndex];
  if (option.value.indexOf('#') > -1) {
    const platform = option.value.split('#')[0];
    const revision = option.value.split('#')[1];
    const ref = option.value.split('#')[2];
    option.value = platform;
    const revisionField = document.createElement('input');
    revisionField.setAttribute('type', 'hidden');
    revisionField.setAttribute('name', 'revision');
    revisionField.setAttribute('value', revision);
    form.appendChild(revisionField);
    const refField = document.createElement('input');
    refField.setAttribute('type', 'hidden');
    refField.setAttribute('name', 'ref');
    refField.setAttribute('value', ref);
    form.appendChild(refField);
  }
  const refField = document.createElement('input');
  refField.setAttribute('type', 'hidden');
  refField.setAttribute('name', 'ref');
  refField.setAttribute('value', option.ref);
  form.appendChild(refField);
  form.submit();
}
