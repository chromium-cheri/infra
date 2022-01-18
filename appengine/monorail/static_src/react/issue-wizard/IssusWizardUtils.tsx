import {customQuestions, IssueType} from "./IssueWizardTypes";

export function GetIssueTypeMap (issues: IssueType[]) {
  let issueUserNameAndTopicMap = new Map<string, string[]>();

  issues.forEach((issue) => {
    if (issue.enabled) {
      const currentIssueUser = issue.user;
      const currentIssueName = issue.name;
      const topics = issueUserNameAndTopicMap.get(currentIssueUser) ?? [];
      topics.push(currentIssueName);
      issueUserNameAndTopicMap.set(currentIssueUser, topics);
    }
  });

  return issueUserNameAndTopicMap;
}

export function GetIssueCustomQuesitonsMap(issues: IssueType[]) {
  let issueCustomQuestionsMap = new Map<string,customQuestions[] | null>();
  issues.forEach((issue) => {
    issueCustomQuestionsMap.set(issue.name, issue.customQuestions ?? null);
  })
  return issueCustomQuestionsMap;
}
