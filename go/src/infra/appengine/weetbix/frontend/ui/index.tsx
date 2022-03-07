// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React from 'react';
import ReactDOM from 'react-dom';
import { BrowserRouter } from 'react-router-dom';
import App from './App';

ReactDOM.render(
    <BrowserRouter>
    <App />
    </BrowserRouter>
, document.getElementById('outlet'));



// import {
//     Context,
//     Router
// } from '@vaadin/router';

// const outlet = document.getElementById('outlet');
// export const appRouter = new Router(outlet);
// // serverRoute can be used as the action of routes that should be handled by the server
// // instead of in the client.
// const serverRoute = (ctx: Context) => { window.location.pathname = ctx.pathname; }
// appRouter.setRoutes([
//     {
//         path: "/", 
//         component: "base-view",
//         children: [
//             { path: '/auth/(.*)', action: serverRoute },  // For logout links.
//             { path: '/b/:bugTracker/:id', component: 'bug-page' },
//             { path: '/p/:project/rules/new', component: 'new-rule-page' },
//             { path: '/p/:project/rules/:id', component: 'cluster-page' },
//             { path: '/p/:project/clusters', component: 'cluster-table' },
//             { path: '/p/:project/clusters/:algorithm/:id', component: 'cluster-page' },
//             { path: '/p/:project/bugs', component: 'bugs-table' },
//             { path: '/', component: 'home-page'},
//             { path: '(.*)', component: 'not-found-page' },
//         ]
//     }
    
// ]);