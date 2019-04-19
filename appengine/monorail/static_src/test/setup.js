import {resetState} from '../elements/redux/redux-mixin.js';

Mocha.beforeEach(() => {
  resetState();
});
