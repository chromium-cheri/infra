// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, property} from 'lit-element';
import React from 'react';
import ReactDOM from 'react-dom';
import {Provider, useSelector} from 'react-redux'

import {AutocompleteChangeDetails, AutocompleteChangeReason}
  from '@material-ui/core/Autocomplete';
import {createMuiTheme} from '@material-ui/core/styles';
import ThemeProvider from '@material-ui/core/styles/ThemeProvider';

import {store} from 'reducers/base.js';
import * as projectV0 from 'reducers/projectV0.js';
import * as userV0 from 'reducers/userV0.js';
import {userRefsToDisplayNames} from 'shared/convertersV0.js';
import {arrayDifference} from 'shared/helpers.js';

import {ReactAutocomplete} from 'elements/react/ReactAutocomplete';

type Vocabulary = 'component' | 'label' | 'member' | 'owner' | 'project' | '';


/**
 * A normal text input enhanced by a panel of suggested options.
 * `<mr-react-autocomplete>` wraps a React implementation of autocomplete
 * in a web component, suitable for embedding in a LitElement component
 * hierarchy. All parents must not use Shadow DOM. The supported autocomplete
 * option types are defined in type Vocabulary.
 */
export class MrReactAutocomplete extends LitElement {
  // Required properties passed in from the parent element.
  /** The `<input id>` attribute. Called "label" to avoid name conflicts. */
  @property() label: string = '';
  /** The autocomplete option type. See type Vocabulary for the full list. */
  @property() vocabularyName: Vocabulary = '';

  // Optional properties passed in from the parent element.
  /** The default value (or values, if `multiple === true`). */
  @property() defaultValue?: string | string[] = undefined;
  /** Values that show up as disabled chips. */
  @property() fixedValues: string[] = [];
  /** True for chip input that takes multiple values, false for single input. */
  @property() multiple: boolean = false;
  /** Callback for input value changes. */
  @property() onChange: (
    event: React.SyntheticEvent,
    newValue: string | string[] | null,
    reason: AutocompleteChangeReason,
    details?: AutocompleteChangeDetails
  ) => void = () => {};

  createRenderRoot() {
    return this;
  }

  connectedCallback() {
    super.connectedCallback();

    const element = <Provider store={store}>
      <ThemeProvider theme={createMuiTheme({typography: {fontSize: 11.375}})}>
        <ReduxAutocomplete
          label={this.label}
          vocabularyName={this.vocabularyName}
          defaultValue={this.defaultValue}
          fixedValues={this.fixedValues}
          multiple={this.multiple}
          onChange={this.onChange}
        />
      </ThemeProvider>
    </Provider>;
    ReactDOM.render(element, this);
  }
}
customElements.define('mr-react-autocomplete', MrReactAutocomplete);

interface ReduxAutocompleteProps {
  label: string;
  vocabularyName: Vocabulary;
  defaultValue?: string | string[];
  fixedValues: string[];
  multiple: boolean;
  onChange: (
    event: React.SyntheticEvent,
    value: string | string[] | null,
    reason: AutocompleteChangeReason,
    details?: AutocompleteChangeDetails<string>
  ) => void;
}

/**
 * A wrapper around ReactAutocomplete that pulls the autocomplete options and
 * descriptions from the Redux store. The supported autocomplete types are
 * declared in the Vocabulary typedef.
 */
function ReduxAutocomplete(
  {label, vocabularyName, defaultValue, fixedValues, multiple, onChange}:
    ReduxAutocompleteProps
): React.ReactNode {
  const components = useSelector(projectV0.componentsMap);
  const labels = useSelector(projectV0.labelDefMap);
  const visibleMembers = useSelector(projectV0.viewedVisibleMembers);
  const userProjects = useSelector(userV0.projects);

  const getOptionDescription =
    _getOptionDescription(vocabularyName, components, labels);
  const options =
    _options(vocabularyName, components, labels, visibleMembers, userProjects);

  return <ReactAutocomplete
    label={label}
    defaultValue={defaultValue}
    fixedValues={fixedValues}
    multiple={multiple}
    onChange={onChange}
    getOptionDescription={getOptionDescription}
    getOptionLabel={(option: string) => option}
    options={options}
  />;
}

function _getOptionDescription(
  vocabularyName: Vocabulary,
  components: Map<string, ComponentDef>,
  labels: Map<string, LabelDef>
): (option: string) => string {
  switch (vocabularyName) {
    case 'component':
      return (option) => {
        const component = components.get(option);
        return component && component.docstring || '';
      }
    case 'label':
      return (option) => {
        const label = labels.get(option);
        return label && label.docstring || '';
      }
    default:
      return () => '';
  }
}

function _options(
  vocabularyName: Vocabulary,
  components: Map<string, ComponentDef>,
  labels: Map<string, LabelDef>,
  members: {userRefs: UserRef[], groupRefs?: UserRef[]},
  projects: {contributorTo: string[], memberOf: string[], ownerOf: string[]}
): string[] {
  switch (vocabularyName) {
    case 'component':
      return [...components.keys()];
    case 'label':
      // The label map keys are lowercase. Use the LabelDef label name instead.
      return [...labels.values()].map((labelDef: LabelDef) => labelDef.label);
    case 'member':
      var {userRefs = []} = members;
      var users = userRefsToDisplayNames(userRefs);
      return users;
    case 'owner':
      var {userRefs = [], groupRefs = []} = members;
      var users = userRefsToDisplayNames(userRefs);
      const groups = userRefsToDisplayNames(groupRefs);
      // Remove groups from the list of all members.
      return arrayDifference(users, groups);
    case 'project':
      const {ownerOf = [], memberOf = [], contributorTo = []} = projects;
      return [...ownerOf, ...memberOf, ...contributorTo];
    default:
      throw new Error(`Unknown vocabulary name: ${vocabularyName}`);
  }
}
