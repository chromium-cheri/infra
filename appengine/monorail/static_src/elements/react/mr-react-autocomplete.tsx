// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, property} from 'lit-element';
import PropTypes from 'prop-types';
import React, { SyntheticEvent } from 'react';
import ReactDOM from 'react-dom';
import {Provider, useSelector} from 'react-redux'

import {FilterOptionsState} from '@material-ui/core';
import Autocomplete from '@material-ui/core/Autocomplete';
import {createMuiTheme} from '@material-ui/core/styles';
import ThemeProvider from '@material-ui/core/styles/ThemeProvider';
import TextField from '@material-ui/core/TextField';

import {store} from 'reducers/base.js';
import * as projectV0 from 'reducers/projectV0.js';
import * as userV0 from 'reducers/userV0.js';
import {userRefsToDisplayNames} from 'shared/convertersV0.js';
import {arrayDifference} from 'shared/helpers.js';
import * as React from 'react';

export class MrReactAutocomplete extends LitElement {
  // Properties passed in through parent element.
  @property() label = '';
  @property() vocabularyName = '';
  @property() defaultValue = '';

  /** @override */
  createRenderRoot() {
    return this;
  }

  /** @override */
  connectedCallback() {
    super.connectedCallback();

    const theme = createMuiTheme({typography: {fontSize: 11.375}});
    const element = <Provider store={store}>
      <ThemeProvider theme={theme}>
        <ReactAutocomplete
          label={this.label}
          vocabularyName={this.vocabularyName}
          defaultValue={this.defaultValue}
          onInputChange={() => {this.dispatchEvent(new Event('change'))}}
        />
      </ThemeProvider>
    </Provider>;
    ReactDOM.render(element, this);
  }
}
customElements.define('mr-react-autocomplete', MrReactAutocomplete);

interface AutocompleteProps {
  label: string;
  vocabularyName: string;
  defaultValue?: string;
  onInputChange?: PropTypes.func;
}

function ReactAutocomplete({label, vocabularyName, defaultValue, onInputChange}: AutocompleteProps): React.ReactNode {
  return (
    <Autocomplete
      id={label}
      defaultValue={defaultValue}
      filterOptions={_filterOptions}
      freeSolo
      getOptionLabel={(option: string) => option}
      onInputChange={(_: SyntheticEvent, newValue: string) => {
        // This component is designed to be used in "controlled mode",
        // meaning a parent component keeps track of its state.
        // However, <mr-edit-metadata> is designed to work "uncontrolled",
        // meaning the source of truth is in the DOM. Therefore, set
        // the DOM every time this input value changes.
        // https://reactjs.org/docs/uncontrolled-components.html
        const input = document.getElementById(label);
        if (input) input.value = newValue;
        onInputChange();
      }}
      options={_options(vocabularyName)}
      renderInput={(params: any) =>
        <TextField {...params} variant="standard" size="small" />}
      renderOption={(props, option, {inputValue}) => {
        const match = option.match(_matchRegex(inputValue));
        if (match) {
          return <li {...props}>
            {match[1]}
            <span style={{fontWeight: 700}}>{match[2]}</span>
            {match[3]}
          </li>;
        }
        return <li {...props}>{option}</li>;
      }}
      style={{width: 'var(--mr-edit-field-width)'}}
    />
  );
}

function _filterOptions(options: string[], {inputValue, getOptionLabel}: FilterOptionsState<string>): string[] {
  const regex = _matchRegex(inputValue);
  const predicate = (option: string) => getOptionLabel(option).match(regex);
  return options.filter(predicate);
}

function _options(vocabularyName: string) {
  switch (vocabularyName) {
    case 'member':
      var visibleMembers = useSelector(projectV0.viewedVisibleMembers);
      var {userRefs = []} = visibleMembers;
      var users = userRefsToDisplayNames(userRefs);
      return users;
    case 'owner':
      var visibleMembers = useSelector(projectV0.viewedVisibleMembers);
      var {userRefs = [], groupRefs = []} = visibleMembers;
      var users = userRefsToDisplayNames(userRefs);
      const groups = userRefsToDisplayNames(groupRefs);
      // Remove groups from the list of all members.
      return arrayDifference(users, groups);
    case 'project':
      const userProjects = useSelector(userV0.projects);
      const {ownerOf = [], memberOf = [], contributorTo = []} = userProjects;
      return [...ownerOf, ...memberOf, ...contributorTo];
    default:
      throw new Error(`Unknown vocabulary name: ${vocabularyName}`);
  }
}

function _matchRegex(needle: string): RegExp {
  // Since we use needle to build a regular expression, we need to escape RE
  // characters. We match '-', '{', '$' and others in the needle and convert
  // them into "\-", "\{", "\$".
  const regexForRegexCharacters = /([\^*+\-\$\\\{\}\(\)\[\]\#?\.])/g;
  const modifiedPrefix = needle.replace(regexForRegexCharacters, '\\$1');

  // Match the modifiedPrefix anywhere as long as it is either at the very
  // beginning "Th" -> "The Hobbit", or comes immediately after a word separator
  // such as "Ga" -> "The-Great-Gatsby".
  const patternRegex = '^(.*\\W)?(' + modifiedPrefix + ')(.*)';
  const pattern = new RegExp(patternRegex, 'i' /* ignore case */);

  return pattern;
}
