// Constants shared between the different elements.
export const timeFormat = 'y-MM-dd HH:mm ZZZZ';
export const durationFormat = 'd days hh hours mm minutes';
export const zone = 'America/Los_Angeles';
export const Shifts = {
  fromAttribute: (value) => {
    let result;
    try {
      result = JSON.parse(value);
    } catch (x) {
      result = value;
      console.warn(`Could not JSON.parse value ${value}`);
    }
    return result;
  },
};
export const TimeZones = [
  {name: 'America/Los_Angeles', description: 'Mountain View'},
  {name: 'America/New_York', description: 'New York'},
  {name: 'Asia/Tokyo', description: 'Tokyo'},
  {name: 'Australia/Sydney', description: 'Sydney'},
  {name: 'EST', description: 'EST'},
  {name: 'Europe/Paris', description: 'Paris'},
  {name: 'Europe/Stockholm', description: 'Stockholm'},
  {name: 'US/Pacific', description: 'PST'},
  {name: 'UTC', description: 'UTC'},
];
export const BugList = 'https://bugs.chromium.org/p/chromium/issues/entry?components=Infra%3EProdTech%3ERotation';
export const MaterialLight = `
<link rel="stylesheet" href="https://fonts.googleapis.com/icon?family=Material+Icons">
<link rel="stylesheet" href="https://code.getmdl.io/1.3.0/material.indigo-pink.min.css">
<script defer src="https://code.getmdl.io/1.3.0/material.min.js"></script>
`;
