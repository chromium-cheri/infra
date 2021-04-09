import * as React from 'react';
import { useSelector } from 'react-redux';
import { savePreferences, selectPreferences } from './preferencesSlice';

interface Props {
  children: React.ReactNode;
}

const PreferencesStore: React.FunctionComponent<Props> = (props: Props) => {
  const preferences = useSelector(selectPreferences);

  savePreferences(preferences);

  return <React.Fragment>{props.children}</React.Fragment>;
};

export default PreferencesStore;
