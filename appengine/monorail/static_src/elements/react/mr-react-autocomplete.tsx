// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, property} from 'lit-element';
import React from 'react';
import ReactDOM from 'react-dom';
import {Provider, useSelector} from 'react-redux'

import {FilterOptionsState} from '@material-ui/core';
import Autocomplete, {
  AutocompleteChangeDetails, AutocompleteChangeReason,
  AutocompleteRenderGetTagProps, AutocompleteRenderInputParams,
  AutocompleteRenderOptionState,
} from '@material-ui/core/Autocomplete';
import Chip from '@material-ui/core/Chip';
import {createMuiTheme} from '@material-ui/core/styles';
import ThemeProvider from '@material-ui/core/styles/ThemeProvider';
import TextField from '@material-ui/core/TextField';
import {Value} from '@material-ui/core/useAutocomplete';

import {store} from 'reducers/base.js';
import * as projectV0 from 'reducers/projectV0.js';
import * as userV0 from 'reducers/userV0.js';
import {userRefsToDisplayNames} from 'shared/convertersV0.js';
import {arrayDifference} from 'shared/helpers.js';

type Vocabulary = 'component' | 'label' | 'member' | 'owner' | 'project' | '';


// TODO: Right now MrReactAutocomplete only takes strings as options.
// The underlying MUI Autocomplete component can take arbitrary objects,
// along with a `getOptionLabel` function that converts the object to a string
// for rendering. This is more powerful because the other metadata in the
// object can be used to get the state of the option, such as whether it should
// be disabled, or the description for matching. However, typing becomes
// trickier, since the value would then be of type `T | string`. The MUI
// Autocomplete library may export some types that are useful here.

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
  @property() fixedValues: string[] = [];
  // True for a chip input that takes multiple values, false for a simple input.
  @property() multiple: boolean = false;
  // Callback for input value changes.
  @property() onChange: (
    event: React.SyntheticEvent,
    newValue: string | string[] | null,
    reason: AutocompleteChangeReason,
    details?: AutocompleteChangeDetails
  ) => void = () => {};

  /** @override */
  createRenderRoot() {
    return this;
  }

  /** @override */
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
  vocabularyName: string;
  defaultValue?: string | string[];
  fixedValues: string[];
  multiple: boolean;
  onChange: (
    event: React.SyntheticEvent,
    value: Value<string, boolean, false, true>,
    reason: AutocompleteChangeReason,
    details?: AutocompleteChangeDetails<string>
  ) => void;
}

function ReduxAutocomplete(
  {label, vocabularyName, defaultValue, fixedValues, multiple, onChange}:
    ReduxAutocompleteProps
): React.ReactNode {
  const components = useSelector(projectV0.componentsMap);
  const labels = useSelector(projectV0.labelDefMap);
  const visibleMembers = useSelector(projectV0.viewedVisibleMembers);
  const userProjects = useSelector(userV0.projects);

  const getDescription = _getDescription(vocabularyName, components, labels);

  return <ReactAutocomplete
    label={label}
    defaultValue={defaultValue}
    fixedValues={fixedValues}
    multiple={multiple}
    onChange={onChange}
    getDescription={getDescription}
    getOptionLabel={(option: string) => option}
    options={_options(
      vocabularyName, components, labels, visibleMembers, userProjects)}
  />;
}

interface AutocompleteProps<T> {
  label: string;
  defaultValue?: Value<T, boolean, false, true>;
  fixedValues: T[];
  multiple: boolean;
  onChange: (
    event: React.SyntheticEvent,
    value: Value<T, boolean, false, true>,
    reason: AutocompleteChangeReason,
    details?: AutocompleteChangeDetails<T>
  ) => void;
  getDescription: (option: T) => string;
  getOptionLabel: (option: T) => string;
  options: T[];
}

function ReactAutocomplete<T>(
  {label, defaultValue, fixedValues, multiple, onChange,
    getDescription, getOptionLabel, options}: AutocompleteProps<T>
): React.ReactNode {
  const initialState =
    multiple ? [...fixedValues, ...defaultValue] : defaultValue;
  const [value, setValue] = React.useState(initialState);

  return <Autocomplete
    id={label}
    autoHighlight
    filterOptions={_filterOptions(getDescription)}
    filterSelectedOptions
    freeSolo
    getOptionLabel={getOptionLabel}
    multiple={multiple}
    onChange={_onChange(fixedValues, multiple, onChange, setValue)}
    options={options}
    renderInput={_renderInput()}
    renderOption={_renderOption(getDescription, getOptionLabel)}
    renderTags={_renderTags(fixedValues, getOptionLabel)}
    style={{width: 'var(--mr-edit-field-width)'}}
    value={value}
  />;
}

function _getDescription(
  vocabularyName: string,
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
  vocabularyName: string,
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

function _filterOptions<T>(getDescription: (option: T) => string) {
  return (
    options: T[],
    {inputValue, getOptionLabel}: FilterOptionsState<T>
  ): T[] => {
    const regex = _matchRegex(inputValue);
    const predicate = (option: T) => {
      return getOptionLabel(option).match(regex) ||
        getDescription(option).match(regex);
    }
    return options.filter(predicate);
  }
}

function _onChange<T, Multiple, DisableClearable, FreeSolo>(
  fixedValues: T[],
  multiple: Multiple,
  onChange: (
    event: React.SyntheticEvent,
    value: Value<T, Multiple, DisableClearable, FreeSolo>,
    reason: AutocompleteChangeReason,
    details?: AutocompleteChangeDetails<T>
  ) => void,
  setValue: (value: Value<T, Multiple, DisableClearable, FreeSolo>) => void
) {
  return (
    event: React.SyntheticEvent,
    newValue: Value<T, Multiple, DisableClearable, FreeSolo>,
    reason: AutocompleteChangeReason,
    details?: AutocompleteChangeDetails<T>
  ): void => {
    // Ensure that fixed values can't be removed.
    if (multiple) {
      setValue([
        ...fixedValues,
        ...newValue.filter((option: T) => fixedValues.indexOf(option) === -1),
      ]);
    } else {
      setValue(newValue);
    }
    // Propagate onChange callback.
    onChange(event, newValue, reason, details);
  }
}

function _renderInput() {
  return (params: AutocompleteRenderInputParams): React.ReactNode =>
    <TextField {...params} variant="standard" size="small" />;
}

function _renderOption<T>(
  getDescription: (option: T) => string,
  getOptionLabel: (option: T) => string
) {
  return (
    props: React.HTMLAttributes<HTMLLIElement>,
    option: T,
    {inputValue}: AutocompleteRenderOptionState
  ): React.ReactNode => {
    const label = getOptionLabel(option);
    const matchValue = label.match(_matchRegex(inputValue));
    let optionTemplate = <>{label}</>;
    if (matchValue) {
      // Highlight the input text.
      optionTemplate = <>
        {matchValue[1]}
        <strong>{matchValue[2]}</strong>
        {matchValue[3]}
      </>;
    }

    const description = getDescription(option);
    const matchDescription =
      description && description.match(_matchRegex(inputValue));
    let descriptionTemplate = <>{description}</>;
    if (matchDescription) {
      descriptionTemplate = <>
        {matchDescription[1]}
        <strong>{matchDescription[2]}</strong>
        {matchDescription[3]}
      </>;
    }

    return <li {...props}>
      <span style={{display: 'inline-block', minWidth: '30%'}}>
        {optionTemplate}
      </span>
      {description &&
        <span style={{display: 'inline-block'}}>
          {descriptionTemplate}
        </span>
      }
    </li>;
  };
}

function _renderTags<T>(
  fixedValues: T[], getOptionLabel: (option: T) => string
) {
  return (
    value: T[],
    getTagProps: AutocompleteRenderGetTagProps
  ): React.ReactNode => {
    return value.map((option, index) => <Chip
      {...getTagProps({index})}
      label={getOptionLabel(option)}
      disabled={fixedValues.includes(option)}
      size="small"
    />);
  }
}

function _matchRegex(needle: string): RegExp {
  // This code copied from ac.js.
  // Since we use needle to build a regular expression, we need to escape RE
  // characters. We match '-', '{', '$' and others in the needle and convert
  // them into "\-", "\{", "\$".
  const regexForRegexCharacters = /([\^*+\-\$\\\{\}\(\)\[\]\#?\.])/g;
  const modifiedPrefix = needle.replace(regexForRegexCharacters, '\\$1');

  // Match the modifiedPrefix anywhere as long as it is either at the very
  // beginning "Th" -> "The Hobbit", or comes immediately after a word separator
  // such as "Ga" -> "The-Great-Gatsby".
  const patternRegex = '^(.*\\W)?(' + modifiedPrefix + ')(.*)';
  return new RegExp(patternRegex, 'i' /* ignore case */);
}
