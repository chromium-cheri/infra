import {css, html, LitElement} from 'lit';
import {customElement, property, state} from 'lit/decorators.js';

@customElement('som-table-view')
export class SomTableView extends LitElement {

  // Declare reactive properties
  @property() tree?: string | Tree = 'chromeos';

  @state() alerts?: Alert[];

  connectedCallback() {
    super.connectedCallback();
    this.fetch();
  }

  treeName(): string | undefined {
    if (typeof this.tree == 'string') {
      return this.tree;
    }
    return this.tree?.name;
  }
  fetch() {    
    fetch(`/api/v1/unresolved/${this.treeName()}`)
        .then(r => r.json())
        .then((alerts: Alerts) => { this.alerts = alerts.alerts; });
  }

  // Render the UI as a function of component state
  render() {
    if (!this.alerts) {
      return html`loading`;
    }
    return html`
      <table>
        <thead>
          <tr>
            <th>Builder</th>
            <th>Step</th>
            <th>Builds</th>
          </tr>
        </thead>
        <tbody>
          ${this.alerts.map(a => {
      const b = a.extension.builders?.[0];
      const r = a.extension.reason;
      return html`<tr>
            <td>${b?.name}</td>
            <td>${r?.step}</td>
            <td>${
          b?.first_failure_build_number &&
                  b.first_failure_build_number != b.latest_failure_build_number
              ? html`<a href="${b.first_failure_url}">${
                    b.first_failure_build_number}</a> - `
              : ''}
              <a href="${b?.latest_failure_url}">${
          b?.latest_failure_build_number}</a></td>
          </tr>`
    })}
        </tbody>
      </table>
      `;
  }

  // Define scoped styles right with your component, in plain CSS
  static styles = css`
    :host {
      padding: 1em 16px;
    }
    table {
      width:100%;
      border-collapse: collapse;
    }
    thead {
      background-color: #000;
      color: #fff;
    }
    th {
      text-align: left;
      font-weight: normal;
    }
    th, td {
      padding: 4px 8px;
    }
    tbody tr:hover {
      background-color: #ccc;
    }
  `;
}

interface Tree {
  name: string;
  display_name: string;
}

interface Alerts {
  alerts: Alert[];
}

interface Alert {
  extension: Extension;
}

interface Extension {
  builders?: BuilderExtension[];
  reason?: ReasonExtension;
}

interface BuilderExtension {
  name: string;
  first_failure_build_number: number; // 0 means not present
  first_failure_url: string;
  latest_failure_build_number: number;
  latest_failure_url: string;
}

interface ReasonExtension {
  step: string;
}