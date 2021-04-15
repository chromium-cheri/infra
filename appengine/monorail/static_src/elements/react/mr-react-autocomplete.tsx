// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, property} from 'lit-element';
import PropTypes from 'prop-types';
import React from 'react';
import ReactDOM from 'react-dom';
import {Provider, useSelector} from 'react-redux'

import {FilterOptionsState} from '@material-ui/core';
import Autocomplete, {
  AutocompleteChangeDetails, AutocompleteChangeReason,
  AutocompleteInputChangeReason, AutocompleteRenderGetTagProps,
  AutocompleteRenderInputParams, AutocompleteRenderOptionState,
} from '@material-ui/core/Autocomplete';
import Chip from '@material-ui/core/Chip';
import {createMuiTheme} from '@material-ui/core/styles';
import ThemeProvider from '@material-ui/core/styles/ThemeProvider';
import TextField from '@material-ui/core/TextField';

import {store} from 'reducers/base.js';
import * as projectV0 from 'reducers/projectV0.js';
import * as userV0 from 'reducers/userV0.js';
import {userRefsToDisplayNames} from 'shared/convertersV0.js';
import {arrayDifference} from 'shared/helpers.js';

type Vocabulary = 'component' | 'label' | 'member' | 'owner' | 'project' | '';

export class MrReactAutocomplete extends LitElement {
  // Required properties passed in from the parent element.
  // The <input> field "id" attribute. Called "label" to avoid name conflicts.
  @property() label: string = '';
  // The category of autocomplete options. See the type def for the full list.
  @property() vocabularyName: Vocabulary = '';

  // Optional properties passed in from the parent element.
  // The default value (or values, if multiple === true).
  @property() defaultValue?: string | string[] = undefined;
  // Values that show up as disabled chips.
  @property() fixedValue?: string[] = undefined;
  // True for a chip input that takes multiple values, false for a simple input.
  @property() multiple?: boolean = false;
  // Callback for input value changes.
  @property() onChange?: (
    event: React.SyntheticEvent,
    newValue: string | string[] | null,
    reason: AutocompleteChangeReason,
    details?: AutocompleteChangeDetails
  ) => void = undefined;

  /** @override */
  createRenderRoot() {
    return this;
  }

  /** @override */
  connectedCallback() {
    super.connectedCallback();

    const element = <Provider store={store}>
      <ThemeProvider theme={createMuiTheme({typography: {fontSize: 11.375}})}>
        <ReactAutocomplete
          label={this.label}
          vocabularyName={this.vocabularyName}
          defaultValue={this.defaultValue}
          fixedValue={this.fixedValue}
          multiple={this.multiple}
          onChange={this.onChange}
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
  defaultValue?: string | string[];
  fixedValue?: string[];
  multiple?: boolean;
  onChange?: PropTypes.func;
}

function ReactAutocomplete({label, vocabularyName, defaultValue = undefined, fixedValue = [], multiple = false, onChange = undefined}: AutocompleteProps): React.ReactNode {
  const components = useSelector(projectV0.componentsMap);
  const labels = useSelector(projectV0.labelDefs);
  const visibleMembers = useSelector(projectV0.viewedVisibleMembers);
  const userProjects = useSelector(userV0.projects);

  const initialState = multiple ? [...fixedValue, ...defaultValue] : defaultValue;
  const [value, setValue] = React.useState(initialState);

  const getDescription = vocabularyName === 'component' ?
    ((option: string): string => components.get(option).docstring || '') : undefined;

  return (
    <Autocomplete
      id={label}
      autoHighlight
      filterOptions={_filterOptions(getDescription)}
      filterSelectedOptions
      freeSolo
      multiple={multiple}
      onChange={_onChange(fixedValue, multiple, onChange, setValue)}
      onInputChange={_onInputChange(multiple, onChange, setValue)}
      options={_options(vocabularyName, components, labels, visibleMembers, userProjects)}
      renderInput={_renderInput()}
      renderOption={_renderOption(getDescription)}
      renderTags={_renderTags(fixedValue)}
      style={{width: 'var(--mr-edit-field-width)'}}
      value={value}
    />
  );
}

function _filterOptions(getDescription?: (option: string) => string) {
  return (options: string[], {inputValue, getOptionLabel}: FilterOptionsState<string>): string[] => {
    const regex = _matchRegex(inputValue);
    const predicate = (option: string) => {
      return getOptionLabel(option).match(regex) ||
        getDescription && getDescription(option).match(regex);
    }
    return options.filter(predicate);
  }
}

function _onChange(fixedValue: string[], multiple: boolean, onChange: PropTypes.func, setValue: any) {
  return (event: React.SyntheticEvent, newValue: string | string[] | null, reason: AutocompleteChangeReason, details?: AutocompleteChangeDetails) => {
    // Ensure that fixed values can't be removed.
    if (multiple) {
      setValue([
        ...fixedValue,
        ...newValue.filter((option: string) => fixedValue.indexOf(option) === -1),
      ]);
    } else {
      setValue(newValue);
    }
    // Propagate onChange callback.
    onChange(event, newValue, reason, details);
  };
}

function _onInputChange(multiple: boolean, onChange: PropTypes.func, setValue: any) {
  return (event: React.SyntheticEvent, newValue: string, reason: AutocompleteInputChangeReason) => {
    // Default Autocomplete behavior is to select an AC option on <Enter>.
    // Since we use freeSolo, we  want to trigger onChange when the user
    // free-types in the input field, not just when they hit <Enter>.
    // Doesn't apply to chip inputs, since <Enter> creates a chip, giving
    // the user visual feedback that they're entering a value.
    if (!multiple) {
      setValue(newValue);
      onChange(event, newValue, reason);
    }
  };
}

function _options(
  vocabularyName: string,
  components: Map<string, ComponentDef>,
  labels: LabelDef[],
  members: {userRefs: UserRef[], groupRefs?: UserRef[]},
  projects: {contributorTo: string[], memberOf: string[], ownerOf: string[]}
): string[] {
  switch (vocabularyName) {
    case 'component':
      return [...components.keys()];
    case 'label':
      return labels.map((label: LabelDef) => label.label);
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

function _renderInput() {
  return (params: AutocompleteRenderInputParams) =>
    <TextField {...params} variant="standard" size="small" />;
}

function _renderOption(getDescription?: (option: string) => string) {
  return (props: React.HTMLAttributes<HTMLLIElement>, option: string, {inputValue}: AutocompleteRenderOptionState) => {
    const matchValue = option.match(_matchRegex(inputValue));
    let optionTemplate = <>{option}</>;
    if (matchValue) {
      // Highlight the input text.
      optionTemplate = <>
          {matchValue[1]}
          <strong>{matchValue[2]}</strong>
          {matchValue[3]}
        </>;
    }
    const description = getDescription && getDescription(option);
    const matchDescription = description && description.match(_matchRegex(inputValue));
    let descriptionTemplate = <>{description}</>;
    if (matchDescription) {
      descriptionTemplate = <>
        {matchDescription[1]}
        <strong>{matchDescription[2]}</strong>
        {matchDescription[3]}
      </>;
    }
    return (
      <li {...props}>
        <span style={{ display: 'inline-block', minWidth: '40%', padding: '4px'}}>
          {optionTemplate}
        </span>
        {description &&
          <span style={{ display: 'inline-block', padding: '4px'}}>
            {descriptionTemplate}
          </span>
        }
      </li>
    );
  };
}

function _renderTags(fixedValue: string[]) {
  return (value: string[], getTagProps: AutocompleteRenderGetTagProps) => value.map((option: string, index: number) =>
    <Chip
      {...getTagProps({index})}
      label={option}
      disabled={fixedValue.includes(option)}
      size="small"
    />
  );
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
