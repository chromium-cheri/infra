// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';
import './mr-day-icon.js';

const MONTH_NAMES = ['January', 'February', 'March', 'April', 'May', 'June',
  'July', 'August', 'September', 'October', 'November', 'December'];
const WEEKDAY_ABBREVIATIONS = 'M T W T F S S'.split(' ');
const MS_PER_DAY = 86400;
const DAYS_AGO = 31 * 3;

export class MrActivityTable extends LitElement {
  static get styles() {
    return css`
      :host {
        display: grid;
        /* 8 columns = 7 days of the week + 1 column to label the week */
        grid-auto-flow: column;
        grid-auto-columns: auto auto auto auto auto auto auto auto auto auto auto auto auto;
        grid-template-rows: auto auto auto auto auto auto auto;
        margin: auto;
        width: 90%;
        text-align: center;
        line-height: 110%;
        align-items: center;
        justify-content: space-between;
      }
      :host[hidden] {
        display: none;
      }
    `;
  }

  render() {
    return html`
      ${WEEKDAY_ABBREVIATIONS.map((weekday) => html`<span>${weekday}</span>`)}
      ${this._weekdayOffset.map(() => html`<span></span>`)}
      ${this._activityArray.map((day) => html`
        <mr-day-icon
          .selected=${this.selectedDate === day.date}
          .commentCount=${day.commentCount}
          .date=${day.date}
          @click=${this._selectDay}
        ></mr-day-icon>
      `)}
    `;
  }

  static get properties() {
    return {
      comments: {type: Array},
      selectedDate: {type: Number},
    };
  }

  _selectDay(event) {
    const target = event.target;
    if (this.selectedDate === target.date) {
      this.selectedDate = undefined;
    } else {
      this.selectedDate = target.date;
    }

    this.dispatchEvent(new CustomEvent('dateChange', {
      detail: {
        date: this.selectedDate,
      },
    }));
  }

  get months() {
    const currentMonth = (new Date()).getMonth();
    return [MONTH_NAMES[currentMonth],
      MONTH_NAMES[currentMonth - 1],
      MONTH_NAMES[currentMonth - 2]];
  }

  get _weekdayOffset() {
    const startDate = new Date(this._activityArray[0].date * 1000);
    const startWeekdayNum = startDate.getDay()-1;
    const emptyDays = [];
    for (let i = 0; i < startWeekdayNum; i++) {
      emptyDays.push(' ');
    }
    return emptyDays;
  }

  get _todayUnixTime() {
    const now = new Date();
    const today = new Date(Date.UTC(
      now.getUTCFullYear(),
      now.getUTCMonth(),
      now.getUTCDate(),
      24, 0, 0));
    const todayEndTime = today.getTime() / 1000;
    return todayEndTime;
  }

  get _activityArray() {
    const todayUnixEndTime = this._todayUnixTime;
    const comments = this.comments || [];

    const activityArray = [];
    for (let i = 0; i < DAYS_AGO; i++) {
      const arrayDate = (todayUnixEndTime - ((i) * MS_PER_DAY));
      activityArray.unshift({
        commentCount: 0,
        date: arrayDate,
      });
    }

    for (let i = 0; i < comments.length; i++) {
      const day = (DAYS_AGO - 1) - Math.floor(
        (todayUnixEndTime - comments[i].timestamp) / MS_PER_DAY);
      if (day < activityArray.length) {
        activityArray[day].commentCount++;
      }
    }

    return activityArray;
  }
}
customElements.define('mr-activity-table', MrActivityTable);
