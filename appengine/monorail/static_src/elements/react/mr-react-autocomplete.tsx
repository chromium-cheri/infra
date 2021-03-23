// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, property} from 'lit-element';
import Autocomplete from '@material-ui/core/Autocomplete';
import {createFilterOptions} from '@material-ui/core/Autocomplete';
import {createMuiTheme} from '@material-ui/core/styles';
import TextField from '@material-ui/core/TextField';
import ThemeProvider from '@material-ui/core/styles/ThemeProvider';
import * as React from 'react';
import ReactDOM from 'react-dom';

import {connectStore} from 'reducers/base.js';
import * as projectV0 from 'reducers/projectV0.js';
import * as userV0 from 'reducers/userV0.js';
import {userRefsToDisplayNames} from 'shared/convertersV0.js';
import {arrayDifference} from 'shared/helpers.js';

type UserProjects = {
  ownerOf: Array<string>,
  memberOf: Array<string>,
  contributorTo: Array<string>,
};
type VisibleMembers = {userRefs: Array<UserRef>, groupRefs: Array<UserRef>};

/**
 * `<mr-react-autocomplete>`
 *
 * TODO: Description
 *
 */
export class MrReactAutocomplete extends connectStore(LitElement) {
  // Properties passed in through parent element.
  @property() label = '';
  @property() defaultValue = '';
  @property() vocabularyName = '';

  // Internal properties.
  @property() vocabularies: {[vocabularyName: string]: Array<string>} = {};

  @property() getOptionLabel = (option:string) => option;
  @property() renderInput = (params:any) => <TextField
    {...params} variant="standard" size="small" />;

  /** @override */
  createRenderRoot() {
    return this;
  }

  /** @override */
  connectedCallback() {
    super.connectedCallback();
    // ReactDOM.render(this.createElement(), this);
  }

  /** @override */
  update(changedProperties: Map<string, any>) {
    const element = this.createElement();
    if (changedProperties.has('label')) {
      element.props['id'] = this.label;
    }
    if (changedProperties.has('defaultValue')) {
      element.props['defaultValue'] = this.defaultValue;
    }
    if (changedProperties.has('vocabularies') ||
        changedProperties.has('vocabularyName')) {
      element.props['options'] = this.vocabularies[this.vocabularyName];
    }

    const theme = createMuiTheme({typography: {fontSize: 11.375}});
    const themedElement = <ThemeProvider theme={theme}>
      {element}
    </ThemeProvider>;
    ReactDOM.render(themedElement, this);
  }

  /**
   * Foobar.
   * @return {Element}
   */
  createElement() {
    return <Autocomplete
      filterOptions={createFilterOptions({
        matchFrom: 'start',
      })}
      getOptionLabel={this.getOptionLabel}
      onChange={() => {
        this.dispatchEvent(new Event('change'));
      }}
      options={[]}
      renderInput={this.renderInput}
      style={{width: 'var(--mr-edit-field-width)'}}
    />;
  }

  /** @override */
  stateChanged(state: any) {
    const visibleMembers = projectV0.viewedVisibleMembers(state);
    const userProjects = userV0.projects(state);
    this.vocabularies = {
      project: this._setupProjectVocabulary(userProjects),
      member: this._setupMemberVocabulary(visibleMembers),
      owner: this._setupOwnerVocabulary(visibleMembers),
    };
  }

  // TODO(zhangtiff): Move this logic into selectors to prevent computing
  // vocabularies for every single instance of autocomplete.
  /**
   * Foobar.
   * @param {UserProjects} userProjects Foobar.
   * @return {string[]}
   */
  _setupProjectVocabulary(userProjects: UserProjects) {
    const {ownerOf = [], memberOf = [], contributorTo = []} = userProjects;
    const strings = [...ownerOf, ...memberOf, ...contributorTo];
    return strings;
  }

  /**
   * Foobar.
   * @param {VisibleMembers} visibleMembers Foobar.
   * @return {string[]}
   */
  _setupMemberVocabulary(visibleMembers: VisibleMembers) {
    const {userRefs = []} = visibleMembers;
    return userRefsToDisplayNames(userRefs);
  }

  /**
   * Foobar.
   * @param {VisibleMembers} visibleMembers Foobar.
   * @return {string[]}
   */
  _setupOwnerVocabulary(visibleMembers: VisibleMembers) {
    const {userRefs = [], groupRefs = []} = visibleMembers;
    const groups = userRefsToDisplayNames(groupRefs);
    const users = userRefsToDisplayNames(userRefs);

    // Remove groups from the list of all members.
    const owners = arrayDifference(users, groups);
    return owners;
  }
}

customElements.define('mr-react-autocomplete', MrReactAutocomplete);
