// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';
import {connectStore} from 'reducers/base.js';
import {SHARED_STYLES} from 'shared/shared-styles.js';
import 'elements/framework/mr-star-button/mr-star-button.js';
import 'shared/typedef.js';
import 'elements/chops/chops-chip/chops-chip.js';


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
          align-items: flex-start;
          flex-direction: row;
          justify-content: space-between;
          font-size: 16px;
          line-height: 24px;
          margin: 0.5em 0;
          margin-bottom: 0.5em;
          padding-bottom: 0.5em;
          letter-spacing: 0.1px;
          font-weight: 500;
          width: 100%;
          border-bottom: var(--chops-normal-border);
          border-color: var(--chops-gray-400);
        }
        .project-container {
          display: flex;
          align-items: stretch;
          flex-wrap: wrap;
          width: 100%;
          padding: 0.5em 0;
          margin-bottom: 6em;
        }
        .project {
          width: 220px;
          margin-right: 32px;
          margin-bottom: 32px;
          display: block;
          border-radius: 4px;
          border: var(--chops-normal-border);
          padding: 0.5em 16px;
          color: var(--chops-primary-font-color);
          font-weight: normal;
          line-height: 16px;
          transition: all 0.3s ease-in-out;
        }
        .project:hover {
          text-decoration: none;
          cursor: pointer;
          box-shadow: 0 2px 6px hsla(0,0%,0%,0.12),
            0 1px 3px hsla(0,0%,0%,0.24);
        }
        .project-title {
          display: flex;
          flex-direction: column;
        }
        .role {
          color: var(--chops-gray-600);
          font-size: var(--chops-main-font-size);
          line-height: var(--chops-main-font-size);
          font-weight: normal;
        }
      `,
    ];
  }

  /** @override */
  render() {
    return html`
      <h2>My projects</h2>
      <div class="project-container my-projects">
        ${this.myProjects.map((project) => this._renderProject(project, 'Owner'))}
      </div>

      <h2>Browse other projects</h2>
      <div class="project-container other-projects">
        ${this.otherProjects.map((project) => this._renderProject(project))}
      </div>
    `;
  }

  /**
   * @param {Project} project
   * @param {string} role
   * @return {TemplateResult}
   */
  _renderProject(project, role) {
    return html`
      <a href="/p/${project.name}/" class="project">
        <h3>
          <span class="project-title">
            ${project.name}
            <span class="role" ?hidden=${!role}>
              ${role}
            </span>
          </span>

          <mr-star-button></mr-star-button>
        </h3>
        <p>
          ${project.summary}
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
        summary: `The best project ever. This project chooses to have
          a very long description to make designers' lives harder`,
      },
      {
        name: 'monorail',
        summary: 'Lead the train station. The train will leave at noon.',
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
      {
        name: 'hello',
        summary: 'This is the place to be.',
      },
      {
        name: 'hello',
        summary: 'This is the place to be.',
      },
      {
        name: 'hello',
        summary: 'This is the place to be.',
      },
    ];
  }
}
customElements.define('mr-projects-page', MrProjectsPage);
