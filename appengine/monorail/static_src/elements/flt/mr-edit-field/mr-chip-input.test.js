// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {assert} from 'chai';
import {MrChipInput} from './mr-chip-input.js';
import {flush} from '@polymer/polymer/lib/utils/flush.js';

let element;

suite('mr-chip-input', () => {
  setup(() => {
    element = document.createElement('mr-chip-input');
    document.body.appendChild(element);
  });

  teardown(() => {
    document.body.removeChild(element);
  });

  test('initializes', () => {
    assert.instanceOf(element, MrChipInput);
  });

  test('adding values creates chips', () => {
    element.setValues(['hello', 'world']);

    flush();

    assert.equal(element.shadowRoot.querySelectorAll('chops-chip').length, 2);
    assert.deepEqual(
      element.getValues(), ['hello', 'world']);
  });

  test('immutable values render', () => {
    element.immutableValues = ['dont', 'change', 'me'];
    element.setValues(['hello', 'world']);

    flush();

    const chips = element.shadowRoot.querySelectorAll('chops-chip');
    assert.equal(chips.length, 5);
    assert.include(chips[0].textContent, 'dont');
    assert.include(chips[1].textContent, 'change');
    assert.include(chips[2].textContent, 'me');
    assert.include(chips[3].textContent, 'hello');
    assert.include(chips[4].textContent, 'world');
    assert.deepEqual(
      element.getValues(), ['hello', 'world']);
  });

  test('chip input is focused when chip is focused', () => {
    element.setValues(['hello', 'removeValue', 'world']);

    flush();

    const chips = element.shadowRoot.querySelectorAll('chops-chip');

    chips[1].focus();
    flush();

    assert.isTrue(element.hasAttribute('focused'));

    chips[1].blur();
    flush();

    assert.isFalse(element.hasAttribute('focused'));

    chips[0].focus();
    chips[2].focus();
    flush();

    assert.isTrue(element.hasAttribute('focused'));
  });

  test('chip input is focused when add value input is focused', () => {
    const input = element.shadowRoot.querySelector('.add-value');

    input.focus();
    flush();

    assert.isTrue(element.hasAttribute('focused'));

    input.blur();
    flush();

    assert.isFalse(element.hasAttribute('focused'));
  });

  test('clicking close button removes chip', () => {
    element.setValues(['hello', 'removeValue', 'world']);

    flush();

    const chips = element.shadowRoot.querySelectorAll('chops-chip');
    chips[1].clickIcon();

    flush();

    assert.equal(element.shadowRoot.querySelectorAll('chops-chip').length, 2);
    assert.deepEqual(
      element.getValues(), ['hello', 'world']);
  });

  test('pressing left arrow key with chip focused changes focus', () => {
    element.setValues(['hello', 'middle', 'world']);

    flush();

    const chips = element.shadowRoot.querySelectorAll('chops-chip');
    chips[1].focus();

    element._interactWithChips({
      target: chips[1],
      key: 'ArrowLeft',
    });

    // Chip in front is focused.
    assert.equal(element.shadowRoot.activeElement, chips[0]);

    element._interactWithChips({
      target: chips[0],
      key: 'ArrowLeft',
    });

    // Focus not changed if already at the beginning of the input.
    assert.equal(element.shadowRoot.activeElement, chips[0]);

    assert.equal(element.shadowRoot.querySelectorAll('chops-chip').length, 3);
    assert.deepEqual(
      element.getValues(), ['hello', 'middle', 'world']);
  });

  test('pressing right arrow key with chip focused changes focus', () => {
    element.setValues(['hello', 'middle', 'world']);

    flush();

    const chips = element.shadowRoot.querySelectorAll('chops-chip');
    chips[1].focus();

    element._interactWithChips({
      target: chips[1],
      key: 'ArrowRight',
    });

    assert.equal(element.shadowRoot.activeElement, chips[2]);

    element._interactWithChips({
      target: chips[2],
      key: 'ArrowRight',
    });

    // Moves to the input.
    assert.equal(element.shadowRoot.activeElement,
      element.shadowRoot.querySelector('.add-value'));

    assert.equal(element.shadowRoot.querySelectorAll('chops-chip').length, 3);
    assert.deepEqual(
      element.getValues(), ['hello', 'middle', 'world']);
  });

  test('pressing left arrow key from input moves to last chip', () => {
    element.setValues(['hello', 'middle', 'world']);

    flush();

    const input = element.shadowRoot.querySelector('.add-value');

    input.focus();

    element._interactWithChipsFromInput({
      target: input,
      key: 'ArrowLeft',
      stopPropagation: () => {},
    });

    const chips = element.shadowRoot.querySelectorAll('chops-chip');
    assert.equal(element.shadowRoot.activeElement, chips[2]);

    assert.equal(element.shadowRoot.querySelectorAll('chops-chip').length, 3);
    assert.deepEqual(
      element.getValues(), ['hello', 'middle', 'world']);
  });

  test('pressing backspace from input deletes last chip', () => {
    element.setValues(['hello', 'middle', 'world']);

    flush();

    const input = element.shadowRoot.querySelector('.add-value');

    input.focus();

    element._interactWithChipsFromInput({
      target: input,
      key: 'Backspace',
      stopPropagation: () => {},
    });

    flush();

    assert.equal(element.shadowRoot.activeElement, input);

    assert.equal(element.shadowRoot.querySelectorAll('chops-chip').length, 2);
    assert.deepEqual(
      element.getValues(), ['hello', 'middle']);
  });

  test('pressing backspace with chip focused deletes chip', () => {
    element.setValues(['hello', 'removeValue', 'world']);

    flush();

    const chips = element.shadowRoot.querySelectorAll('chops-chip');
    chips[1].focus();

    element._interactWithChips({
      target: chips[1],
      key: 'Backspace',
    });

    flush();

    // Chip in front is focused.
    assert.equal(element.shadowRoot.activeElement, chips[0]);

    assert.equal(element.shadowRoot.querySelectorAll('chops-chip').length, 2);
    assert.deepEqual(
      element.getValues(), ['hello', 'world']);
  });

  test('pressing backspace on last chip focuses add value input', () => {
    element.setValues(['removeValue']);

    flush();

    const chips = element.shadowRoot.querySelectorAll('chops-chip');
    chips[0].focus();

    element._interactWithChips({
      target: chips[0],
      key: 'Backspace',
    });

    flush();

    // Input is focused.
    assert.equal(element.shadowRoot.activeElement,
      element.shadowRoot.querySelector('.add-value'));
    assert.equal(element.shadowRoot.querySelectorAll('chops-chip').length, 0);
    assert.deepEqual(
      element.getValues(), []);
  });

  test('input values with commas are turned into chips', () => {
    // Simulate user input.
    const input = element.shadowRoot.querySelector('.add-value');
    input.value = 'jaunty;jackalope,, jumps joyously!';

    // Because simulating keyboard input is diffcult, we run element's onkeyup
    // handler directly.
    element._chipifyNewValues();

    flush();

    assert.equal(element.shadowRoot.querySelectorAll('chops-chip').length, 4);
    assert.deepEqual(
      element.getValues(), ['jaunty', 'jackalope', 'jumps', 'joyously!']);
  });

  test('getValues finds trailing non-chip value', () => {
    const input = element.shadowRoot.querySelector('.add-value');
    element.values = ['test', 'chip2'];

    flush();
    assert.equal(element.shadowRoot.querySelectorAll('chops-chip').length, 2);

    input.value = 'blah-no-delimiter';

    flush();
    assert.equal(element.shadowRoot.querySelectorAll('chops-chip').length, 2);

    assert.deepEqual(
      element.getValues(), ['test', 'chip2', 'blah-no-delimiter']);
  });
});
