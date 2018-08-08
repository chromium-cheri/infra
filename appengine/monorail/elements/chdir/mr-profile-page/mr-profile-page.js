'use strict';

/**
 * `<mr-profile-page>`
 *
 * The main entry point for a Monorail Polymer profile.
 *
 */
class MrProfilePage extends Polymer.Element {
  static get is() {
    return 'mr-profile-page';
  }

  static get properties() {
    return {
      user: String,
      logoutUrl: String,
      loginUrl: String,
      viewedUser: String,
      viewedUserId: Number,
      token: String,
      lastVisitStr: String,
      starredUsers: Array,
    };
  }

  _checkStarredUsers(list){
    if(list.length != 0){
      return list;
    }else{
      return ["None"];
    }
  }
}

customElements.define(MrProfilePage.is, MrProfilePage);
