// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { useCallback, useMemo } from "react";
import {
  AlertJson,
  AnnotationsData,
  AnnotationJson as ServerAnnotationJson,
} from "../server_json";
import { AlertAnnotationActions } from "./use_alert_annotations";

// Local type for AnnotationJson based on provided structure
interface AnnotationJson extends ServerAnnotationJson {
  snoozeTime?: number; // epoch seconds
}

// Extend AlertAnnotationActions to include the new function type and isLoading
interface ExtendedAlertAnnotationActions extends AlertAnnotationActions {
  clearSnoozeForAlerts: (alertKeys: string[]) => Promise<void>;
  isLoading: boolean;
  submitDirectAnnotationChange: (payload: {
    alertKey: string;
    type: "add" | "remove";
    change: { [key: string]: any };
  }) => Promise<void>;
}

interface UseBulkActionsProps {
  selectedAlerts: AlertJson[];
  annotationsMap: AnnotationsData | undefined;
  annotationActions: ExtendedAlertAnnotationActions;
}

export interface BulkActionHandlers {
  canLinkBug: boolean;
  canGroup: boolean;
  canUngroup: boolean;
  handleLinkBugBulk: () => void;
  handleGroupBulk: () => void;
  handleUngroupBulk: () => void;
  isActionLoading: boolean;

  snoozeButtonText: string;
  handleSnoozeOrUnsnoozeBulk: () => void;
  isSnoozeButtonDisabled: boolean;
}

export const useBulkActions = ({
  selectedAlerts,
  annotationsMap,
  annotationActions,
}: UseBulkActionsProps): BulkActionHandlers => {
  const selectionCount = selectedAlerts.length;
  const isActionLoading = annotationActions.isLoading || false;

  const isAlertEffectivelySnoozed = useCallback(
    (alertKey: string): boolean => {
      if (!annotationsMap) return false;
      const decodedKey = decodeURIComponent(alertKey);
      const annotation = annotationsMap[decodedKey] as
        | AnnotationJson
        | undefined;

      if (annotation && typeof annotation.snoozeTime === "number") {
        return annotation.snoozeTime * 1000 > Date.now();
      }
      return false;
    },
    [annotationsMap],
  );

  const { allSelectedAreSnoozed } = useMemo(() => {
    if (selectionCount === 0) {
      return { allSelectedAreSnoozed: false };
    }
    for (const alert of selectedAlerts) {
      if (!isAlertEffectivelySnoozed(alert.key)) {
        return { allSelectedAreSnoozed: false };
      }
    }
    return { allSelectedAreSnoozed: true };
  }, [selectedAlerts, selectionCount, isAlertEffectivelySnoozed]);

  const snoozeButtonMode = useMemo(() => {
    if (allSelectedAreSnoozed && selectionCount > 0) {
      return "UNSNOOZE";
    }
    return "SNOOZE";
  }, [selectionCount, allSelectedAreSnoozed]);

  const handleSnoozeOrUnsnoozeBulk = () => {
    if (snoozeButtonMode === "UNSNOOZE") {
      if (annotationActions.clearSnoozeForAlerts) {
        annotationActions.clearSnoozeForAlerts(
          selectedAlerts.map((a) => a.key),
        );
      } else {
        console.warn(
          "clearSnoozeForAlerts action not implemented in annotationActions.",
        );
      }
    } else {
      // 'SNOOZE' mode
      annotationActions.openSnoozeDialog(selectedAlerts);
    }
  };

  const snoozeButtonText =
    snoozeButtonMode === "UNSNOOZE" ? "Unsnooze" : "Snooze";

  const isSnoozeButtonDisabled = useMemo(() => {
    if (selectionCount === 0) return true;
    if (
      snoozeButtonMode === "UNSNOOZE" &&
      !annotationActions.clearSnoozeForAlerts
    ) {
      return true;
    }
    return false;
  }, [
    selectionCount,
    snoozeButtonMode,
    annotationActions.clearSnoozeForAlerts,
  ]);

  const canLinkBug = selectionCount > 0;
  const handleLinkBugBulk = () =>
    annotationActions.openLinkBugDialog?.(selectedAlerts);

  const canGroup = selectionCount > 0;
  const handleGroupBulk = () =>
    annotationActions.openGroupDialog?.(selectedAlerts);

  const canUngroup = selectionCount > 0;
  const handleUngroupBulk = () =>
    annotationActions.openUngroupDialog?.(selectedAlerts);

  return {
    canLinkBug,
    canGroup,
    canUngroup,
    handleLinkBugBulk,
    handleGroupBulk,
    handleUngroupBulk,
    isActionLoading,
    snoozeButtonText,
    handleSnoozeOrUnsnoozeBulk,
    isSnoozeButtonDisabled: isSnoozeButtonDisabled || isActionLoading,
  };
};
