-- Copyright 2019 The Chromium Authors. All Rights Reserved.
--
-- Use of this source code is governed by a BSD-style
-- license that can be found in the LICENSE file or at
-- https://developers.google.com/open-source/licenses/bsd


CREATE TABLE IssueSnapshotsToDelete (id INT, issue_id INT, period_start INT UNSIGNED, period_end INT UNSIGNED);

INSERT INTO IssueSnapshotsToDelete (id, issue_id, period_start, period_end)
    (SELECT id, issue_id, period_start, period_end FROM IssueSnapshot
    WHERE period_end = 4294967295
    AND id NOT IN (
        SELECT id FROM IssueSnapshot
        INNER JOIN (
            SELECT issue_id, MAX(period_start) AS maxStart
            FROM IssueSnapshot
            WHERE period_end = 4294967295
            GROUP BY issue_id) AS MaxISTable
    ON IssueSnapshot.issue_id = MaxISTable.issue_id
    AND IssueSnapshot.period_start = MaxISTable.maxStart)
    );

CREATE TABLE IssueSnapshotsToUpdate (issue_id INT, period_start INT UNSIGNED, update_time INT UNSIGNED);

INSERT INTO IssueSnapshotsToUpdate (issue_id, period_start, update_time)
    (SELECT IssueSnapshot.issue_id, IssueSnapshot.period_start, IssueSnapshot.period_end
        FROM IssueSnapshot INNER JOIN (
            SELECT IssueSnapshot.issue_id, IssueSnapshot.period_start, MIN(IssueSnapshot.period_end)
            AS update_time FROM IssueSnapshot
            INNER JOIN IssueSnapshotsToDelete
            ON IssueSnapshotsToDelete.issue_id = IssueSnapshot.issue_id
            AND IssueSnapshotsToDelete.period_start = IssueSnapshot.period_start
            GROUP BY IssueSnapshot.issue_id, IssueSnapshot.period_start
        ) AS IssueSnapshotsUpdate
        ON IssueSnapshot.issue_id = IssueSnapshotsUpdate.issue_id
        AND IssueSnapshot.period_start = IssueSnapshotsUpdate.period_start
        AND IssueSnapshot.period_end = IssueSnapshotsUpdate.update_time
    );

UPDATE IssueSnapshotsToDelete INNER JOIN IssueSnapshotsToUpdate
ON IssueSnapshotsToUpdate.issue_id = IssueSnapshotsToDelete.issue_id
AND IssueSnapshotsToUpdate.period_start = IssueSnapshotsToDelete.period_start
SET period_end = IssueSnapshotsToUpdate.update_time;

UPDATE IssueSnapshot INNER JOIN IssueSnapshotsToDelete
ON IssueSnapshot.id = IssueSnapshotsToDelete.id
SET IssueSnapshot.period_end = IssueSnapshotsToDelete.period_end;
