DROP INDEX TestResultByTestName;
DROP INDEX BinaryExecutionByBucketBuilderAndStep;
DROP TABLE TestResult;
DROP TABLE BinaryExecution;

CREATE TABLE BinaryExecution (
  BinaryExecutionId STRING(1024),
  BuildId INT64,
  BucketName STRING(1024),
  Duration INT64 NOT NULL,
  NumShards INT64,
  Shard INT64,
  StartTime TIMESTAMP NOT NULL,
  StepName STRING(1024),
  BuilderName STRING(1024),
  SwarmingTaskId STRING(MAX),
) PRIMARY KEY(BinaryExecutionId);

CREATE INDEX BinaryExecutionByBucketBuilderAndStep ON BinaryExecution(BucketName, BuilderName, StepName);

CREATE TABLE TestResult (
  AttemptNumber INT64,
  BinaryExecutionId STRING(1024),
  TestName STRING(1024),
  Actual STRING(1024),
  Duration INT64,
  Expected STRING(1024),
  Unexpected BOOL,
) PRIMARY KEY(BinaryExecutionId, TestName, AttemptNumber),
  INTERLEAVE IN PARENT BinaryExecution ON DELETE CASCADE;

CREATE INDEX TestResultByTestName ON TestResult(BinaryExecutionId, TestName), INTERLEAVE IN BinaryExecution

