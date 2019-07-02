-- Delete all issue data for staging project 36.

DELETE FROM IssueSummary
WHERE issue_id IN (SELECT id FROM Issue WHERE project_id = 36)
LIMIT 10000;

DELETE FROM Issue2Label
WHERE issue_id IN (SELECT id FROM Issue WHERE project_id = 36)
LIMIT 10000;

DELETE FROM Issue2Component
WHERE issue_id IN (SELECT id FROM Issue WHERE project_id = 36)
LIMIT 10000;

DELETE FROM Issue2Cc
WHERE issue_id IN (SELECT id FROM Issue WHERE project_id = 36)
LIMIT 10000;

DELETE FROM Issue2FieldValue
WHERE issue_id IN (SELECT id FROM Issue WHERE project_id = 36)
LIMIT 10000;

DELETE FROM IssueStar
WHERE issue_id IN (SELECT id FROM Issue WHERE project_id = 36)
LIMIT 10000;

DELETE FROM Issue2Notify
WHERE issue_id IN (SELECT id FROM Issue WHERE project_id = 36)
LIMIT 10000;

DELETE FROM IssueUpdate
WHERE issue_id IN (SELECT id FROM Issue WHERE project_id = 36)
LIMIT 10000;

DELETE FROM Attachment
WHERE issue_id IN (SELECT id FROM Issue WHERE project_id = 36)
LIMIT 10000;

DELETE FROM CommentContent
WHERE comment_id IN (SELECT id FROM Comment WHERE project_id = 36)
LIMIT 10000;

DELETE FROM Comment
WHERE project_id = 36
LIMIT 10000;

DELETE FROM IssueRelation
WHERE issue_id IN (SELECT id FROM Issue WHERE project_id = 36)
LIMIT 10000;

DELETE FROM IssueRelation
WHERE dst_issue_id IN (SELECT id FROM Issue WHERE project_id = 36)
LIMIT 10000;

DELETE FROM DanglingIssueRelation
WHERE issue_id IN (SELECT id FROM Issue WHERE project_id = 36)
LIMIT 10000;

DELETE FROM IssueFormerLocations
WHERE issue_id IN (SELECT id FROM Issue WHERE project_id = 36)
LIMIT 10000;

DELETE FROM Hotlist2Issue
WHERE issue_id IN (SELECT id FROM Issue WHERE project_id = 36)
LIMIT 10000;

DELETE FROM ReindexQueue
WHERE issue_id IN (SELECT id FROM Issue WHERE project_id = 36)
LIMIT 10000;

DELETE FROM SpamReport
WHERE issue_id IN (SELECT id FROM Issue WHERE project_id = 36)
LIMIT 10000;

DELETE FROM SpamVerdict
WHERE issue_id IN (SELECT id FROM Issue WHERE project_id = 36)
LIMIT 10000;


DELETE FROM Issue
WHERE project_id = 36;

UPDATE LocalIDCounter
SET used_local_id = 0
WHERE project_id = 36;



DELETE FROM IssueSnapshot2Component
WHERE issuesnapshot_id IN (SELECT id FROM IssueSnapshot WHERE project_id = 36)
LIMIT 10000;

DELETE FROM IssueSnapshot2Label
WHERE issuesnapshot_id IN (SELECT id FROM IssueSnapshot WHERE project_id = 36)
LIMIT 10000;

DELETE FROM IssueSnapshot2Cc
WHERE issuesnapshot_id IN (SELECT id FROM IssueSnapshot WHERE project_id = 36)
LIMIT 10000;

DELETE FROM IssueSnapshot2Hotlist
WHERE issuesnapshot_id IN (SELECT id FROM IssueSnapshot WHERE project_id = 36)
LIMIT 10000;

DELETE FROM IssueSnapshot
WHERE project_id = 36
LIMIT 10000;



INSERT INTO Invalidate (kind, cache_key)
VALUES ('project', 0), ('issue', 0), ('issue_id', 0), ('comment', 0);
