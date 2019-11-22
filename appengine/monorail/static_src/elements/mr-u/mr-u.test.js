import {assert} from 'chai';
import {MrU} from './mr-u.js';

let element;

describe('mr-u', () => {
  beforeEach(() => {
    element = document.createElement('mr-u');
    document.body.appendChild(element);
  });

  it('initializes', () => {
    assert.instanceOf(element, MrU);
  });
});
