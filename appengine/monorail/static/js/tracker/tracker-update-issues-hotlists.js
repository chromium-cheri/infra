/* Copyright 2018 The Chromium Authors. All Rights Reserved.
 *
 * Use of this source code is governed by a BSD-style
 * license that can be found in the LICENSE file or at
 * https://developers.google.com/open-source/licenses/bsd
 */

/**
 * This file contains JS functions that support a dialog for adding and removing
 * issues from hotlists in Monorail.
 */


function ShowUpdateHotlistDialog() {
  _FetchHotlists().then(_BuildDialog);
}

async function _CreateNewHotlistWithIssues() {
  let selectedIssueRefs;
  if (window.issueRef) {
    selectedIssueRefs = [window.issueRef];
  } else {
    selectedIssueRefs = window._GetSelectedIssueRefs();
  }

  const name = await _CheckNewHotlistName();
  if (!name) {
    return;
  }

  const message = {
    name: name,
    summary: 'Hotlist of bulk added issues',
    issueRefs: selectedIssueRefs,
  };
  try {
    await window.prpcClient.call('monorail.Features', 'CreateHotlist', message);
  } catch (error) {
    window.onFailure(error);
    return;
  }

  const newHotlist = [name, window.CS_env.loggedInUserEmail];
  const newIssueHotlists = []
  window.issueHotlists.forEach(
      hotlist => newIssueHotlists.push(hotlist.split('_')));
  newIssueHotlists.push(newHotlist);
  window.onResponse([newHotlist], newIssueHotlists);
}

async function _UpdateIssuesInHotlists() {
  const hotlistRefsAdd = _GetSelectedHotlists(window.userHotlists);
  const hotlistRefsRemove = _GetSelectedHotlists(window.issueHotlists);
  if (hotlistRefsAdd.lenght === 0 && hotlistRefsRemove.length === 0) {
    alert('Please select/un-select some hotlists');
    return;
  }

  let selectedIssueRefs;
  if (window.issueRef) {
    selectedIssueRefs = [window.issueRef];
  } else {
    selectedIssueRefs = _GetSelectedIssueRefs();
  }

  if (hotlistRefsAdd.length > 0) {
    const message = {
      hotlistRefs: hotlistRefsAdd,
      issueRefs: selectedIssueRefs,
    };
    try {
      await window.prpcClient.call(
          'monorail.Features', 'AddIssuesToHotlists', message);
    } catch (error) {
      window.onFailure(error);
      return;
    }
    hotlistRefsAdd.forEach(hotlist => {
      window.issueHotlists.add(hotlist.name + '_' + hotlist.owner.user_id);
    });
  }

  if (hotlistRefsRemove.length > 0) {
    const message = {
      hotlistRefs: hotlistRefsRemove,
      issueRefs: selectedIssueRefs,
    };
    try {
      await window.prpcClient.call(
          'monorail.Features', 'RemoveIssuesFromHotlists', message);
    } catch (error) {
      window.onFailure(error);
      return;
    }
    hotlistRefsRemove.forEach(hotlist => {
      window.issueHotlists.delete(hotlist.name + '_' + hotlist.owner.user_id);
    });
  }

  const modifiedHotlists = hotlistRefsAdd.concat(hotlistRefsRemove).map(
      hotlist => [hotlist.name, hotlist.owner.user_id]);
  const newIssueHotlists = [];
  window.issueHotlists.forEach(
      hotlist => newIssueHotlists.push(hotlist.split('_')));

  window.onResponse(modifiedHotlists, newIssueHotlists);
}

async function _FetchHotlists() {
  const userHotlistsMessage = {
    user: {
      display_name: window.CS_env.loggedInUserEmail,
    }
  };
  const userHotlistsResponse = await window.prpcClient.call(
      'monorail.Features', 'ListHotlistsByUser', userHotlistsMessage);

  window.userHotlists = new Set();
  (userHotlistsResponse.hotlists || []).forEach(hotlist => {
    window.userHotlists.add(hotlist.name + '_' + hotlist.ownerRef.userId);
  });

  window.issueHotlists = new Set();
  if (window.issueRef) {
    const issueHotlistsMessage = {
      issue: window.issueRef,
    };
    const issueHotlistsResponse = await window.prpcClient.call(
        'monorail.Features', 'ListHotlistsByIssue', issueHotlistsMessage);
    (issueHotlistsResponse.hotlists || []).forEach(hotlist => {
      const hotlistRef = hotlist.name + '_' + hotlist.ownerRef.userId;
      if (window.userHotlists.has(hotlistRef)) {
        window.userHotlists.delete(hotlistRef);
        window.issueHotlists.add(hotlistRef);
      }
    });
  }
}

function _BuildDialog() {
  const table = $('js-hotlists-table');

  while (table.firstChild) {
    table.removeChild(table.firstChild);
  }

  if (window.issueHotlists.size > 0) {
    _UpdateRows(table, 'Remove issues from:', window.issueHotlists);
  }
  _UpdateRows(table, 'Add issues to:', window.userHotlists);
  _BuildCreateNewHotlist(table);

  $('save-issues-hotlists').addEventListener('click', _UpdateIssuesInHotlists);
  $('update-issues-hotlists').style.display = 'block';
}

function _BuildCreateNewHotlist(table) {
  const inputTr = document.createElement('tr');
  inputTr.classList.add('hotlist_rows');

  const inputCell = document.createElement('td');
  const input = document.createElement('input');
  input.setAttribute('id', 'text_new_hotlist_name');
  input.setAttribute('placeholder', 'New hotlist name');
  input.addEventListener('input', _CheckNewHotlistName);
  inputCell.appendChild(input);
  inputTr.appendChild(inputCell);

  const buttonCell = document.createElement('td');
  const button = document.createElement('button');
  button.setAttribute('id', 'create-new-hotlist');
  button.addEventListener('click', _CreateNewHotlistWithIssues);
  button.textContent = 'Create New Hotlist';
  button.disabled = true;
  buttonCell.appendChild(button);
  inputTr.appendChild(buttonCell);

  table.appendChild(inputTr);

  const feedbackTr = document.createElement('tr');
  feedbackTr.classList.add('hotlist_rows');

  const feedbackCell = document.createElement('td');
  feedbackCell.setAttribute('colspan', '2');
  const feedback = document.createElement('span');
  feedback.classList.add('fielderror');
  feedback.setAttribute('id', 'hotlistnamefeedback');
  feedbackCell.appendChild(feedback);
  feedbackTr.appendChild(feedbackCell);

  table.appendChild(feedbackTr);
}

function _UpdateRows(table, title, hotlists) {
  const tr = document.createElement('tr');
  tr.classList.add('hotlist_rows');
  const addCell = document.createElement('td');
  const add = document.createElement('b');
  add.textContent = title;
  addCell.appendChild(add);
  tr.appendChild(addCell);
  table.appendChild(tr);

  hotlists.forEach(hotlist => {
    const hotlistParts = hotlist.split('_');
    const name = hotlistParts[0];

    const tr = document.createElement('tr');
    tr.classList.add('hotlist_rows');

    const cbCell = document.createElement('td');
    const cb = document.createElement('input');
    cb.classList.add('checkRangeSelect');
    cb.setAttribute('id', 'cb_hotlist_' + hotlist);
    cb.setAttribute('type', 'checkbox');
    cbCell.appendChild(cb);

    const nameCell = document.createElement('td');
    const label = document.createElement('label');
    label.htmlFor = cb.id;
    label.textContent = name;
    nameCell.appendChild(label);

    tr.appendChild(cbCell);
    tr.appendChild(nameCell);
    table.appendChild(tr);
  });
}

async function _CheckNewHotlistName() {
  const name = $('text_new_hotlist_name').value;
  const checkNameResponse = await window.prpcClient.call(
      'monorail.Features', 'CheckHotlistName', {name});

  if (checkNameResponse.error) {
    $('hotlistnamefeedback').textContent = checkNameResponse.error;
    $('create-new-hotlist').disabled = true;
    return null;
  }

  $('hotlistnamefeedback').textContent = '';
  $('create-new-hotlist').disabled = false;
  return name;
}

/**
* Call GetSelectedIssuesRefs from tracker-editing.js and convert to an Array of
* IssueRef PBs.
*/
function _GetSelectedIssueRefs() {
  return GetSelectedIssuesRefs().map(issueRef => ({
    project_name: issueRef['project_name'],
    local_id: issueRef['id'],
  }));
}

/**
 * Get HotlistRef PBs for the hotlists that the user wants to add/remove the
 * selected issues to.
 */
function _GetSelectedHotlists(hotlists) {
  const selectedHotlistRefs = [];
  hotlists.forEach(hotlist => {
    const checkbox = $('cb_hotlist_' + hotlist);
    const hotlistParts = hotlist.split('_');
    if (checkbox && checkbox.checked) {
      selectedHotlistRefs.push({
        name: hotlistParts[0],
        owner: {
          user_id: hotlistParts[1],
        }
      });
    }
  });
  return selectedHotlistRefs;
}
