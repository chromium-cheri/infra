'use strict';

/**
 * `<mr-comment-content>`
 *
 * Displays text for a comment.
 *
 */
class MrCommentContent extends Polymer.Element {
  static get is() {
    return 'mr-comment-content';
  }

  static get properties() {
    return {
      content: String,
      _textRuns: {
	type: Array,
	computed: '_computeTextRuns(content)',
      },
    };
  }

  _isTagEqual(tag, str) {
    return tag == str;
  }

  _computeTextRuns(content) {
    const chunks = content.trim().split(/(<b>[^<]+<\/b>)|(\r?\n)/);
    let textRuns = [];
    chunks.forEach(chunk => {
      if (chunk) {
	let textRun = {};
	if (chunk.match(/\r/)) {
	  textRun.tag = 'br';
	} else if (chunk.startsWith('<b>') && chunk.endsWith('</b>')) {
	  textRun.content = chunk.slice(3,-4);
	  textRun.tag = 'b';
	} else {
	  textRun.content = chunk;
	}
	textRuns.push(textRun);
      }
    });
    return textRuns;
  }

}
customElements.define(MrCommentContent.is, MrCommentContent);
