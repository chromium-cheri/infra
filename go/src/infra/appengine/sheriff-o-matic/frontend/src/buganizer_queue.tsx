import React from 'react';

import { Typography } from '@mui/material';
import { render } from 'react-dom';
import { CacheProvider } from '@emotion/react';
import createCache, { EmotionCache } from '@emotion/cache';
import { AlertReasonJson, AlertReasonTestJson } from './server_json';
import { DisableTestButton } from './disable_button';
import BugReportIcon from '@mui/icons-material/BugReport';


interface BuganizerQueueProps {
    tree: string;
    hotlist: string;
}

export const BuganizerQueue = (props: BuganizerQueueProps) => {
    return <>
        BuganizerQueue not yet implemented!
    </>
}

export class SomBuganizerQueue extends HTMLElement {
    cache: EmotionCache;
    child: HTMLSpanElement;
    props: BuganizerQueueProps = {
        tree: '',
        hotlist: '',
    };

    constructor() {
        super();
        const root = this.attachShadow({ mode: 'open' });
        const parent = document.createElement('span');
        this.child = document.createElement('span');
        root.appendChild(parent).appendChild(this.child);
        this.cache = createCache({
            key: 'som-buganizer-queue',
            container: parent,
        });
    }
    connectedCallback() {
        this.render();
    }

    set tree(value: string) {
        this.props.tree = value;
        this.render();
    }

    set hotlist(value: string) {
        this.props.hotlist = value;
        this.render();
    }

    render() {
        if (!this.isConnected) {
            return;
        }
        render(
            <CacheProvider value={this.cache}>
                <BuganizerQueue {...this.props} />
            </CacheProvider>,
            this.child
        );
    }
}

customElements.define('som-buganizer-queue', SomBuganizerQueue);