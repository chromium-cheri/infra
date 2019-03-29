// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.


const DB_VERSION = 1;
const MAX_CACHE_AGE_MS = 300000; // 5 minutes.


export default class SimpleCache {
  constructor() {
    this.db = null;
    this.ready = new Promise((onSuccess, onError) => {
      if (window.indexedDB) {
        const request = indexedDB.open('monorail', DB_VERSION);
        // If the onupgradeneeded event exits successfully, the onsuccess
        // handler of the open database request will then be triggered.
        request.onupgradeneeded = (evt) => {
          const db = evt.target.result;
          db.createObjectStore('monorail');
        }
        request.onsuccess = (evt) => {
          this.db = evt.target.result;
          onSuccess();
        };
        request.onerror = (evt) => {
          onError(evt);
        }
      }
    });
  }

  getItem(key) {
    return new Promise((resolve) => {
      const transaction = this.db.transaction('monorail')
        .objectStore('monorail')
        .get(key);
      transaction.onsuccess = (evt) => {
        const result = transaction.result;
        if (result && this._isFresh(result.timestamp)) {
          resolve(result.value);
        }
        resolve(null);
      };
    });
  }

  setItem(key, value) {
    return new Promise((resolve) => {
      const data = {
        timestamp: Date.now(),
        value,
      };
      const transaction = this.db.transaction('monorail', 'readwrite')
        .objectStore('monorail')
        .put(data, key);
      transaction.onsuccess = () => {
        resolve();
      };
    });
  }

  _isFresh(timestamp) {
    return (Date.now() - timestamp) < MAX_CACHE_AGE_MS;
  }
}
