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

(function (window) {
  'use strict';

  function CheckNewHotlistName() {
    const name = $('text_new_hotlist_name').value;
    const checkNamePromise = window.prpcClient.call(
        'monorail.Features', 'CheckHotlistName', {name});
    return checkNamePromise.then(response => {
      $('hotlistnamefeedback').textContent = '';
      $('create-new-hotlist').disabled = false;
      return name;
    }).catch(error => {
      $('hotlistnamefeedback').textContent = error.description;
      $('create-new-hotlist').disabled = true;
    });
  }

  class UpdateHotlistsDialog {
    constructor(opt_issueRef) {
      // An optional IssueRef. If given, we will not check for selected issues
      // and add/remove this issue only from the hotlists.
      this.issueRef = opt_issueRef;
      // Hotlists the user is owner of (and the issue is NOT part of).
      this.userHotlists = null;
      // Hotlists which this.issueRef is part of (and the user is owner of).
      this.issueHotlists = null;

      $('cancel-update-hotlists').addEventListener('click', function() {
        $('update-issues-hotlists').style.display = 'none';
      });
      $('text_new_hotlist_name').addEventListener(
          'input', CheckNewHotlistName);
    }

    Show() {
      this._FetchHotlists().then(() => {this._ShowDialog()});
    }

    Hide() {
      $('update-issues-hotlists').style.display = 'none';
    }

    CreateNewHotlistWithIssues(onResponse, onFailure) {
      let selectedIssueRefs;
      if (this.issueRef) {
        selectedIssueRefs = [this.issueRef];
      } else {
        selectedIssueRefs = this._GetSelectedIssueRefs();
      }

      CheckNewHotlistName().then(name => {
        const message = {
          name: name,
          summary: 'Hotlist of bulk added issues',
          issueRefs: selectedIssueRefs,
        };
        const createHotlistPromise = window.prpcClient.call(
            'monorail.Features', 'CreateHotlist', message);
        createHotlistPromise.then(() => {
          const remainingHotlists = [[name, window.CS_env.loggedInUserEmail]];
          this.issueHotlists.forEach(hotlist => {
            remainingHotlists.push(hotlist.split('_'));
          });
          onResponse(
              [[name, window.CS_env.loggedInUserEmail]], remainingHotlists);
        }).catch(onFailure);
      });
    }

    UpdateIssuesInHotlists(onResponse, onFailure) {
      const hotlistRefsAdd = this._GetSelectedUserHotlists();
      const hotlistRefsRemove = this._GetUnselectedIssueHotlists();
      if (hotlistRefsAdd.lenght === 0 && hotlistRefsRemove.length === 0) {
        alert('Please select/un-select some hotlists');
        return;
      }

      let selectedIssueRefs;
      if (!this.issueRef) {
        selectedIssueRefs = this._GetSelectedIssueRefs();
      } else {
        selectedIssueRefs = [this.issueRef];
      }

      const allPromises = [];

      if (hotlistRefsAdd.length > 0) {
        const message = {
          hotlistRefs: hotlistRefsAdd,
          issueRefs: selectedIssueRefs,
        };
        allPromises.push(window.prpcClient.call(
            'monorail.Features', 'AddIssuesToHotlists', message));
      }

      if (hotlistRefsRemove.length > 0) {
        const message = {
          hotlistRefs: hotlistRefsRemove,
          issueRefs: selectedIssueRefs,
        };
        allPromises.push(window.prpcClient.call(
            'monorail.Features', 'RemoveIssuesFromHotlists', message));
      }

      Promise.all(allPromises).then(() => {
        const modifiedHotlists = hotlistRefsAdd.concat(hotlistRefsRemove).map(
            hotlist => [hotlist.name, hotlist.owner.user_id]);
        hotlistRefsAdd.forEach(hotlist => {
          this.issueHotlists.add(hotlist.name + '_' + hotlist.owner.user_id);
        });
        hotlistRefsRemove.forEach(hotlist => {
          this.issueHotlists.delete(hotlist.name + '_' + hotlist.owner.user_id);
        });
        const remainingHotlists = [];
        this.issueHotlists.forEach(hotlist => {
          remainingHotlists.push(hotlist.split('_'));
        });
        onResponse(modifiedHotlists, remainingHotlists);
      }).catch(onFailure);
    }

    _FetchHotlists() {
      const allPromises = [];
      const userHotlistsMessage = {
        user: {
          display_name: window.CS_env.loggedInUserEmail,
        }
      };
      allPromises.push(window.prpcClient.call(
          'monorail.Features', 'ListHotlistsByUser', userHotlistsMessage));

      if (!this.issueRef) {
        allPromises.push(Promise.resolve([]));
      } else {
        const issueHotlistsMessage = {
          issue: this.issueRef,
        };
        allPromises.push(window.prpcClient.call(
            'monorail.Features', 'ListHotlistsByIssue', issueHotlistsMessage));
      }

      return Promise.all(allPromises).then(results => {
        this.userHotlists = new Set();
        (results[0].hotlists || []).forEach(userHotlist => {
          this.userHotlists.add(
              userHotlist.name + '_' + userHotlist.ownerRef.userId);
        });

        this.issueHotlists = new Set();
        (results[1].hotlists || []).forEach(issueHotlist => {
          const hotlistRef =
              issueHotlist.name + '_' + issueHotlist.ownerRef.userId;
          if (this.userHotlists.has(hotlistRef)) {
            this.userHotlists.delete(hotlistRef);
            this.issueHotlists.add(hotlistRef);
          }
        });
      });
    }

    _ShowDialog() {
      const table = $('js-hotlists-table');

      while (table.firstChild) {
        table.removeChild(table.firstChild);
      }

      this.userHotlists.forEach(hotlist => {
        this._UpdateRow(table, hotlist, false);
      });
      this.issueHotlists.forEach(hotlist => {
        this._UpdateRow(table, hotlist, true);
      });

      $('update-issues-hotlists').style.display = 'block';
    }

    _UpdateRow(table, hotlist, checked) {
      const hotlistParts = hotlist.split('_');
      const name = hotlistParts[0];

      const tr = document.createElement('tr');
      tr.classList.add('hotlist_rows');

      const cbCell = document.createElement('td');
      const cb = document.createElement('input');
      cb.classList.add('checkRangeSelect');
      cb.setAttribute('id', 'cb_hotlist_' + hotlist);
      cb.setAttribute('type', 'checkbox');
      cb.checked = checked;
      cbCell.appendChild(cb);

      const nameCell = document.createElement('td');
      const label = document.createElement('label');
      label.htmlFor = cb.id;
      label.textContent = name;
      nameCell.appendChild(label);

      tr.appendChild(cbCell);
      tr.appendChild(nameCell);
      table.appendChild(tr);
    }

    /**
     * Call GetSelectedIssuesRefs from tracker-editing.js and convert to an
     * Array of IssueRef PBs.
     */
    _GetSelectedIssueRefs() {
      return GetSelectedIssuesRefs().map(issueRef => ({
        project_name: issueRef['project_name'],
        local_id: issueRef['id'],
      }));
    }

    /**
     * Get HotlistRef PBs for the hotlists that the user wants to add the
     * selected issues to.
     */
    _GetSelectedUserHotlists() {
      const selectedHotlistRefs = [];
      this.userHotlists.forEach(hotlist => {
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

    /**
     * Get HotlistRef PBs for the hotlists that the user wants to remove
     * this.issueRef from.
     */
    _GetUnselectedIssueHotlists() {
      const selectedHotlistRefs = [];
      this.issueHotlists.forEach(hotlist => {
        const checkbox = $('cb_hotlist_' + hotlist);
        const hotlistParts = hotlist.split('_');
        if (checkbox && !checkbox.checked) {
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
  };

  window.__tkr_editing = window.__tkr_editing || {};
  Object.assign(window.__tkr_editing, {UpdateHotlistsDialog});
})(window);
