
'use strict';
class MrActivityTable extends Polymer.Element {
  static get is() {
    return 'mr-activity-table';
  }

  static get properties() {
    return {
      user: {
        type: String,
        observer: '_commitData',
      },
      viewedUserId: {
        type: Number,
        observer: '_commentData',
      },
      commits: {
        type: Array,
      },
      comments: {
        type: Array,
      },
      token: {
        type: String,
      },
      startWeekday: {
        type: Number,
      },
      todayUnixEndTime: {
        type: Number,
        value: () => {
          let now = new Date();
          let today = new Date(Date.UTC(
            now.getUTCFullYear(),
            now.getUTCMonth(),
            now.getUTCDate(),
            24,0,0));
          let todayEndTime = today.getTime() / 1000;
          console.log(todayEndTime);
          return todayEndTime;
        },
      },
      daysOfWeek: {
        type: Array,
        value() {
          return 'M T W T F S S'.split(' ');
        },
      },
      activityArray: {
        type: Array,
        reflectToAttribute: true,
        computed: 'computeActivityArray(commits, comments, todayUnixEndTime)',
        observer: '_computeWeekdayStart',
      },
      months: {
        type: Array,
        value() {
          var monthNames = ['January','February','March','April','May','June','July','August','September','October','November','December'];
          var now = new Date();
          return [monthNames[now.getMonth()],
                  monthNames[now.getMonth() - 1],
                  monthNames[now.getMonth() - 2]];
        }
      },
      day: String,
    };
  }

  _computeIsSelected(day, itemDay) {
    return day == itemDay;
  }

  _onDaySelected(event) {
    this.day = event.target.day;
  }

  _commentData() {
    let fromTime = this.todayUnixEndTime - 3*2592000;

    const commentMessage = {
      trace: {
        token: this.token,
      },
      user_ref: {
        user_id: this.viewedUserId,
      },
      after: fromTime,
      before: this.todayUnixEndTime,
    };

    const listActivities = window.prpcClient.call(
      'monorail.Issues', 'ListActivities', commentMessage
    );

    listActivities.then(
      (resp) => {this.comments = resp.comments;
      },
      (error) => {}
    );
  }

  _commitData() {
    let fromTime = this.todayUnixEndTime - 3*2592000;

    const commitMessage = {
      trace: {token: this.token},
      email: this.user,
      from_timestamp: fromTime,
      until_timestamp: this.todayUnixEndTime,
    };

    const getCommits = window.prpcClient.call(
      'monorail.Users', 'GetUserCommits', commitMessage
    );

    getCommits.then((resp) => {
      this.commits = resp.userCommits;
      console.log(this.commits);
    }, (error) => {
      console.log("uh");
    });
  }

  _computeWeekdayStart() {
    let startDate = new Date(this.activityArray[0].date * 1000);
    this.startWeekday = startDate.getDay();
    console.log(this.startWeekday);
  }

  _getTodayUnixTime() {
    let now = new Date();
    let today = new Date(Date.UTC(
      now.getUTCFullYear(),
      now.getUTCMonth(),
      now.getUTCDate(),
      24,0,0));
    let todayEndTime = today.getTime() / 1000;
    return todayEndTime;
  }

  computeActivityArray(commits, comments, todayUnixEndTime) {
    if(!todayUnixEndTime){
      return [];
    }
    commits = commits || [];
    comments = comments || [];

    var activityArray = [];
    for(let i = 0; i < 92; i++) {
      let arrayDate = (todayUnixEndTime - ((i) * 86400));
      activityArray.push({
        commits: 0,
        comments: 0,
        activityNum: 0,
        //Subtract one day since tonight at mindnight is techincally tommorow
        date: arrayDate,
      });
    }

    for (let i = 0; i < commits.length; i++) {
      let day = Math.floor((todayUnixEndTime - commits[i].commitTime) / 86400);
      activityArray[day].commits++;
      activityArray[day].activityNum++;
    }

    for (let i = 0; i < comments.length; i++) {
      let day = Math.floor((todayUnixEndTime - comments[i].timestamp) / 86400);
      activityArray[day].comments++;
      activityArray[day].activityNum++;
    }
    activityArray.reverse();
    console.log(activityArray);
    return activityArray;
  }
}
customElements.define(MrActivityTable.is, MrActivityTable);
