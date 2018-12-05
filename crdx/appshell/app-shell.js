import {MDCTopAppBar} from '@material/top-app-bar/index';
import {MDCDrawer} from '@material/drawer';
import {MDCRipple} from '@material/ripple';
import {MyElement} from './my-element';

window.addEventListener('load', () => {
  const drawer = MDCDrawer.attachTo(document.querySelector('.mdc-drawer'));
  const topAppBar = MDCTopAppBar.attachTo(document.getElementById('app-bar'));
  topAppBar.setScrollTarget(document.getElementById('main-content'));
  topAppBar.listen('MDCTopAppBar:nav', () => {
    drawer.open = !drawer.open;
  });
  const buttonRipple = new MDCRipple(document.querySelector('.mdc-button'));
});
