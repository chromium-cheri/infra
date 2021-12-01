// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { LitElement, html, customElement, property, css, state } from 'lit-element';
import '@material/mwc-button';
import '@material/mwc-circular-progress';

/**
 * ReclusteringProgressIndicator displays the recency of analysis with
 * respect to algorithm changes and the current rule (if any).
 */
@customElement('reclustering-progress-indicator')
export class ReclusteringProgressIndicator extends LitElement {
    @property()
    project: string;

    @property()
    hasRule: boolean | undefined;

    @property()
    ruleLastUpdated: string | undefined;

    @state()
    progress : ReclusteringProgress | undefined;

    @state()
    lastRefreshed : Date | undefined;

    @state()
    show: boolean;

    // The last progress shown on the UI.
    progressPerMille: number;

    // The handle to the interval we set.
    interval: number;

    connectedCallback() {
        super.connectedCallback();

        this.interval = window.setInterval(() => {
            this.onTimerTick();
        }, 5000);

        this.show = false;

        this.fetch();
    }

    disconnectedCallback() {
        super.disconnectedCallback();
        window.clearInterval(this.interval);
    }

    onTimerTick() {
        if (document.visibilityState == 'visible' && this.progressPerMille < 1000) {
            this.fetch();
        }
    }

    render() {
        if (this.progress === undefined ||
            this.hasRule === undefined ||
            (this.hasRule && !this.ruleLastUpdated)) {
            // Still loading.
            return html``;
        }

        let reclusteringTarget = "updated clustering algorithms";
        let progressPerMille = this.progressToLatestAlgorithms(this.progress);
        if (this.hasRule) {
            const ruleProgress = this.progressToRulesVersion(this.progress, this.ruleLastUpdated);
            if (ruleProgress < progressPerMille) {
                reclusteringTarget = "the latest rule definition";
                progressPerMille = ruleProgress;
            }
        }
        this.progressPerMille = progressPerMille;

        if (progressPerMille < 1000 || this.show) {
            // Once shown, keep showing.
            this.show = true;

            const progressPercentText = (progressPerMille / 10).toFixed(1)
            return html`
            <div class="progress-box">
                <mwc-circular-progress progress=${progressPerMille/1000}></mwc-circular-progress>
                    ${ progressPerMille < 1000 ?
                        html`<span class="progress-description" data-cy="reclustering-progress-description">Weetbix is re-clustering test results to reflect ${reclusteringTarget} (${progressPercentText}%). Cluster impact may be out-of-date. <span class="last-updated">Last update ${this.lastRefreshed.toLocaleTimeString()}.</span><span>` :
                        html`<span class="progress-description">Weetbix has finished re-clustering test results. Updated cluster impact is now available.</span><mwc-button outlined @click=${this.refreshAnalysis}>View Latest Impact</mwc-button>`
                    }
                </span>
            </div>
            `;
        }
        return html``;
    }

    async fetch() {
        const response = await fetch(`/api/projects/${encodeURIComponent(this.project)}/reclusteringProgress`);
        const progress = await response.json();

        this.lastRefreshed = new Date();
        this.progress = progress;
    }

    refreshAnalysis() {
        this.fireRefreshAnalysis();
        this.show = false;
    }

    fireRefreshAnalysis() {
        const event = new CustomEvent<RefreshAnalysisEvent>('refreshanalysis', {
            detail: {
            },
        });
        this.dispatchEvent(event)
    }

    progressToLatestAlgorithms(p : ReclusteringProgress) : number {
        return this.progressTo(p, (t : ReclusteringTarget) => {
            return t.algorithmsVersion >= this.progress.latestAlgorithmsVersion
        });
    }

    progressToRulesVersion(p : ReclusteringProgress, rulesVersion : string) : number {
        const d = new Date(rulesVersion)
        return this.progressTo(p, (t : ReclusteringTarget) => {
            return new Date(t.rulesVersion) >= d
        });
    }

    progressTo(p : ReclusteringProgress, predicate : (t : ReclusteringTarget) => boolean) : number {
        if (predicate(p.last)) {
            // Completed
            return 1000;
        }
        if (predicate(p.next)) {
            // Starting a re-clustering run that will complete re-clustering
            // to the satisfaction of the specified predicate is 30% of the
            // work done. Finishing it is the other 70%.
            return 300 + ((p.progressPerMille * 7) / 10)
        }
        // Finishing the current re-clustering goal is 30% of the
        // work, as it will enable the next reclustering runs to set
        // a goal that satisfies the specified predicate.
        return ((p.progressPerMille * 3) / 10)
    }

    static styles = [css`
        .progress-box {
            display: flex;
            background-color: var(--light-active-color);
            padding: 5px;
            align-items: center;
        }
        .progress-description {
            padding: 0px 10px;
        }
        .last-updated {
            padding: 0px;
            font-size: var(--font-size-small);
            color: var(--greyed-out-text-color);
        }
    `];
}

export interface RefreshAnalysisEvent {

}

// ReclusteringTarget captures the rules and algorithms a re-clustering run
// is re-clustering to.
interface ReclusteringTarget {
    rulesVersion: string; // RFC 3339 encoded date/time.
    algorithmsVersion: number;
}

// ReclusteringProgress captures the progress re-clustering a
// given LUCI project's test results using specific rules
// versions or algorithms versions.
interface ReclusteringProgress {
    // ProgressPerMille is the progress of the current re-clustering run,
    // measured in thousandths (per mille).
    progressPerMille: number;
    // LatestAlgorithmsVersion is the latest version of algorithms known to
    // Weetbix.
    latestAlgorithmsVersion: number;
    // Next is the goal of the current re-clustering run. (For which
    // ProgressPerMille is specified.)
    next: ReclusteringTarget;
    // Last is the goal of the last completed re-clustering run.
    last: ReclusteringTarget;
}
