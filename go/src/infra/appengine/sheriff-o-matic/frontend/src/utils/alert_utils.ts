// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { DateTime } from "luxon";
import {
  AlertJson,
  AnnotationJson,
  Bug,
  AlertExtensionJson,
  AlertReasonJson,
  AlertReasonTestJson,
  AnnotationsData,
  AlertBuilderJson,
} from "../server_json";

// --- Constants ---
const RECENT_UNGROUPED_RESOLVED_MS = 24 * 3600 * 1000; // 1 day in milliseconds

// --- Utility Functions ---

/**
 * Generate RFC4122 version 4 compliant UUID.
 */
export const generateUUID = (): string => {
  return "xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx".replace(/[xy]/g, function (c) {
    var r = (Math.random() * 16) | 0,
      v = c == "x" ? r : (r & 0x3) | 0x8;
    return v.toString(16);
  });
};

/**
 * Safely retrieves an annotation.
 */
export const getAnnotationInternal = (
  annotationsMap: AnnotationsData | null | undefined,
  alert: AlertJson | null,
): AnnotationJson | null => {
  if (!annotationsMap || !alert?.key) {
    return null;
  }
  try {
    const decodedKey = decodeURIComponent(alert.key);
    return annotationsMap[decodedKey] ?? null;
  } catch (e) {
    return annotationsMap[alert.key] ?? null;
  }
};

/**
 * Counts the number of builders.
 */
export const countBuilders = (alert: AlertJson): number => {
  if (alert.grouped && alert.alerts) {
    return alert.alerts.reduce(
      (sum, subAlert) => sum + countBuilders(subAlert),
      0,
    );
  } else if (alert.extension?.builders) {
    return alert.extension.builders.length;
  } else if (!alert.grouped) {
    return 1;
  } else {
    return 0;
  }
};

/**
 * Calculates a human-readable duration string for an alert using Luxon.
 */
export const calculateDuration = (alert: AlertJson): string => {
  if (!alert.start_time) return "";
  try {
    const start = DateTime.fromSeconds(alert.start_time);
    const end =
      alert.extension?.is_finished && alert.time
        ? DateTime.fromSeconds(alert.time)
        : DateTime.now();

    if (end < start) {
      return "just now";
    }
    const duration = end.diff(start);
    return duration.rescale().toHuman({
      listStyle: "narrow",
      maximumFractionDigits: 0,
    });
  } catch (e) {
    console.error("Error calculating duration:", e);
    return "invalid date";
  }
};

export const searchLinks = (
  links: { title: string; href: string }[] | undefined,
  re: RegExp,
): boolean => {
  return !!links?.some((link) => link.title?.match(re) || link.href?.match(re));
};
export const searchTests = (
  tests: AlertReasonTestJson[] | undefined,
  re: RegExp,
): boolean => {
  return !!tests?.some(
    (test) => test.test_name?.match(re) || test.test_id?.match(re),
  );
};
export const searchBuildExtension = (
  extension: AlertExtensionJson | undefined,
  re: RegExp,
): boolean => {
  if (!extension) return false;
  if (extension.builders?.some((builder) => builder.name?.match(re)))
    return true;
  if (extension.reason?.step?.match(re)) return true;
  if (searchTests(extension.reason?.tests, re)) return true;
  if (
    extension.suspected_cls?.some(
      (cl) =>
        cl.url?.match(re) || cl.subject?.match(re) || cl.author?.match(re),
    )
  )
    return true;
  if (
    extension.culprits?.some(
      (c) => c.project?.match(re) || c.ref?.match(re) || c.revision?.match(re),
    )
  )
    return true;
  return false;
};
export const searchBugs = (bugs: Bug[] | undefined, re: RegExp): boolean => {
  return !!bugs?.some(
    (bug) =>
      bug.id?.toString().match(re) ||
      bug.summary?.match(re) ||
      bug.projectId?.match(re),
  );
};

export const searchAlert = (
  alert: AlertJson,
  re: RegExp,
  annotationsMap: AnnotationsData | null | undefined,
): boolean => {
  if (alert.key && decodeURIComponent(alert.key).match(re)) return true;
  if (alert.title?.match(re)) return true;
  if (alert.body?.match(re)) return true;
  if (calculateDuration(alert).match(re)) return true;
  if (searchLinks(alert.links, re)) return true;

  const ann = getAnnotationInternal(annotationsMap, alert);
  if (searchBugs(ann?.bugs, re)) return true;
  if ((ann?.comments?.filter((c) => c.text?.match(re))?.length || 0) > 0)
    return true;

  if (searchBuildExtension(alert.extension, re)) return true;

  if (alert.grouped && alert.alerts?.length) {
    if (
      alert.alerts.some((subAlert) => searchAlert(subAlert, re, annotationsMap))
    )
      return true;
  }
  return false;
};

export const sortAlerts = (
  alerts: AlertJson[],
  annotations: AnnotationsData | null | undefined,
): AlertJson[] => {
  const getAnn = (alert: AlertJson) =>
    getAnnotationInternal(annotations, alert);
  const sorted = [...alerts];

  sorted.sort((a, b) => {
    const aAnn = getAnn(a);
    const bAnn = getAnn(b);
    const aResolved = !!a.resolved;
    const bResolved = !!b.resolved;

    if (aResolved !== bResolved) return aResolved ? 1 : -1;

    if (aResolved) {
      const aBuildersCount = countBuilders(a);
      const bBuildersCount = countBuilders(b);
      if (aBuildersCount !== bBuildersCount) {
        return bBuildersCount - aBuildersCount;
      }
      const aTime = DateTime.fromSeconds(a.time ?? a.start_time ?? 0);
      const bTime = DateTime.fromSeconds(b.time ?? b.start_time ?? 0);
      return bTime.toMillis() - aTime.toMillis();
    }

    const offlineSeverity = 7;
    const aIsInfra = a.type === "infra-failure";
    const bIsInfra = b.type === "infra-failure";

    if (aIsInfra !== bIsInfra) return aIsInfra ? 1 : -1;
    // Ensure severity is treated as a number, provide a default if not
    const aSeverityNum = typeof a.severity === "number" ? a.severity : Infinity;
    const bSeverityNum = typeof b.severity === "number" ? b.severity : Infinity;

    if (
      (aSeverityNum === offlineSeverity) !==
      (bSeverityNum === offlineSeverity)
    ) {
      return aSeverityNum === offlineSeverity ? 1 : -1;
    }
    if (aSeverityNum !== bSeverityNum) return aSeverityNum - bSeverityNum;

    const aSnoozed = !!aAnn?.snoozed;
    const bSnoozed = !!bAnn?.snoozed;
    if (aSnoozed !== bSnoozed) return aSnoozed ? 1 : -1;

    const aHasBugs = !!(aAnn?.bugs && aAnn.bugs.length > 0);
    const bHasBugs = !!(bAnn?.bugs && bAnn.bugs.length > 0);
    if (!aSnoozed && !bSnoozed && aHasBugs !== bHasBugs)
      return aHasBugs ? 1 : -1;

    const aBuilders = countBuilders(a);
    const bBuilders = countBuilders(b);
    if (aBuilders !== bBuilders) return aBuilders - bBuilders;

    const aTitle = a.title || "";
    const bTitle = b.title || "";
    if (aTitle !== bTitle) return aTitle.localeCompare(bTitle);

    const aStartTime = DateTime.fromSeconds(a.start_time ?? 0);
    const bStartTime = DateTime.fromSeconds(b.start_time ?? 0);
    return bStartTime.toMillis() - aStartTime.toMillis();
  });
  return sorted;
};

export const filterUngroupedResolved = (alerts: AlertJson[]): AlertJson[] => {
  const now = DateTime.now();
  const cutoff = now.minus({ milliseconds: RECENT_UNGROUPED_RESOLVED_MS });

  return alerts.filter((alert) => {
    if (!alert.resolved) return true;
    if (alert.grouped) return true;

    try {
      const alertTime = DateTime.fromSeconds(
        alert.time ?? alert.start_time ?? 0,
      );
      return alertTime > cutoff;
    } catch (e) {
      console.error("Error parsing alert time for filtering:", alert.key, e);
      return false;
    }
  });
};

/**
 * Processes raw alerts, forms groups, and adds individual alerts.
 */
export const computeProcessedAlerts = (
  unresolvedAlerts: AlertJson[] | undefined,
  resolvedAlerts: AlertJson[] | undefined,
  annotations: AnnotationsData | null | undefined,
): AlertJson[] => {
  const allRawAlerts: AlertJson[] = [
    ...(unresolvedAlerts?.map((a) => ({ ...a, resolved: false })) ?? []),
    ...(resolvedAlerts?.map((a) => ({ ...a, resolved: true })) ?? []),
  ];

  const finalProcessedAlerts: AlertJson[] = [];
  const groupsMap = new Map<string, AlertJson[]>();
  const memberAlertKeysInAnyGroup = new Set<string>();

  for (const alert of allRawAlerts) {
    const ann = getAnnotationInternal(annotations, alert);
    const groupID = ann?.group_id;

    if (groupID) {
      if (!groupsMap.has(groupID)) {
        groupsMap.set(groupID, []);
      }
      groupsMap.get(groupID)!.push(alert);
      memberAlertKeysInAnyGroup.add(alert.key);
    }
  }

  groupsMap.forEach((memberAlerts, groupID) => {
    if (memberAlerts.length > 0) {
      const groupSpecificAnnotation =
        annotations?.[groupID] || annotations?.[`group-${groupID}`];
      const firstAlertInGroup = memberAlerts[0];

      const groupStartTime = memberAlerts.reduce(
        (min, a) => Math.min(min, a.start_time || Infinity),
        Infinity,
      );
      const groupLatestTime = memberAlerts.reduce(
        (max, a) => Math.max(max, a.time || a.start_time || 0),
        0,
      );
      const isGroupResolved = memberAlerts.every((a) => a.resolved);

      const allBuilders = memberAlerts.flatMap(
        (a) => a.extension?.builders || [],
      );
      const uniqueBuildersMap = new Map<string, AlertBuilderJson>();
      allBuilders.forEach((b) => {
        if (b?.name) uniqueBuildersMap.set(b.name, b);
      });

      const allLinks = memberAlerts.flatMap((a) => a.links || []);
      const uniqueLinksMap = new Map<string, { title: string; href: string }>();
      allLinks.forEach((l) => {
        if (l?.href) uniqueLinksMap.set(l.href, l);
      });

      // Construct a default AlertReasonJson if none available
      const defaultReason: AlertReasonJson = {
        num_failing_tests: 0,
        step: "Multiple steps or N/A",
        tests: [],
      };

      // Construct default extension fields
      const defaultExtension: AlertExtensionJson = {
        builders: [],
        culprits: null,
        has_findings: false,
        is_finished: true, // Default to finished for a group unless logic dictates otherwise
        is_supported: true,
        reason: defaultReason,
        regression_ranges: [],
        suspected_cls: null,
        tree_closer: false, // Must be literal false
      };

      const syntheticGroupAlert: AlertJson = {
        key: `group-${groupID}`,
        // AnnotationJson has groupID, not title. Use groupID for the group's title.
        title: groupSpecificAnnotation?.group_id || groupID,
        type: "group",
        // Severity: use first alert's severity or aggregate (e.g., min for most severe)
        severity: firstAlertInGroup.severity, // Or Math.min(...memberAlerts.map(a => a.severity))
        start_time:
          groupStartTime === Infinity
            ? firstAlertInGroup.start_time || 0
            : groupStartTime,
        time: groupLatestTime,
        alerts: [...memberAlerts].sort(
          (a, b) => (a.start_time || 0) - (b.start_time || 0),
        ),
        grouped: true,
        resolved: isGroupResolved,
        extension: {
          ...defaultExtension, // Start with defaults
          ...(firstAlertInGroup.extension || {}), // Spread first alert's extension if it exists
          // Then override with aggregated or specific group values
          builders: Array.from(uniqueBuildersMap.values()),
          has_findings: memberAlerts.some((a) => a.extension?.has_findings),
          is_finished: memberAlerts.every((a) => a.extension?.is_finished),
          // reason, culprits, regression_ranges, suspected_cls are complex to aggregate.
          // Use reason from first alert or a generic group reason.
          reason: firstAlertInGroup.extension?.reason || {
            num_failing_tests: memberAlerts.reduce(
              (sum, a) => sum + (a.extension?.reason?.num_failing_tests || 0),
              0,
            ),
            step: "Multiple steps involved",
            tests: [], // Aggregating tests is complex, could take from first or leave empty for group
          },
          tree_closer: false, // Must be the literal 'false'
        },
        links: Array.from(uniqueLinksMap.values()),
        // `tags` is `null` in both AlertJson and AnnotationJson, so this is fine.
        tags: groupSpecificAnnotation?.tags || null,
        body: `This group contains ${memberAlerts.length} alert(s).`,
      };
      finalProcessedAlerts.push(syntheticGroupAlert);
    }
  });

  for (const alert of allRawAlerts) {
    if (!memberAlertKeysInAnyGroup.has(alert.key)) {
      finalProcessedAlerts.push(alert);
    }
  }

  const sortedAlerts = sortAlerts(finalProcessedAlerts, annotations);
  const filteredAlerts = filterUngroupedResolved(sortedAlerts);

  return filteredAlerts;
};

export const filterAlertsByPattern = (
  alerts: AlertJson[],
  pattern: string,
  annotations: AnnotationsData | null | undefined,
): AlertJson[] => {
  if (!pattern) return alerts;
  try {
    const regex = new RegExp(pattern, pattern.match(/[A-Z]/) ? "" : "i");
    return alerts.filter((alert) => searchAlert(alert, regex, annotations));
  } catch (e) {
    console.error("Invalid regex pattern:", pattern, e);
    return [];
  }
};

export const computeCategories = (alerts: AlertJson[]): number[] => {
  const categories = new Set<number>();
  alerts.forEach((alert) => {
    let cat: number;
    const isInfra = alert.type === "infra-failure";
    if (alert.resolved) {
      cat = 10000;
    } else if (isInfra) {
      cat = 3;
    } else {
      cat = typeof alert.severity === "number" ? alert.severity : 4;
    }
    categories.add(cat);
  });
  return Array.from(categories).sort((a, b) => a - b);
};

export const getCategoryTitle = (category: number): string => {
  return (
    {
      0: "Tree closers",
      2: "Hung builders",
      3: "Infra failures",
      4: "Reliable failures",
      5: "New failures",
      6: "Idle builders",
      7: "Offline builders",
      10000: "Recently resolved alerts",
    }[category] || `Unknown Category (${category})`
  );
};

export const filterAlertsByCategory = (
  alerts: AlertJson[],
  category: number,
): AlertJson[] => {
  const isInfraType = (alert: AlertJson) => alert.type === "infra-failure";
  return alerts.filter((alert) => {
    if (category === 10000) return alert.resolved === true;
    if (alert.resolved) return false;
    if (category === 3)
      return isInfraType(alert) || alert.severity === category;
    return !isInfraType(alert) && alert.severity === category;
  });
};

export const formatDateTimeLLL = (
  dt: DateTime | null | undefined,
  locale = "en-US",
): string => {
  if (!dt || !dt.isValid) return "Invalid Date";
  try {
    return dt.setLocale(locale).toLocaleString(DateTime.DATETIME_MED);
  } catch (e) {
    console.error("Error formatting date LLL:", e);
    return dt.toISO() ?? "Invalid Date";
  }
};

export const calculateSnoozeTimeLeft = (snoozeTimeEpoch?: number): string => {
  if (!snoozeTimeEpoch) return "";
  try {
    const now = DateTime.now();
    const later = DateTime.fromSeconds(snoozeTimeEpoch);

    if (later <= now) return "Expired";

    const duration = later.diff(now, ["days", "hours", "minutes", "seconds"]);
    const parts: string[] = [];
    const days = Math.floor(duration.days);
    const hours = Math.floor(duration.hours);
    const minutes = Math.floor(duration.minutes);
    const seconds = Math.floor(duration.seconds);

    if (days > 0) parts.push(`${days}d`);
    if (hours > 0) parts.push(`${hours}h`);
    if (minutes > 0 && days === 0) parts.push(`${minutes}m`);
    if (
      parts.length === 0 &&
      seconds > 0 &&
      days === 0 &&
      hours === 0 &&
      minutes === 0
    )
      parts.push(`${seconds}s`);

    return parts.length > 0 ? parts.join(" ") + " left" : "Expiring now";
  } catch (e) {
    console.error("Error calculating snooze time left:", e);
    return "Error";
  }
};

export const calculateTimeFromNow = (
  startTimeEpoch?: number,
  locale = "en-US",
): string => {
  if (!startTimeEpoch) return "";
  try {
    const start = DateTime.fromSeconds(startTimeEpoch);
    return start.setLocale(locale).toRelative() ?? "";
  } catch (e) {
    console.error("Error calculating time from now:", e);
    return "Invalid date";
  }
};
