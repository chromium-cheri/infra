import sinon from 'sinon';
import {assert} from 'chai';
import {GoogleIssueTracker} from './federated.js';

describe('GoogleIssueTracker', () => {
  describe('isShortlinkValid', () => {

    it('Returns true for valid links', () => {
      assert.isTrue(GoogleIssueTracker.isShortlinkValid('b/1'));
      assert.isTrue(GoogleIssueTracker.isShortlinkValid('b/1234'));
      assert.isTrue(GoogleIssueTracker.isShortlinkValid('b/12345678'));
    });

    it('Returns false for invalid links', () => {
      assert.isFalse(GoogleIssueTracker.isShortlinkValid('b'));
      assert.isFalse(GoogleIssueTracker.isShortlinkValid('b/'));
      assert.isFalse(GoogleIssueTracker.isShortlinkValid('b//123456'));
      assert.isFalse(GoogleIssueTracker.isShortlinkValid('b/123/123'));
      assert.isFalse(GoogleIssueTracker.isShortlinkValid('b123/123'));
      assert.isFalse(GoogleIssueTracker.isShortlinkValid('b/123a456'));
    });

  });
});
