CREATE TABLE BinaryExecution (
  BinaryExecutionId STRING(1024) NOT NULL,

  BuildId INT64,
  BucketName STRING(1024),
	Project STRING(1024),

  SwarmingTaskId STRING(MAX),
  NumShards INT64,
  Shard INT64,

	SwarmingTags ARRAY<STRING(1024)>,

  StartTime TIMESTAMP NOT NULL,
  Duration INT64 NOT NULL,

  MasterName STRING(1024),
  StepName STRING(1024),
  BuilderName STRING(1024),

	Status STRING(MAX)
) PRIMARY KEY(BinaryExecutionId);

CREATE INDEX BinaryExecutionByBucketBuilderAndStep ON BinaryExecution(BucketName, BuilderName, StepName);

CREATE TABLE TestResult (
  AttemptNumber INT64,
  BinaryExecutionId STRING(1024) NOT NULL,
  TestName STRING(1024),
  Actual ARRAY<STRING(1024)>,
  Duration INT64,
  Expected ARRAY<STRING(1024)>,
  Unexpected BOOL,
) PRIMARY KEY(BinaryExecutionId, TestName, AttemptNumber),
  INTERLEAVE IN PARENT BinaryExecution ON DELETE CASCADE;

CREATE INDEX TestResultByTestName ON TestResult(BinaryExecutionId, TestName), INTERLEAVE IN BinaryExecution

