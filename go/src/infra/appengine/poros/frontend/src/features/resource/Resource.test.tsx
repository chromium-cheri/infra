import { fireEvent, render, screen, waitForElement } from '@testing-library/react';
import { Resource } from './Resource';
import { Provider } from 'react-redux';
import { store } from '../../app/store';
import { setRightSideDrawerOpen } from '../utility/utilitySlice';
import userEvent from '@testing-library/user-event';

test('Renders resource creation form', () => {
  const resourceForm = render(<Provider store={store}><Resource /></Provider>);

  const formHeading = resourceForm.container.querySelector("#form-heading");
  expect(formHeading).toBeInTheDocument();

  const nameField = screen.getByTestId("name");
  expect(nameField).toBeInTheDocument();

  const descriptionField = screen.getByTestId("description");
  expect(descriptionField).toBeInTheDocument();

  const imageField = resourceForm.container.querySelector("#image");
  expect(imageField).toBeInTheDocument();

  const operatingSystemField = resourceForm.container.querySelector("#OperatingSystem");
  expect(operatingSystemField).toBeInTheDocument();

  const resourceIdField = resourceForm.container.querySelector("#resourceid");
  expect(resourceIdField).toBeInTheDocument();

  const cancelButton = resourceForm.container.querySelector("#cancel-button");
  expect(cancelButton).toBeInTheDocument();

  const saveButton = resourceForm.container.querySelector("#save-button");
  expect(saveButton).toBeInTheDocument();
});

test('ResourceId field should be disabled', () => {
  const resourceForm = render(<Provider store={store}><Resource /></Provider>);

  const resourceIdField = resourceForm.container.querySelector("#resourceid");
  expect(resourceIdField).toBeDisabled();
});

test ('Clicking on cancel button alters the state', () => {
  render(<Provider store={store}><Resource /></Provider>);
  store.dispatch(setRightSideDrawerOpen())
  expect(store.getState().utility.rightSideDrawerOpen).toBe(true);
  const cancelButton = screen.getByText("Cancel");
  fireEvent.click(cancelButton);
  expect(store.getState().utility.rightSideDrawerOpen).toBe(false);
});

test('Adding text to Name Field Alters State', () => {
  render(<Provider store={store}><Resource /></Provider>);
  expect(store.getState().resource.record.name).toBe("");
  const nameField = screen.getByTestId("name");
  userEvent.type(nameField, "Test Resource 1");
  expect(store.getState().resource.record.name).toBe("Test Resource 1");
});

test('Adding text to Description Field Alters State', () => {
  render(<Provider store={store}><Resource /></Provider>);
  expect(store.getState().resource.record.description).toBe("");
  const descriptionField = screen.getByTestId("description");
  userEvent.type(descriptionField, "Test Resource Description");
  expect(store.getState().resource.record.description).toBe("Test Resource Description");
});

test('Selecting a VM image Alters State', async() => {
  render(<Provider store={store}><Resource /></Provider>);
  expect(store.getState().resource.record.image).toBe("");
  const imageField = screen.getByTestId("image");
  const select = await waitForElement(() =>
    screen.getByTestId("image")
  );

  select.nodeValue = "image-1"
  fireEvent.change(select)
  console.log(store.getState().resource.record)
});
