-- Copyright 2019 The Chromium Authors. All Rights Reserved.
--
-- Use of this source code is governed by a BSD-style
-- license that can be found in the LICENSE file or at
-- https://developers.google.com/open-source/licenses/bsd

-- Update duplicate IssueSnapshot rows
-- Bug: 6020 (https://bugs.chromium.org/p/monorail/issues/detail?id=6020)

CREATE TABLE IssueSnapshotsToUpdate (id INT, issue_id INT, period_start INT UNSIGNED, update_time INT UNSIGNED);

INSERT INTO IssueSnapshotsToUpdate (id, issue_id, period_start, update_time)
    (SELECT ToUpdate.id, IssueSnapshot.issue_id, IssueSnapshot.period_start, IssueSnapshot.period_end
        FROM IssueSnapshot INNER JOIN (
            SELECT NeedsUpdate.id, IssueSnapshot.issue_id, IssueSnapshot.period_start, MIN(IssueSnapshot.period_end)
            AS update_time FROM IssueSnapshot
            INNER JOIN (SELECT id, issue_id, period_start, period_end FROM IssueSnapshot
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
                ) AS NeedsUpdate
            ON NeedsUpdate.issue_id = IssueSnapshot.issue_id
            AND NeedsUpdate.period_start = IssueSnapshot.period_start
            GROUP BY NeedsUpdate.issue_id, IssueSnapshot.period_start
        ) AS ToUpdate
        ON IssueSnapshot.issue_id = ToUpdate.issue_id
        AND IssueSnapshot.period_start = ToUpdate.period_start
        AND IssueSnapshot.period_end = ToUpdate.update_time
    );

UPDATE IssueSnapshot INNER JOIN IssueSnapshotsToUpdate
ON IssueSnapshot.id = IssueSnapshotsToUpdate.id
SET IssueSnapshot.period_end = IssueSnapshotsToUpdate.update_time;
