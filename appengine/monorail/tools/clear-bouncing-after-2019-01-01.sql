-- Cleaer all bouncing email flags after January 1st, 2019.
-- Accounts that have invalid email addresses will be detected again
-- as soon as one email is sent to that address.

UPDATE User
SET email_bounce_timestamp = NULL
WHERE email_bounce_timestamp > 1546329600
LIMIT 1000;

-- Look at the result, you may want to run it again if 1000 rows were
-- updated because that means that there were more than that many such
-- rows to start.
