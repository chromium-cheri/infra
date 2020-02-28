-- This view contains the number of comments posted on the
-- final patchset for each analyzer.
--
-- This could be thought of as roughly the number of "ignored"
-- comments, that were never fixed and thus probably not useful.
WITH
  -- LastPatchsets has one row for each change and includes
  -- the final patchset number.
  LastPatchsets AS (
  SELECT
    gerrit_revision.project,
    gerrit_revision.change,
    MAX(revision_number) AS last_patchset
  FROM
    `tricium-prod.analyzer.results`
  GROUP BY
    project,
    change),
  -- LastPatchsetCommentPosts has one row per comment post
  -- on the final patchset of each change, and includes the
  -- number of posted (selected) comments.
  LastPatchsetCommentPosts AS (
  SELECT
    project,
    gerrit_revision.change,
    LastPatchsets.last_patchset,
    c.analyzer,
    COUNTIF(c.selected=TRUE) AS num_comments
  FROM
    `tricium-prod.analyzer.results`,
    UNNEST(comments) AS c
  JOIN
    LastPatchsets
  ON
    gerrit_revision.project = LastPatchsets.project
    AND gerrit_revision.change = LastPatchsets.change
    AND revision_number = LastPatchsets.last_patchset
  GROUP BY
    project,
    change,
    last_patchset,
    analyzer)
SELECT
  analyzer,
  SUM(num_comments) AS last_comments
FROM
  LastPatchsetCommentPosts
GROUP BY
  analyzer
ORDER BY
  analyzer ASC;
