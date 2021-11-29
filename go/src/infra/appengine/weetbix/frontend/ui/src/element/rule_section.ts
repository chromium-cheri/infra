// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { LitElement, html, customElement, property, css, state } from 'lit-element';
import '@material/mwc-button';
import '@material/mwc-dialog';
import '@material/mwc-textfield';
import '@material/mwc-textarea';
import { TextArea } from '@material/mwc-textarea';
import '@material/mwc-textfield';

// RuleSection displays a rule tracked by Weetbix.
@customElement('rule-section')
export class RuleSection extends LitElement {
    @property()
    project: string;

    @property()
    ruleId: string;

    @state()
    rule: Rule | undefined;

    etag: string;

    @state()
    editing: boolean;

    @state()
    validationMessage: string;

    connectedCallback() {
        super.connectedCallback()

        this.editing = false;
        this.validationMessage = "";
        
        this.fetch();
    }

    render() {
        if (this.rule === undefined) {
            return html`Loading...`
        }
        const r = this.rule
        const formatTime = (time : string) : string => {
            return new Date(time).toLocaleString()
        }
        return html`
        <div class="rule-section">
            <table>
                <tbody>
                    <tr>
                        <th>Type</th>
                        <td>Bug</td>
                    </tr>
                    <tr>
                        <th>Associated Bug</th>
                        <td>${r.bug.system}/${r.bug.id}</td>
                    </tr>
                    <tr>
                        <th>Source Cluster</th>
                        <td><a href="/projects/${this.project}/clusters/${r.sourceCluster.algorithm}/${r.sourceCluster.id}">${r.sourceCluster.algorithm}/${r.sourceCluster.id}</a> <mwc-icon class="inline-icon" title="The cluster this bug cluster was originally created from.">help_outline</mwc-icon></td>
                    </tr>
                    <tr>
                        <th>Rule Definition</th>
                        <td>${r.ruleDefinition}
                        <div class="inline-button">
                            <mwc-button dense @click="${this.edit}">Edit</mwc-button>
                        </div>
                        </td>
                    </tr>
                    <tr>
                        <th>Enabled</th>
                        <td>${r.isActive ? "Yes" : "No"}
                            <mwc-icon class="inline-icon" title="Enabled failure association rules are used to match failures. A disabled rule can be thought of as being deleted.">help_outline</mwc-icon>
                            <div class="inline-button">
                                <mwc-button dense @click="${this.toggleActive}">${r.isActive ? "Disable" : "Enable"} </mwc-button>
                            </div>
                        </td>
                    </tr>
                </tbody>
            </table>
            <div class="footer">
                <div class="audit">
                    ${(r.lastUpdatedTime != r.creationTime) ?
                        html`Last updated by <span class="user">${r.lastUpdatedUser}</span> at <span class="time">${formatTime(r.lastUpdatedTime)}</span>.` : html``}
                    Created by <span class="user">${r.creationUser}</span> at <span class="time">${formatTime(r.creationTime)}</span>.
                </div>
            </div>
        </div>
        <mwc-dialog class="rule-edit-dialog" ?open="${this.editing}" @closed="${this.cancel}">
            <div class="edit-title">Edit Rule Definition</div>
            <div>
                Weetbix rule definitions are a subset of BigQuery Standard SQL's <a href="https://cloud.google.com/bigquery/docs/reference/standard-sql/query-syntax#where_clause">WHERE clause</a>.
                Supported operators are AND, OR, =, <>, NOT, IN, LIKE AND REGEXP_CONTAINS() and parentheses. Supported identifiers are <em>Test</em> and <em>Reason</em>.
            </div>
            <mwc-textarea id="rule-definition" label="Rule Definition" maxLength="4096" required="true"></mwc-textarea></br>
            <div>${this.validationMessage}</div>
            <mwc-button slot="primaryAction" @click="${this.save}">Save</mwc-button>
            <mwc-button slot="secondaryAction" dialogAction="close">Cancel</mwc-button>
        </mwc-dialog>
        `;
    }

    fetch() {
        fetch(`/api/projects/${encodeURIComponent(this.project)}/rules/${encodeURIComponent(this.ruleId)}`)
        .then(r => {
            r.json().then(rule => {
                this.etag = r.headers.get("ETag");
                this.rule = rule;
            })
        });
    }

    edit() {
        if (this.rule === undefined) {
            return;
        }

        const ruleDefinition = this.shadowRoot.getElementById("rule-definition") as TextArea
        ruleDefinition.value = this.rule.ruleDefinition

        this.editing = true;
        this.validationMessage = "";
    }

    cancel() {
        if (this.rule === undefined) {
            return;
        }
        this.editing = false;
        this.fetch();
    }

   save() {
        const ruleDefinition = this.shadowRoot.getElementById("rule-definition") as TextArea
        
        var request : RuleUpdateRequest = {
            rule: {
                ruleDefinition: ruleDefinition.value,
            },
            updateMask: {
                paths: ["ruleDefinition"],
            },
        }
        this.sendUpdate(request)
    }

    toggleActive() {
        var request : RuleUpdateRequest = {
            rule: {
                isActive: !this.rule.isActive,
            },
            updateMask: {
                paths: ["isActive"],
            },
        }
        this.sendUpdate(request)
    }

    sendUpdate(request : RuleUpdateRequest) {
        fetch(`/api/projects/${encodeURIComponent(this.project)}/rules/${encodeURIComponent(this.ruleId)}`, {
            method: "PATCH",
            headers: {
                "If-Match": this.etag,
            },
            body: JSON.stringify(request),
        }).then((response) => {
            if (response.ok) {
                response.json().then((value) => {
                    this.rule = value;
                    this.etag = response.headers.get("ETag");
                    this.editing = false;
                })
            } else {
                response.text().then((value) => {
                    this.validationMessage = value;
                });
            }
        }).catch((reason) => {
            this.validationMessage = reason.toString()
        })  
    }

    static styles = [css`
        .rule-edit-dialog {
            --mdc-dialog-min-width:1000px
        }
        .inline-button {
            display: inline-block;
            vertical-align: middle;
        }
        .edit-title {
            margin-bottom: 10px;
        }
        #rule-definition {
            width:100%
        }
        th {
            font-weight: normal;
            color: var(--greyed-out-text-color);
            text-align: left;
        }
        td,th {
            padding: 4px;
            max-width: 80%;
        }
        mwc-textarea, mwc-textfield {
            margin: 5px 0px;
        }
        .footer {
            display: flex;
            flex-diration: row;
            justify-content: space-between;
        }
        .audit {
            font-size: var(--font-size-small);
            color: var(--greyed-out-text-color);
            text-align: right;
        }
        .inline-icon {
            vertical-align: middle;
        }
    `];
}

interface RuleUpdateRequest {
    rule: RuleToUpdate;
    updateMask: FieldMask;
}

interface FieldMask {
    paths: string[];
}

interface RuleToUpdate {
    ruleDefinition?: string;
    bug?: BugId;
    isActive?: boolean;
}


// Rule is the failure association rule information sent by the server.
interface Rule {
    project: string;
    ruleID: string;
    ruleDefinition: string;
    creationTime: string; // RFC 3339 encoded date/time.
    creationUser: string;
    lastUpdatedTime: string; // RFC 3339 encoded date/time.
    lastUpdatedUser: string;
    bug: BugId;
    isActive: boolean;
    sourceCluster: ClusterId;
}

interface BugId {
    system: string;
    id: string;
}

interface ClusterId {
    algorithm: string;
    id: string;
}
