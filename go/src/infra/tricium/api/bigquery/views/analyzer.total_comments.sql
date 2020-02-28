-- The total number of comments across all projects, by analyzer.
WITH
  -- IndividualCommentPosts has one row per comment, with columns indicating
  -- the analyzer name as well as whether the comment was included.
  IndividualCommentPosts AS (
  SELECT
    gerrit_revision.project,
    gerrit_revision.git_ref,
    revision_number,
    -- aka patchset number
    c.comment.path AS comment_path,
    c.analyzer,
    c.comment.category,
    c.comment.start_line,
    c.comment.end_line,
    c.comment.start_char,
    c.comment.end_char,
    -- num_included_comments is 1 if comment was selected, 0 otherwise.
    -- Selected comments are generally those in changed lines, and they
    -- should be those comments that are actually posted and seen.
    COUNTIF(c.selected=TRUE) AS num_included_comments
  FROM
    `tricium-prod.analyzer.results`,
    UNNEST(comments) AS c
  GROUP BY
    project,
    git_ref,
    revision_number,
    comment_path,
    analyzer,
    category,
    start_line,
    end_line,
    start_char,
    end_char),
  CommentPostsPerRun AS (
  SELECT
    git_ref,
    revision_number,
    project,
    analyzer,
    SUM(num_included_comments) AS num_comments
  FROM
    IndividualCommentPosts
  GROUP BY
    project,
    git_ref,
    revision_number,
    analyzer,
    num_included_comments)
SELECT
  analyzer,
  SUM(num_comments) AS total_comments
FROM
  CommentPostsPerRun
GROUP BY
  analyzer
ORDER BY
  analyzer ASC;
