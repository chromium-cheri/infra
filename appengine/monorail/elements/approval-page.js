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
	    phaseName: "Canary",
	    approvals: [
	      {
		title: "UI",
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
		title: "Product",
		survey: [
		  {question: "What are you building?", answer: "Something fantastic"},
		  {question: "Will this hurt us or our users?", answer: "No way"}
		],
		comments: [
		  {user: "gatsby@greenlight.com", content: "Awesome stuff, I'm going to buy you a canoe."},
		  {user: "jjj@bigG.com", content: "Everyone take googlegeist right now."}
		],
		urls: [],
		labels: [
		  {name: "Status", values: ["Approved"]}
		],
		users: [
		  {name: "Approver(s)", values: ["approver@chromium.org", "approver-group@chromium.org"]}
		],
	      }
	    ],
	  },
	  {
	    phaseName: "Dev-Exp",
	    approvals: [
	      {
		title: "Eng",
		survey: [
		  {question: "Are you doing this the best way?", answer: "who's to say"},
		  {question: "Can you explain your implementation plans?", answer: "I'm trying"}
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
		  {name: "Approver(s)", values: ["approver@chromium.org", "approver-group@chromium.org"]}
		],
	      },
	    ],
	  },
	  {
	    phaseName: "Beta",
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
              }
	    ],
	  },
	  {
	    phaseName: "Stable-Exp",
	    approvals: [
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
	  }
	],
      }
    };
  }

  overviewPhaseSelected(e) {
    this.$.carousel.overviewPhaseSelected(e);
  }


}
customElements.define(ApprovalPage.is, ApprovalPage);
