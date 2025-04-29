// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { useState, useCallback } from "react";
import { useMutation, useQueryClient } from "react-query";
import {
  AlertJson,
  AnnotationJson,
  TreeJson,
  AnnotationsData,
} from "../server_json";
import { generateUUID, getAnnotationInternal } from "../utils/alert_utils";

// --- Helper functions for global XSRF token ---
const getGlobalXsrfToken = (): string | undefined => {
  if (typeof window !== "undefined") {
    return (window as any).xsrfToken;
  }
  return undefined;
};

const setGlobalXsrfToken = (token: string): void => {
  if (typeof window !== "undefined") {
    (window as any).xsrfToken = token;
  }
};

const DEFAULT_SNOOZE_MINUTES = 60;

// --- API Call for SINGLE annotation change ---
const postAnnotationChange = async ({
  treeName,
  alertKey,
  type,
  change,
}: {
  treeName: string;
  alertKey: string;
  type: "add" | "remove";
  change: any;
}): Promise<AnnotationJson> => {
  const endpointUrl = `/api/v1/annotations/${encodeURIComponent(treeName)}/${type}`;
  const dataPayload = { key: alertKey, ...change };

  const makeRequest = async (token: string | undefined): Promise<Response> => {
    const requestBody = JSON.stringify({
      xsrf_token: token,
      data: dataPayload,
    });
    const options: RequestInit = {
      method: "POST",
      credentials: "include",
      headers: { "Content-Type": "text/plain;charset=UTF-8" },
      body: requestBody,
    };
    return window.fetch(endpointUrl, options);
  };

  try {
    let currentToken = getGlobalXsrfToken();
    if (currentToken === undefined) {
      console.warn(
        "Global XSRF token not found when posting annotation. Attempting to fetch it now...",
      );
      try {
        const initialTokenResponse = await window.fetch("/api/v1/xsrf_token", {
          credentials: "include",
        });
        if (initialTokenResponse.ok) {
          const tokenJson = await initialTokenResponse.json();
          if (tokenJson && tokenJson.token) {
            setGlobalXsrfToken(tokenJson.token);
            currentToken = tokenJson.token;
            console.log(
              "XSRF token fetched and set globally during annotation POST.",
            );
          } else {
            console.error(
              "Initial XSRF token format invalid from /api/v1/xsrf_token",
            );
          }
        } else {
          console.error(
            `Failed to fetch initial XSRF token: ${initialTokenResponse.status}`,
          );
        }
      } catch (initError) {
        console.error(
          "Error fetching initial XSRF token during annotation POST:",
          initError,
        );
      }
    }
    let response = await makeRequest(currentToken);
    if (!response.ok) {
      if (response.status === 403) {
        const errorText = await response.text();
        if (
          errorText.includes("token expired") ||
          errorText.toLowerCase().includes("invalid xsrf token")
        ) {
          console.warn(
            "XSRF token expired or invalid, attempting to refresh...",
          );
          const tokenRefreshResponse = await window.fetch(
            "/api/v1/xsrf_token",
            { credentials: "include" },
          );
          if (!tokenRefreshResponse.ok) {
            const refreshErrorText = await tokenRefreshResponse.text();
            throw new Error(
              `Failed to refresh XSRF token: ${tokenRefreshResponse.status} ${refreshErrorText}`,
            );
          }
          const tokenJson = await tokenRefreshResponse.json();
          const newToken = tokenJson?.token;
          if (!newToken) {
            throw new Error("New XSRF token not found in refresh response.");
          }
          setGlobalXsrfToken(newToken);
          console.log("XSRF token refreshed. Retrying original request...");
          response = await makeRequest(newToken);
        } else {
          throw new Error(
            `HTTP error ${response.status} (Forbidden) posting annotation: ${errorText}`,
          );
        }
      }
      if (!response.ok) {
        const errorTextAfterAttempt = await response.text();
        let errorMessage = errorTextAfterAttempt;
        try {
          const errorJson = JSON.parse(errorTextAfterAttempt);
          errorMessage =
            errorJson.error || errorJson.message || errorTextAfterAttempt;
        } catch (e) {
          /* ignore */
        }
        throw new Error(
          `HTTP error ${response.status} posting annotation: ${errorMessage}`,
        );
      }
    }
    const responseText = await response.text();
    try {
      return JSON.parse(responseText);
    } catch (e) {
      console.warn(
        "Annotation change successful but response was not valid JSON:",
        responseText,
      );
      return {} as AnnotationJson;
    }
  } catch (error) {
    console.error("Error in postAnnotationChange logic:", error);
    if (error instanceof Error) {
      if (
        error.message.startsWith("HTTP error") ||
        error.message.includes("XSRF token") ||
        error.message.includes("Failed to refresh XSRF token")
      ) {
        throw error;
      }
      throw new Error(
        `Failed to post annotation due to an unexpected error: ${error.message}`,
      );
    }
    throw new Error("An unknown error occurred while posting annotation.");
  }
};

// --- Hook Props ---
interface UseAlertAnnotationsProps {
  tree: TreeJson | null;
  annotationsMap: AnnotationsData | null | undefined;
  onActionStart?: () => void;
  onActionSuccess?: (message: string) => void;
  onActionError?: (error: Error) => void;
  onBulkActionComplete?: () => void;
}

// --- Payload type for direct changes ---
interface DirectAnnotationChangePayload {
  alertKey: string;
  type: "add" | "remove";
  change: any;
}

// --- Hook Return Type ---
export interface AlertAnnotationActions {
  isLinkBugDialogOpen: boolean;
  linkBugDialogAlerts: AlertJson[];
  linkBugDialogBugId: string;
  linkBugDialogAutosnooze: boolean;
  linkBugDialogSnoozeMinutes: number;
  openLinkBugDialog: (alerts: AlertJson[]) => void;
  closeLinkBugDialog: () => void;
  setLinkBugDialogBugId: (id: string) => void;
  setLinkBugDialogAutosnooze: (snooze: boolean) => void;
  setLinkBugDialogSnoozeMinutes: (minutes: number) => void;
  submitLinkBug: () => Promise<void>;

  isSnoozeDialogOpen: boolean;
  snoozeDialogAlerts: AlertJson[];
  snoozeDialogSnoozeMinutes: number;
  openSnoozeDialog: (alerts: AlertJson[]) => void;
  closeSnoozeDialog: () => void;
  setSnoozeDialogSnoozeMinutes: (minutes: number) => void;
  submitSnooze: () => Promise<void>;

  isGroupDialogOpen: boolean;
  groupDialogAlerts: AlertJson[];
  groupDialogGroupName: string;
  groupDialogMergeBugs: boolean;
  openGroupDialog: (alerts: AlertJson[]) => void;
  closeGroupDialog: () => void;
  setGroupDialogGroupName: (name: string) => void;
  setGroupDialogMergeBugs: (merge: boolean) => void;
  submitGroup: () => Promise<void>;

  isUngroupDialogOpen: boolean;
  ungroupDialogAlerts: AlertJson[];
  openUngroupDialog: (alerts: AlertJson[]) => void;
  closeUngroupDialog: () => void;
  submitUngroup: () => Promise<void>;

  isCommentDialogOpen: boolean;
  commentDialogAlerts: AlertJson[];
  commentDialogText: string;
  openCommentDialog: (alerts: AlertJson[]) => void;
  closeCommentDialog: () => void;
  setCommentDialogText: (text: string) => void;
  submitComment: () => Promise<void>;

  isDeleteCommentConfirmOpen: boolean;
  openDeleteCommentConfirmDialog: (
    alertKey: string,
    commentIndex: number,
  ) => void;
  closeDeleteCommentConfirmDialog: () => void;
  submitDeleteComment: () => Promise<void>;

  submitDirectAnnotationChange: (
    payload: DirectAnnotationChangePayload,
  ) => Promise<void>;
  isLoading: boolean;
  error: Error | null;

  clearSnoozeForAlerts: (alertKeys: string[]) => Promise<void>;
}

// --- Hook Implementation ---
export const useAlertAnnotations = ({
  tree,
  annotationsMap,
  onActionStart,
  onActionSuccess,
  onActionError,
  onBulkActionComplete,
}: UseAlertAnnotationsProps): AlertAnnotationActions => {
  const queryClient = useQueryClient();
  const treeName = tree?.name;
  const defaultProject = tree?.default_monorail_project_name || "chromium";

  const [linkBugDialogState, setLinkBugDialogState] = useState<{
    open: boolean;
    alerts: AlertJson[];
    bugId: string;
    autosnooze: boolean;
    snoozeMinutes: number;
  }>({
    open: false,
    alerts: [],
    bugId: "",
    autosnooze: true,
    snoozeMinutes: DEFAULT_SNOOZE_MINUTES,
  });
  const [snoozeDialogState, setSnoozeDialogState] = useState<{
    open: boolean;
    alerts: AlertJson[];
    snoozeMinutes: number;
  }>({ open: false, alerts: [], snoozeMinutes: DEFAULT_SNOOZE_MINUTES });
  const [groupDialogState, setGroupDialogState] = useState<{
    open: boolean;
    alerts: AlertJson[];
    groupName: string;
    mergeBugs: boolean;
  }>({ open: false, alerts: [], groupName: "", mergeBugs: true });
  const [ungroupDialogState, setUngroupDialogState] = useState<{
    open: boolean;
    alerts: AlertJson[];
  }>({ open: false, alerts: [] });
  const [commentDialogState, setCommentDialogState] = useState<{
    open: boolean;
    alerts: AlertJson[];
    commentText: string;
  }>({ open: false, alerts: [], commentText: "" });
  const [deleteCommentConfirmState, setDeleteCommentConfirmState] = useState<{
    open: boolean;
    alertKey: string | null;
    commentIndex: number | null;
  }>({ open: false, alertKey: null, commentIndex: null });

  const singleAnnotateMutation = useMutation(postAnnotationChange, {
    onMutate: () => {
      onActionStart?.();
    },
    onSuccess: (_data, variables) => {
      const target =
        variables.alertKey.length > 20
          ? `${variables.alertKey.substring(0, 20)}...`
          : variables.alertKey;
      let actionTypeMessage = `Annotation change (${variables.type})`;

      if (
        variables.type === "remove" &&
        variables.change.comments !== undefined &&
        Array.isArray(variables.change.comments)
      ) {
        actionTypeMessage = "Comment deletion";
      } else if (
        variables.type === "add" &&
        variables.change.comments !== undefined &&
        Array.isArray(variables.change.comments) &&
        typeof variables.change.comments[0] === "string"
      ) {
        actionTypeMessage = "Comment addition";
      } else if (
        variables.type === "remove" &&
        variables.change.snoozeTime === true
      ) {
        actionTypeMessage = "Unsnooze";
      } else if (
        variables.type === "add" &&
        variables.change.snoozeTime !== undefined
      ) {
        actionTypeMessage = "Snooze";
      }
      onActionSuccess?.(`${actionTypeMessage} successful for ${target}!`);
      queryClient.invalidateQueries(["annotations", treeName]);
      queryClient.invalidateQueries(["alerts", treeName]);
    },
    onError: (error: Error, variables) => {
      const target =
        variables.alertKey.length > 20
          ? `${variables.alertKey.substring(0, 20)}...`
          : variables.alertKey;
      onActionError?.(
        new Error(`Action on ${target} failed: ${error.message}`),
      );
    },
  });

  const submitDirectAnnotationChange = useCallback(
    async (payload: DirectAnnotationChangePayload) => {
      if (!treeName) {
        onActionError?.(
          new Error("Cannot submit direct change: tree information missing."),
        );
        return;
      }
      if (!payload.alertKey) {
        onActionError?.(
          new Error("Cannot submit direct change: alert key missing."),
        );
        return;
      }
      try {
        await singleAnnotateMutation.mutateAsync({
          treeName: treeName,
          ...payload,
        });
      } catch (e) {
        if (e instanceof Error && onActionError) {
          onActionError(e);
        } else if (onActionError) {
          onActionError(
            new Error(
              "An unknown error occurred during direct annotation change.",
            ),
          );
        }
      }
    },
    [treeName, singleAnnotateMutation, onActionError],
  );

  const openLinkBugDialog = useCallback((alerts: AlertJson[]) => {
    if (!alerts || alerts.length === 0) return;
    setLinkBugDialogState({
      open: true,
      alerts,
      bugId: "",
      autosnooze: true,
      snoozeMinutes: DEFAULT_SNOOZE_MINUTES,
    });
  }, []);
  const closeLinkBugDialog = useCallback(
    () => setLinkBugDialogState((prev) => ({ ...prev, open: false })),
    [],
  );
  const setLinkBugDialogBugId = useCallback(
    (id: string) => setLinkBugDialogState((prev) => ({ ...prev, bugId: id })),
    [],
  );
  const setLinkBugDialogAutosnooze = useCallback(
    (snooze: boolean) =>
      setLinkBugDialogState((prev) => ({ ...prev, autosnooze: snooze })),
    [],
  );
  const setLinkBugDialogSnoozeMinutes = useCallback(
    (minutes: number) =>
      setLinkBugDialogState((prev) => ({
        ...prev,
        snoozeMinutes: Math.max(0, minutes) || 0,
      })),
    [],
  );
  const submitLinkBug = useCallback(async () => {
    if (
      !treeName ||
      linkBugDialogState.alerts.length === 0 ||
      !linkBugDialogState.bugId
    ) {
      onActionError?.(
        new Error("Missing tree, alerts, or bug ID for linking bug."),
      );
      return;
    }
    const bugNum = linkBugDialogState.bugId.trim();
    if (!/^\d+$/.test(bugNum)) {
      onActionError?.(new Error("Invalid Bug ID. Please enter digits only."));
      return;
    }
    const change: any = { bugs: [{ id: bugNum, projectId: defaultProject }] };
    if (linkBugDialogState.autosnooze) {
      const snoozeTime =
        Date.now() + linkBugDialogState.snoozeMinutes * 60 * 1000;
      change.snoozeTime = Math.floor(snoozeTime / 1000);
    }
    try {
      await Promise.all(
        linkBugDialogState.alerts.map((alert) =>
          singleAnnotateMutation.mutateAsync({
            treeName,
            alertKey: alert.key,
            type: "add",
            change,
          }),
        ),
      );
      closeLinkBugDialog();
      onBulkActionComplete?.();
    } catch (e) {
      /* Errors handled by mutation's onError */
    }
  }, [
    treeName,
    linkBugDialogState,
    defaultProject,
    singleAnnotateMutation,
    closeLinkBugDialog,
    onActionError,
    onBulkActionComplete,
  ]);

  const openSnoozeDialog = useCallback((alerts: AlertJson[]) => {
    if (!alerts || alerts.length === 0) return;
    setSnoozeDialogState({
      open: true,
      alerts,
      snoozeMinutes: DEFAULT_SNOOZE_MINUTES,
    });
  }, []);
  const closeSnoozeDialog = useCallback(
    () => setSnoozeDialogState((prev) => ({ ...prev, open: false })),
    [],
  );
  const setSnoozeDialogSnoozeMinutes = useCallback(
    (minutes: number) =>
      setSnoozeDialogState((prev) => ({
        ...prev,
        snoozeMinutes: Math.max(0, minutes) || 0,
      })),
    [],
  );
  const submitSnooze = useCallback(async () => {
    if (!treeName || snoozeDialogState.alerts.length === 0) {
      onActionError?.(new Error("Missing tree or alerts for snoozing."));
      return;
    }
    const snoozeTime = Date.now() + snoozeDialogState.snoozeMinutes * 60 * 1000;
    const change = { snoozeTime: Math.floor(snoozeTime / 1000) };
    try {
      await Promise.all(
        snoozeDialogState.alerts.map((alert) =>
          singleAnnotateMutation.mutateAsync({
            treeName,
            alertKey: alert.key,
            type: "add",
            change,
          }),
        ),
      );
      closeSnoozeDialog();
      onBulkActionComplete?.();
    } catch (e) {
      /* Errors handled by mutation's onError */
    }
  }, [
    treeName,
    snoozeDialogState,
    singleAnnotateMutation,
    closeSnoozeDialog,
    onActionError,
    onBulkActionComplete,
  ]);

  const openGroupDialog = useCallback((alerts: AlertJson[]) => {
    if (!alerts || alerts.length === 0) return;
    let initialName = "";
    const groupsSelected = alerts.filter((a) => a.grouped);
    if (groupsSelected.length === 1 && groupsSelected[0].title) {
      initialName = groupsSelected[0].title;
    }
    setGroupDialogState({
      open: true,
      alerts,
      groupName: initialName,
      mergeBugs: true,
    });
  }, []);
  const closeGroupDialog = useCallback(
    () => setGroupDialogState((prev) => ({ ...prev, open: false })),
    [],
  );
  const setGroupDialogGroupName = useCallback(
    (name: string) =>
      setGroupDialogState((prev) => ({ ...prev, groupName: name })),
    [],
  );
  const setGroupDialogMergeBugs = useCallback(
    (merge: boolean) =>
      setGroupDialogState((prev) => ({ ...prev, mergeBugs: merge })),
    [],
  );
  const submitGroup = useCallback(async () => {
    if (!treeName || groupDialogState.alerts.length === 0) {
      onActionError?.(new Error("No alerts selected for grouping."));
      return;
    }
    if (!groupDialogState.groupName.trim()) {
      onActionError?.(new Error("Group name cannot be empty."));
      return;
    }
    const groupNameVal = groupDialogState.groupName.trim();
    const alertsToGroup = groupDialogState.alerts;
    const shouldMergeBugs = groupDialogState.mergeBugs;
    const existingGroups = alertsToGroup.filter((a) => a.grouped);
    const groupID =
      existingGroups.length === 1 && existingGroups[0].key
        ? existingGroups[0].key
        : generateUUID();
    const ungroupedAlerts = alertsToGroup.filter((a) => !a.grouped);
    const subAlertsFromOtherGroups = existingGroups
      .filter((g) => g.key !== groupID)
      .flatMap((g) => g.alerts ?? []);
    const allSubAlertsToGroup = [
      ...ungroupedAlerts,
      ...subAlertsFromOtherGroups,
    ];
    const subAlertChanges = allSubAlertsToGroup.map((alert) => ({
      treeName: treeName,
      alertKey: alert.key,
      type: "add" as "add",
      change: { group_id: groupID },
    }));
    const groupAnnotationChange: any = { group_id: groupNameVal };
    if (shouldMergeBugs) {
      const allBugs = alertsToGroup
        .map(
          (alert) => getAnnotationInternal(annotationsMap, alert)?.bugs ?? [],
        )
        .flat()
        .filter(
          (bug, index, self) =>
            index ===
            self.findIndex(
              (b) => b.id === bug.id && b.projectId === bug.projectId,
            ),
        )
        .map((bug) => ({ id: bug.id.toString(), projectId: bug.projectId }));
      if (allBugs.length > 0) groupAnnotationChange.bugs = allBugs;
    }
    const groupMetaChange = {
      treeName: treeName,
      alertKey: groupID,
      type: "add" as "add",
      change: groupAnnotationChange,
    };
    try {
      const mutationsToRun = [];
      if (subAlertChanges.length > 0) {
        mutationsToRun.push(
          ...subAlertChanges.map((chg) =>
            singleAnnotateMutation.mutateAsync(chg),
          ),
        );
      }
      mutationsToRun.push(singleAnnotateMutation.mutateAsync(groupMetaChange));
      await Promise.all(mutationsToRun);
      closeGroupDialog();
      onBulkActionComplete?.();
    } catch (e) {
      /* Errors handled by mutation's onError */
    }
  }, [
    treeName,
    groupDialogState,
    annotationsMap,
    singleAnnotateMutation,
    closeGroupDialog,
    onActionError,
    onBulkActionComplete,
  ]);

  const openUngroupDialog = useCallback(
    (alerts: AlertJson[]) => {
      if (!alerts || alerts.length === 0) return;
      const groupsToUngroup = alerts.filter((a) => a.grouped);
      if (groupsToUngroup.length === 0) {
        onActionError?.(new Error("No groups selected to ungroup."));
        return;
      }
      setUngroupDialogState({ open: true, alerts: groupsToUngroup });
    },
    [onActionError],
  );
  const closeUngroupDialog = useCallback(
    () => setUngroupDialogState((prev) => ({ ...prev, open: false })),
    [],
  );
  const submitUngroup = useCallback(async () => {
    if (!treeName || ungroupDialogState.alerts.length === 0) {
      onActionError?.(new Error("Missing tree or alerts for ungrouping."));
      return;
    }
    const subAlertKeysToUngroup: string[] = [];
    ungroupDialogState.alerts.forEach((groupAlert) => {
      if (groupAlert.grouped && groupAlert.alerts) {
        groupAlert.alerts.forEach((subAlert) => {
          if (subAlert.key && !subAlertKeysToUngroup.includes(subAlert.key)) {
            subAlertKeysToUngroup.push(subAlert.key);
          }
        });
      }
    });
    if (subAlertKeysToUngroup.length === 0) {
      onActionError?.(
        new Error("No sub-alerts found within selected groups to ungroup."),
      );
      closeUngroupDialog();
      return;
    }
    const change = { group_id: true };
    try {
      await Promise.all(
        subAlertKeysToUngroup.map((key) =>
          singleAnnotateMutation.mutateAsync({
            treeName,
            alertKey: key,
            type: "remove",
            change,
          }),
        ),
      );
      closeUngroupDialog();
      onBulkActionComplete?.();
    } catch (e) {
      /* Errors handled by mutation's onError */
    }
  }, [
    treeName,
    ungroupDialogState,
    singleAnnotateMutation,
    closeUngroupDialog,
    onActionError,
    onBulkActionComplete,
  ]);

  const openCommentDialog = useCallback((alerts: AlertJson[]) => {
    if (!alerts || alerts.length === 0) return;
    setCommentDialogState({ open: true, alerts, commentText: "" });
  }, []);
  const closeCommentDialog = useCallback(() => {
    setCommentDialogState((prev) => ({
      ...prev,
      open: false,
      alerts: [],
      commentText: "",
    }));
  }, []);
  const setCommentDialogText = useCallback((text: string) => {
    setCommentDialogState((prev) => ({ ...prev, commentText: text }));
  }, []);
  const submitComment = useCallback(async () => {
    if (!treeName || commentDialogState.alerts.length === 0) {
      onActionError?.(new Error("No alerts selected to comment on."));
      return;
    }
    if (!commentDialogState.commentText.trim()) {
      onActionError?.(new Error("Comment cannot be empty."));
      return;
    }
    const commentText = commentDialogState.commentText.trim();
    const change = { comments: [commentText] };
    try {
      await Promise.all(
        commentDialogState.alerts.map((alert) =>
          singleAnnotateMutation.mutateAsync({
            treeName,
            alertKey: alert.key,
            type: "add",
            change,
          }),
        ),
      );
      closeCommentDialog();
      onBulkActionComplete?.();
    } catch (e) {
      /* Errors handled by mutation's onError */
    }
  }, [
    treeName,
    commentDialogState,
    singleAnnotateMutation,
    closeCommentDialog,
    onActionError,
    onBulkActionComplete,
  ]);

  const openDeleteCommentConfirmDialog = useCallback(
    (alertKey: string, commentIndex: number) => {
      setDeleteCommentConfirmState({ open: true, alertKey, commentIndex });
    },
    [],
  );
  const closeDeleteCommentConfirmDialog = useCallback(() => {
    setDeleteCommentConfirmState({
      open: false,
      alertKey: null,
      commentIndex: null,
    });
  }, []);
  const submitDeleteComment = useCallback(async () => {
    if (
      !treeName ||
      deleteCommentConfirmState.alertKey === null ||
      deleteCommentConfirmState.commentIndex === null
    ) {
      onActionError?.(
        new Error(
          "Cannot delete comment: Missing required information for deletion.",
        ),
      );
      return;
    }
    const changePayload = {
      comments: [deleteCommentConfirmState.commentIndex],
    };
    try {
      await singleAnnotateMutation.mutateAsync({
        treeName: treeName,
        alertKey: deleteCommentConfirmState.alertKey,
        type: "remove",
        change: changePayload,
      });
      closeDeleteCommentConfirmDialog();
    } catch (e) {
      /* Errors handled by mutation's onError */
    }
  }, [
    treeName,
    deleteCommentConfirmState,
    singleAnnotateMutation,
    onActionError,
    closeDeleteCommentConfirmDialog,
  ]);

  // --------- IMPLEMENTATION for clearSnoozeForAlerts (Looping) ---------
  const clearSnoozeForAlerts = useCallback(
    async (alertKeys: string[]) => {
      if (!treeName) {
        onActionError?.(
          new Error("Cannot unsnooze: tree information missing."),
        );
        return;
      }
      if (!alertKeys || alertKeys.length === 0) {
        onActionError?.(new Error("No alert keys provided for unsnoozing."));
        return;
      }

      onActionStart?.(); // Signal start of the overall bulk operation
      try {
        // Make one API call per alert key using the existing singleAnnotateMutation
        await Promise.all(
          alertKeys.map((key) =>
            singleAnnotateMutation.mutateAsync({
              treeName,
              alertKey: key,
              type: "remove",
              change: { snoozeTime: true }, // This exact payload signals unsnooze for one alert
            }),
          ),
        );
        // If all promises resolve, the batch of mutations was successfully initiated.
        // Individual success/error is handled by singleAnnotateMutation's callbacks.
        onActionSuccess?.(
          `Bulk unsnooze initiated for ${alertKeys.length} alerts.`,
        );
        onBulkActionComplete?.(); // Call this after all individual calls have been made
      } catch (e) {
        // This catch block is for errors from Promise.all (e.g., if one of the mutateAsync calls rejects immediately)
        // although react-query's useMutation usually handles individual errors in its onError callback.
        const errMessage =
          e instanceof Error
            ? e.message
            : "An unknown error occurred during bulk unsnooze.";
        onActionError?.(
          new Error(
            `One or more unsnooze operations in the batch failed: ${errMessage}`,
          ),
        );
        onBulkActionComplete?.(); // Still call to allow UI to reset state
      }
      // isLoading state will be managed by singleAnnotateMutation.isLoading,
      // which will be true if any of the queued mutations are running.
    },
    [
      treeName,
      singleAnnotateMutation,
      onActionStart,
      onActionSuccess,
      onActionError,
      onBulkActionComplete,
    ],
  );
  // -----------------------------------------------------------

  return {
    isLinkBugDialogOpen: linkBugDialogState.open,
    linkBugDialogAlerts: linkBugDialogState.alerts,
    linkBugDialogBugId: linkBugDialogState.bugId,
    linkBugDialogAutosnooze: linkBugDialogState.autosnooze,
    linkBugDialogSnoozeMinutes: linkBugDialogState.snoozeMinutes,
    openLinkBugDialog,
    closeLinkBugDialog,
    setLinkBugDialogBugId,
    setLinkBugDialogAutosnooze,
    setLinkBugDialogSnoozeMinutes,
    submitLinkBug,

    isSnoozeDialogOpen: snoozeDialogState.open,
    snoozeDialogAlerts: snoozeDialogState.alerts,
    snoozeDialogSnoozeMinutes: snoozeDialogState.snoozeMinutes,
    openSnoozeDialog,
    closeSnoozeDialog,
    setSnoozeDialogSnoozeMinutes,
    submitSnooze,

    isGroupDialogOpen: groupDialogState.open,
    groupDialogAlerts: groupDialogState.alerts,
    groupDialogGroupName: groupDialogState.groupName,
    groupDialogMergeBugs: groupDialogState.mergeBugs,
    openGroupDialog,
    closeGroupDialog,
    setGroupDialogGroupName,
    setGroupDialogMergeBugs,
    submitGroup,

    isUngroupDialogOpen: ungroupDialogState.open,
    ungroupDialogAlerts: ungroupDialogState.alerts,
    openUngroupDialog,
    closeUngroupDialog,
    submitUngroup,

    isCommentDialogOpen: commentDialogState.open,
    commentDialogAlerts: commentDialogState.alerts,
    commentDialogText: commentDialogState.commentText,
    openCommentDialog,
    closeCommentDialog,
    setCommentDialogText,
    submitComment,

    isDeleteCommentConfirmOpen: deleteCommentConfirmState.open,
    openDeleteCommentConfirmDialog,
    closeDeleteCommentConfirmDialog,
    submitDeleteComment,

    submitDirectAnnotationChange,
    isLoading: singleAnnotateMutation.isLoading, // All actions use this mutation instance
    error: singleAnnotateMutation.error, // All actions use this mutation instance

    clearSnoozeForAlerts,
  };
};
