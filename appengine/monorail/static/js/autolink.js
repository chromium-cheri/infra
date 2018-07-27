// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
(function(window) {
  'use strict';

  var CRBUG_LINK_RE = new RegExp(
      '(?<prefix>\\b(https?:\/\/)?crbug\\.com\/)((?<project_name>\\b[-a-z0-9]+)(?<separator>\/))?(?<local_id>\\d+)\\b(?<anchor>\\#c[0-9]+)?', 'g');

  const crbugReDict = new Map([
    [CRBUG_LINK_RE, ReplaceIssueRef],
  ]);

  const Components = new Map();
  Components.set(
      '01-tracker-crbug',
      {
        lookup: LookupReferencedIssues,
        extractRefs: ExtractProjectAndIssueIds,
        reDict: crbugReDict,
      }
  );


  // Lookup referenced artifacts functions.
  function LookupReferencedIssues(issueRefs, token, componentName) {
    return new Promise((resolve, reject) => {
      const message = {
        trace: {token: token},
        issue_refs: issueRefs,
      };
      const listReferencedIssues =  window.prpcClient.call(
          'monorail.Issues', 'ListReferencedIssues', message
      );
      return listReferencedIssues.then(response => {
        resolve({'componentName': componentName, 'existingRefs': response});
      });
    });
  }


  // Extract referenced artifacts info functions.
  function ExtractProjectAndIssueIds(match) {
    const groups = match.groups;
    let project_name = groups.project_name ? groups.project_name : 'chromium';
    return {project_name: project_name, local_id: groups.local_id};
  }


  // Replace plain text references with links functions.
  function ReplaceIssueRef(match, components, defaultProjectName='chromium') {
    let projectName = match.groups.project_name || defaultProjectName;
    let localId = match.groups.local_id;
    if (components.openRefs && components.openRefs.length) {
      let openRef = components.openRefs.find(ref => {
        return ((ref.localId == localId) && (ref.projectName === projectName));
      });
      if (openRef) {
        return createIssueRefRun(projectName, localId, false, match[0]);
      }
    }
    if (components.closedRefs && components.closedRefs.length) {
      let closeRef = components.closedRefs.find(ref => {
        return (ref.localID == localId) && (ref.projectName == projectName);
      });
      if (closedRef) {
        return createIssueRefRun(projectName, localId, true, match[0]);
      }
    }
    return {content: match[0]};
  }


  // Create custom textrun functions.
  function createIssueRefRun(projectName, localId, isClosed, content) {
    return {
      tag: 'a',
      css: isClosed ? 'strikeThrough' : '',
      href: `/p/${projectName}/issues/detail?id=${localId}`,
      content: content,
    };
  }


  function getReferencedArtifacts(basicString, token) {
    return new Promise((resolve, reject) => {
      let artifactsByComponents = new Map();
      let fetchPromises = [];
      Components.forEach(({lookup, extractRefs, reDict}, componentName) => {
        let refs = [];
        reDict.forEach((_, re) => {
          let match;
          while ((match = re.exec(basicString)) !== null) {
            refs.push(extractRefs(match));
          }
        });
        fetchPromises.push(lookup(refs, token, componentName));
      });
      resolve(Promise.all(fetchPromises));
    });
  }


  function markupAutolinks(string, components) {
    let textRuns = [{content:string}]
    components.forEach(({componentName, existingRefs}) => {
      let {_lookup, _extractRefs, reDict} = Components.get(componentName);
      reDict.forEach((replacer, re) => {
	textRuns = applyLinks(textRuns, replacer, re, existingRefs);
      });
    });
    return textRuns;
  }


  function applyLinks(textRuns, replaceFunc, re, existingRefs) {
    let resultRuns = [];
    textRuns.forEach(textRun => {
      if (textRuns.tag) {
	resultRuns.push(textRun);
      } else {
	let content = textRun.content;
	let pos = 0;
	let match;
	while ((match = re.exec(content)) !== null) {
	  if (match.index > pos) {
	    // Create textrun for content between previous and current match.
	    resultRuns.push({content:content.slice(pos, match.index)});
	  }
	  resultRuns.push(replaceFunc(match, existingRefs));
	  pos = match.index + match[0].length;
	}
	if (content.slice(pos) !== '') {
	  resultRuns.push({content:content.slice(pos)});
	}
      }
    });
    return resultRuns;
  }







  window.__getReferencedArtifacts = window.__getReferencedArtifacts || getReferencedArtifacts;
  window.__markupAutolinks = window.__markupAutolinks || markupAutolinks;
})(window);
