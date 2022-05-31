import { CacheProvider } from '@emotion/react';
import createCache, { EmotionCache } from '@emotion/cache';
import { render } from 'react-dom';
import React from 'react';

export class SomReactPortal extends HTMLElement {
    cache: EmotionCache;
    child: HTMLSpanElement;
    portalRef: React.RefObject<HTMLDivElement>;
    
    constructor() {
        super();
        const root = this.attachShadow({ mode: 'open' });
        const parent = document.createElement('span');
        this.child = document.createElement('span');
        this.portalRef = React.createRef();
        root.appendChild(parent).appendChild(this.child);
        this.cache = createCache({
            key: 'som-react-portal',
            container: parent,
        });
    }
    connectedCallback() {
        this.render();
    }

    render() {
        if (!this.isConnected) {
            return;
        }
        render(
            <CacheProvider value={this.cache}>
                <div ref={this.portalRef}/>
            </CacheProvider>,
            this.child
        );
    }
    getPortal(): HTMLDivElement | null {
        return this.portalRef.current;
    }
}

customElements.define('som-react-portal', SomReactPortal);