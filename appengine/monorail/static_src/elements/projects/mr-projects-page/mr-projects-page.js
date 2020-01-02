// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';
import {connectStore} from 'reducers/base.js';
import {SHARED_STYLES} from 'shared/shared-styles.js';
import 'elements/framework/mr-star-button/mr-star-button.js';
import 'shared/typedef.js';

/**
 * `<mr-projects-page>`
 *
 * Displays list of all projects.
 *
 */
export class MrProjectsPage extends connectStore(LitElement) {
  /** @override */
  static get styles() {
    return [
      SHARED_STYLES,
      css`
        :host {
          display: block;
          padding: 1em 8px;
          margin: auto;
          max-width: 1280px;
          width: 100%;
        }
        h2 {
          font-size: 20px;
          letter-spacing: 0.1px;
          font-weight: 500;
          margin-top: 1em;
        }
        h3 {
          display: flex;
          align-items: center;
          flex-direction: row;
          font-size: 16px;
          line-height: 24px;
          margin: 0.5em 0;
          padding-bottom: 0.5em;
          letter-spacing: 0.1px;
          font-weight: 500;
          width: 100%;
          border-bottom: var(--chops-normal-border);
          color: var(--chops-link-color);
        }
        mr-star-button {
          margin-right: 8px;
        }
        .project-container {
          display: grid;
          grid-template-columns: repeat(5, 1fr);
          grid-gap: 16px;
          width: 100%;
          padding: 0.5em 8px;
          margin-bottom: 1em;
        }
        .project {
          display: block;
          border-radius: 8px;
          border: var(--chops-normal-border);
          padding: 1em 16px;
          color: var(--chops-primary-font-color);
          font-weight: normal;
          transition: all 0.3s ease-in-out;
        }
        .project:hover {
          text-decoration: none;
          cursor: pointer;
          box-shadow: 0 2px 6px hsla(0,0%,0%,0.12),
            0 1px 3px hsla(0,0%,0%,0.24);
        }
      `,
    ];
  }

  /** @override */
  render() {
    return html`
      <h2>My projects</h2>
      <p>I'm an Owner, Contributor, or Committer on these projects.</p>
      <div class="project-container my-projects">
        ${this.myProjects.map(this._renderProject)}
      </div>

      <h2>Browse other projects</h2>
      <div class="project-container other-projects">
        ${this.otherProjects.map(this._renderProject)}
      </div>
    `;
  }

  /**
   * @param {Project} project
   * @return {TemplateResult}
   */
  _renderProject(project) {
    return html`
      <a href="/p/${project.name}/" class="project">
        <h3>
          <mr-star-button></mr-star-button>
          ${project.name}
        </h3>
        <p>
          ${project.summary}
        </p>
        <p>
          My role: Owner
        </p>
        <p>
          Last updated: 5 days ago
        </p>
      </a>
    `;
  }

  /**
   * Projects the currently logged in user is a member of.
   * @return {Array<Project>}
   */
  get myProjects() {
    return [
      {
        name: 'chromium',
        summary: 'The best project ever.',
      },
      {
        name: 'monorail',
        summary: 'Lead the train station',
      },
      {
        name: 'chrome-infra',
        summary: 'Build it and ship it.',
      },
    ];
  }

  /**
   * Projects the currently logged in user is not a member of.
   * @return {Array<Project>}
   */
  get otherProjects() {
    return [
      {
        name: 'git',
        summary: 'You can commit things here.',
      },
      {
        name: 'hello',
        summary: 'This is the place to be.',
      },
    ];
  }
}
customElements.define('mr-projects-page', MrProjectsPage);
