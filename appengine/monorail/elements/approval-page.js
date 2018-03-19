'use strict';

class ApprovalPage extends Polymer.Element {
  static get is() { return 'approval-page'; }

  ready() {
    super.ready();
  }

  static get properties() {
    return {
      issueSummary: {
	type: String,
	value: "Issue 2943: Autofill credit card icons"
      },
      issueDescription: {
	type: String,
	value: "More detailed description of what this feautre is. Lorem ipsum dolor sit amet, consectetur adipiscing elit Pellentesque nec vulputate enim. Vestibulum vitae tempor elementum. ivamus vitae libero vitae nisl hendrerit iaculis sit amet nec lacus. Mauris ornare nec nunc id posuere."
      },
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
      phases: {
	type: Array,
	value: [
	  {
	    phaseName: "Beta",
	    approvals: [
	      {
		title: "Privacy",
		survey: [
		  {question: "Describe how this feature changes how any data is handled.", answer: "Everything changes"},
		  {question: "Are there any changes to how PII gets handled?", answer: "Yes"}
		],
		comments: [
                  {user: "tpm@sample.com", content: "We should schedule a meeting with the privacy team ASAP."},
                  {user: "developer@sample.com", content: "We met offline, they've approved this."}
                ],
		labels: [
		  {name: "Status", values: ["Approved"]}
		],
		users: [
		  {name: "Approver(s)", values: ["approver@chromium.org", "privacy@chromium.org"]}
		],
	      },
	      {
                title: "Security",
                survey:	[
                  {question: "What are the possible risks?", answer: "Bad people could break stuff."},
                  {question: "How are you preventing the risks", answer: "We are assuming all people are nice."}
                ],
		comments: [
                  {user: "tpm@sample.com", content: "Please don't make such dangerous assumptions."},
                  {user: "developer@sample.com", content: "Please have more faith in humanity."}
                ],
		labels: [
		  {name: "Status", values: ["Approved"]}
		],
		users: [
		  {name: "Approver(s)", values: ["approver@chromium.org", "approver-group@chromium.org"]}
		],
               },
	      {
		title: "Legal",
		survey: [
		  {question: "Please answer the questions listed in the LegalQuestions link above", answer: ""},
		],
		comments: [
		  {user: "legal@sample.com", content: "Thanks for answering the questions. We have started the Legal review process."}
		],
		urls: [
		  {name: "LegalQuestions", values: ["go/legalquestionnaire"]}
		],
		labels: [
		  {name: "Status", values: ["Approved"]}
		],
		users: [
		  {name: "Approver(s)", values: ["chrome-lawyers@chromium.org"]}
		],
	      }
	    ],
	  },
	  {
	    phaseName: "Stable Exp",
	    approvals: [
	      {
		title: "Test",
		survey: [
		  {question: "Tell us how to test this", answer: "Execute the tests"},
		  {question: "Some question about Finch", answer: "No"}
		],
		comments: [
                  {user: "tpm@sample.com", content: "These answers are unacceptable."},
                  {user: "developer@sample.com", content: "My bad"}
                ],
		labels: [
		  {name: "Status", values: ["Approved"]}
		],
		users: [
		  {name: "Approver(s)", values: ["approver@chromium.org", "approver-group@chromium.org"]}
		],
	      },
	      {
		title: "UX",
		survey: [
		  {question: "What are you building?", answer: "Something amazing"},
		  {question: "Are we putting users first?", answer: "Yes, everything else is following"}
		],
		comments: [
		  {user: "daisy@sample.com", content: "This is amazing! Wonderful idea."},
		  {user: "oldsport@sample.com", content: "Your teams are doing incredible things!"}
		],
		urls: [
		  {name:"UI-FAQ", values: ["go/ui-review-faq"]},
		  {name:"Mocks", values: ["go/auto-fill-mocks"]}
		],
		labels: [
		  {name: "Status", values: ["Approved"]}
		],
		users: [
		  {name: "Approver(s)", values: ["approver@chromium.org", "approver-group@chromium.org"]}
		],
	      },
	       {
		title: "Accessibility",
		survey: [
		  {question: "List the UX changes you've made and the intended behavior of each component", answer: "Moved button below description section"},
		  {question: "Is there any information that is only indicated using color?", answer: "No, a status icon turns green or red but there also a text that states the current status."}
		],
		comments: [
		  {user: "daisy@sample.com", content: "This is amazing! Wonderful idea."},
		  {user: "oldsport@sample.com", content: "Your teams are doing incredible things!"}
		],
		urls: [
		  {name:"Accessibility-screenreaders-faq", values: ["go/screenreaders-faq"]},
		],
		labels: [
		  {name: "Status", values: ["Approved"]}
		],
		users: [
		  {name: "Approver(s)", values: ["approver@chromium.org", "approver-group@chromium.org"]}
		],
	      },
	      {
		title: "Leadership",
		survey: [
		  {question: "Summarize this feature and how it impacts our users", answer: "TLDR: ...."},
		],
		comments: [
		  {user: "tpm@sample.com", content: "Please take this seriously"},
		  {user: "developer@sample.com", content: "Absolutely not."}
		],
		urls: [],
		labels: [
		  {name: "Status", values: ["Approved"]}
		],
		users: [
		  {name: "Approver(s)", values: ["leadership@chromium.org"]}
		],
	      }
	    ],
	  },
	  {
	    phaseName: "Stable",
	    approvals: [
	      {
		title: "Leadership",
		survey: [
		  {question: "Are there any significant changes since Stable(1%)?", answer: "Who's to say"},
		],
		comments: [
		  {user: "tpm@sample.com", content: "Please take this seriously"},
		  {user: "developer@sample.com", content: "Absolutely not."}
		],
		urls: [],
		labels: [
		  {name: "Status", values: ["Approved"]}
		],
		users: [
		  {name: "Approver(s)", values: ["leadesrship@chromium.org"]}
		],
	      }
	    ],
	  },
	],
      }
    };
  }

  overviewPhaseSelected(e) {
    this.$.carousel.overviewPhaseSelected(e);
  }


}
customElements.define(ApprovalPage.is, ApprovalPage);
