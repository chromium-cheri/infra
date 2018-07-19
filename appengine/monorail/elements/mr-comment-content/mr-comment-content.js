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
      // NOTE: This is not secure. It's just to temporarily remove extra HTML
      // that would show as plaintext.
      _contentWithoutHtml: {
        type: String,
        computed: '_stripHtml(content)',
      },
      _textRuns: {
        type: Array,
        value: () => ([]),
      },
    };
  }

  static get observers() {
    return [
      '_computeTextRuns(content)',
    ]
  }

  _computeCommentLines(comment) {
    return comment.trim().split(/(\r?\n)/);
  }

  _stripHtml(comment) {
    const temp = document.createElement('DIV');
    temp.innerHTML = comment;
    return temp.textContent || temp.innerText;
  }

  _isTagEqual(tag, str) {
    return tag == str;
  }

  _computeTextRuns(content) {
    // TODO(jojwang): monorail:4033, add autolinking for issues, users, links, etc.
    Polymer.RenderStatus.afterNextRender(this, function() {
      const chunks = content.trim().split(/(<b>[^<]+<\/b>)|(\r?\n)/);
      let textRuns = [];
      chunks.forEach(chunk => {
        textRuns.push.apply(textRuns, this._createTextRuns(chunk));
      });
      this.set('_textRuns', textRuns);
    });
  }

  _createTextRuns(chunk, optMakeBold = false) {
    let lines = []
    if (chunk) {
      if (chunk.startsWith('<b>') && chunk.endsWith('</b>')) {
        let boldLines = chunk.slice(3, -4).split(/(\r?\n)/);
        boldLines.forEach(line => {
          lines.push.apply(lines, this._createTextRuns(line, true));
        });
      }
      else if (chunk.match(/\r/) || (chunk.match(/\n/))) {
        lines.push({tag:'br'});
      } else {
        let line = optMakeBold ? {tag:'b', content:chunk} : {content:chunk};
        lines.push(line);
      }
    }
    return lines;
  }

}
customElements.define(MrCommentContent.is, MrCommentContent);
