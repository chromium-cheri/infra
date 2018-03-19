'use strict';

class ApprovalPage extends Polymer.Element {
  static get is() { return 'approval-page'; }

  ready() {
    super.ready();
  }

  static get properties() {
    return {
      url_types: {
        type: Array,
        value: [{name: "DesignDoc", values: ["go/design-doc"]}],
      },
      str_types: {
        type: Array,
        value: [{name: "RandomString", values: ["useful string"]}],
      },
      enum_types: {
            type: Array,
        value: [{name: "M-Target", values: ["66-Dev", "66-Beta", "66-Stable"]}, {name: "M-Approved", values: ["66-Dev"]}],
      },
      user_types: {
        type: Array,
        value: [{name: "TL", values: ["techlead@chromium.org"]}, {name: "PM", values: ["pm@chromium.org"]}, {name: "CC", values: ["user1@chromium.rog", "otheruser@chromium.org"]}],
      },
      comments: {
        type: Array,
        value: ['Lorem ipsum dolor sit amet, consectetur adipiscing elit',
                'Pellentesque nec vulputate enim. Vestibulum vitae tempor elementum.',
                'ivamus vitae libero vitae nisl hendrerit iaculis sit amet nec lacus.',
                'Mauris ornare nec nunc id posuere.'
               ],
      },
      testSurvey: {
        type: Array,
        value: [{question: "Question 1?", answer: "Answer 1?"},
                {question: "Implementation status (what is currently working, what remains to be done, link to Feature Request bug, etc.)?", answer: "design doc: https://docs.google.com/document/d/1ox-685dUt0AbW9CD4PdCY_yOb5JjVP8m5o6vSU3ELMk/edit"},
                {question: "Have any tests been written? (Unit tests, API tests, Browser tests, Autotests, Enterprise Policy tests, etc.)  If yes, please link them below.", answer: "Not Yet"},
                {question: "Verification procedure (how does one check if the feature is WAI?) Steps to reproduce:", answer: "Search + Alt + arrow up,down,left, right. Please review design doc for user flows to test."},
                {question: "Is there a mechanism to turn off the feature if it breaks product functionality or performance?", answer: "Not applicable"},
                {question: "Any new UMA stats planned?", answer: "We will monitor shortcut usage in Uma: Search + Alt + Arrows."},
               ],
      },
      testComments: {
        type: Array,
        value: ["Looks like Laura already confirmed that the shortcut won't conflict with ChromeVox.  We'll also need to verify that ChromeVox behaves appropriately.  By design should it announce the move in some way?",
		"does Chromevox announce move of tabs from display to display? if it does - i would recommend the same to apply to moving windows from display to display.",
		"wait, is there a keyboard shortcut to move tabs instead of windows?  We currently don't announce when you move windows around, since you can only do it with the mouse.  I'll reopen the a11y review and we can move this conversation there!",
		"no there isn't sorry for confusion. saw your comment - that works.",
		"The ChromeVox announcement is planned (and I think we should!) 'active window moved to the left/right/up/down display', happy to discuss a better way to describe this string announcement, thanks!"],
      },
      accComments: {
        type: Array,
        value: ["all looks good to me with Talkback. Thanks!"],
      },
      accSurvey: {
        type: Array,
        value: [
          {question: "Does your feature introduce any new UI or modify any existing UI?", answer: "Yes, you can now swipe to dismiss all cards below the fold on the NTP, i.e. also empty state cards."},
          {question: "Give instructions for how someone could test your feature, including minimum revision / build number, any command-line flags needed, and exactly how to trigger the feature.", answer: "Open a new tab, scroll below the fold, swipe to dismiss (or 'remove' from the long press menu) everything item by item."},
          {question: "Link to any mocks or UI design documents.", answer: "See launch bug"},
          {question: "Are you building non-standard UI or a custom control?", answer: "No"},
          {question: "Please list any custom/non-standard gestures a user would need to use to interact with your feature (e.g. any specific swipes, drags, etc. - a regular tap, long-press, or scrolling a standard Android view is standard and doesn't need to be listed", answer: "None"},
          {question: "If your feature has any web component to it and is written in HTML, does it pass an Accessibility Developer Tools Audit? Install the extension (available here, open Dev Tools, click on the Audits tab, then run an Accessibility audit. Please list any warnings and errors here and an explanation of why they don't apply. If not written in HTML, please write NA.", answer: "NA"},
          {question: "Are you using color, sound, or an image/graphic as the primary way to communicate any information? If so, what alternative have you provided for users who have trouble seeing or hearing?", answer: "Yes, the primary communication is via a visible animation. We have an auditory response which reads out the section title, e.g. 'Item removed: Articles for you"},
          {question: "Have you tested the feature using TalkBack spoken feedback? ", answer: "No"},
        ],
      },
      privacySurvey: {
        type: Array,
        value: [
          {question: "Is there a design doc or PDD?", answer:"go/local-screens-design-doc"},
          {question: "Does your launch meet the Chrome Privacy Guidelines?", answer: "Yes"},
          {question: "Do all of the following apply to your launch? \n 1. This launch does not make any changes to user data handling (local, to/from Google or 3rd party). Or this launch ONLY adds UMA histogram or user actions. \n 2. This launch doesn't add new communication to Google or to 3rd party.\n3. This launch doesn't change UI related to user consent flows, permissions, data handling, or privacy related settings.\n4.This launch doesn't affect sync data deletion or clear browsing data behaviors.\n5.This launch is not exposing user/usage data collected in one feature to another feature/product.\n6.This launch does not change Google's or 3rd parties (websites, apps, etc) access to user's devices, data, or page resources, etc.", answer: "Yes"},
        ],
      },
      privacyComments: {
        type: Array,
        value: [],

      },
      emptySurvey: {
        type: Array,
        value: [{question: "", answer: "No survey available"}]
          },
    };
  }

}
customElements.define(ApprovalPage.is, ApprovalPage);
