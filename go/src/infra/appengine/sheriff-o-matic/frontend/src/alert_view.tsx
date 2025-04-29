// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React, { useState, useMemo, useCallback, useEffect } from "react";
import { useQuery, useQueryClient } from "react-query";
import {
  Box,
  Typography,
  Link,
  Button,
  CircularProgress,
  Snackbar,
  Alert,
  Paper,
  Checkbox,
  TextField,
} from "@mui/material";

// Import Child Components & Types
import { AlertCategory } from "./alert_category";
import { AlertItem } from "./alert_item";
import {
  TreeJson,
  AlertJson,
  AnnotationJson,
  AnnotationsData,
} from "./server_json";

// Import Hooks and Components
import {
  useAlertAnnotations,
  AlertAnnotationActions,
} from "./hooks/use_alert_annotations";
import { LinkBugDialog } from "./components/dialogs/link_bug_dialog";
import { SnoozeDialog } from "./components/dialogs/snooze_dialog";
import { GroupDialog } from "./components/dialogs/group_dialog";
import { UngroupDialog } from "./components/dialogs/ungroup_dialog";
import { BulkActionBar } from "./components/bulk_action_bar";
import { CommentDialog } from "./components/dialogs/comment_dialog";

// Import Utils
import {
  getAnnotationInternal,
  calculateDuration,
  computeProcessedAlerts,
  filterAlertsByPattern,
  computeCategories,
  getCategoryTitle,
  filterAlertsByCategory,
} from "./utils/alert_utils";
import { DateTime } from "luxon";

const BugQueueComponent = (props: {
  bugQueueLabel?: string;
  hotlistId?: string;
  treeDisplayName?: string;
}) => {
  const bugLink = props.hotlistId
    ? `https://bugs.chromium.org/p/chromium/issues/list?q=hotlistid%3D${props.hotlistId}&can=2`
    : null;

  const queueName =
    props.bugQueueLabel ||
    (props.hotlistId ? `Hotlist ${props.hotlistId}` : "N/A");

  return (
    <Paper elevation={0} sx={{ p: 1, mt: 2, border: "1px solid #eee" }}>
      <Typography variant="h6" gutterBottom sx={{ fontSize: "1rem" }}>
        {" "}
        Bug Queue: {queueName}
        {bugLink && (
          <Link
            href={bugLink}
            target="_blank"
            rel="noopener noreferrer"
            sx={{ ml: 1, fontSize: "0.9em" }}
          >
            (View Bugs)
          </Link>
        )}
      </Typography>
    </Paper>
  );
};

// Examine view is no longer accessible, so this component is somewhat incomplete.
// Leaving in place as there is a remote possibility of links from old bugs pointing to this view.
const ExamineComponent = ({ alert }: { alert: AlertJson | null }) => (
  <Paper
    elevation={1}
    sx={{ p: 2, mt: 2, border: "1px solid #ddd", backgroundColor: "#fafafa" }}
  >
    <Typography variant="h6" gutterBottom sx={{ fontSize: "1.125rem" }}>
      Examine Details: {alert?.key ? decodeURIComponent(alert.key) : "N/A"}
    </Typography>
    {alert ? (
      <Box>
        <Typography variant="body1" gutterBottom>
          <strong>Title:</strong> {alert.title}
        </Typography>
        {alert.body && (
          <Typography variant="body2" sx={{ my: 1, whiteSpace: "pre-wrap" }}>
            <strong>Body:</strong> {alert.body}
          </Typography>
        )}
        <Typography variant="body2">
          <strong>Type:</strong> {alert.type}
        </Typography>
        <Typography variant="body2">
          <strong>Severity:</strong> {alert.severity}
        </Typography>
        <Typography variant="body2">
          <strong>Start Time:</strong>{" "}
          {alert.start_time
            ? DateTime.fromSeconds(alert.start_time).toFormat(
                "MMMM d, উৎকৃষ্ট h:mm a",
              )
            : "N/A"}
        </Typography>
        {alert.extension?.is_finished && alert.time && (
          <Typography variant="body2">
            <strong>End Time:</strong>{" "}
            {DateTime.fromSeconds(alert.time).toFormat(
              "MMMM d, উৎকৃষ্ট h:mm a",
            )}
          </Typography>
        )}
        <Typography variant="body2">
          <strong>Duration:</strong> {calculateDuration(alert)}
        </Typography>

        {alert.extension && (
          <Box mt={2} pl={2} borderLeft="3px solid #eee">
            <Typography
              variant="subtitle1"
              gutterBottom
              sx={{ fontWeight: 500 }}
            >
              Extension Details:
            </Typography>
            {alert.extension.builders && (
              <Typography variant="body2">
                Builders Involved: {alert.extension.builders.length}
              </Typography>
            )}
            {alert.extension.reason?.step && (
              <Typography variant="body2">
                Failing Step: {alert.extension.reason.step}
              </Typography>
            )}
            <Box
              sx={{
                p: 1,
                border: "1px dashed #ccc",
                mt: 1,
                textAlign: "center",
                color: "text.secondary",
              }}
            >
              Placeholder for Detailed Analysis (Culprits, Logs, Steps, etc.)
            </Box>
          </Box>
        )}
      </Box>
    ) : (
      <Typography variant="body2" color="text.secondary">
        No alert selected or details unavailable.
      </Typography>
    )}
  </Paper>
);

export interface AlertViewProps {
  tree: TreeJson;
  examinedAlertKey?: string | null; // From routing/URL
  user?: string; // Current user (if needed for permissions/display)
}

// --- Types ---
type CheckedAlertKeysMap = Record<string, boolean>;
interface AlertApiResponse {
  alerts?: AlertJson[]; // Unresolved
  resolved?: AlertJson[]; // Resolved
  timestamp?: number;
}
type AnnotationsApiResponse = AnnotationJson[];
// For mutation feedback
export type SnackbarStateType = {
  open: boolean;
  message: string;
  severity: "success" | "error" | "info" | "warning";
};

// --- Constants ---
const REFRESH_INTERVAL_MS = 60 * 1000; // 1 minute

// --- API Fetching Functions ---
const fetchAlertsForStream = async (
  streamName: string,
): Promise<AlertApiResponse> => {
  const response = await fetch(
    `/api/v1/unresolved/${encodeURIComponent(streamName)}`,
    { credentials: "include" },
  );
  if (!response.ok) {
    throw new Error(
      `HTTP error ${response.status} fetching alerts for ${streamName}: ${response.statusText}`,
    );
  }
  return response.json();
};

const fetchAnnotations = async (
  treeName: string | undefined,
): Promise<AnnotationsApiResponse> => {
  if (!treeName) throw new Error("Tree name is required for annotations");
  const response = await fetch(
    `/api/v1/annotations/${encodeURIComponent(treeName)}`,
    { credentials: "include" },
  );
  if (!response.ok) {
    throw new Error(
      `HTTP error ${response.status} fetching annotations for ${treeName}: ${response.statusText}`,
    );
  }
  return response.json();
};

// --- Query Data Types ---
interface CombinedAlertsResult {
  unresolved: AlertJson[];
  resolved: AlertJson[];
}
type AnnotationsQueryFnData = AnnotationJson[];
type AnnotationsQueryKey = ["annotations", string | undefined];

// --- React Component ---
export const AlertView: React.FC<AlertViewProps> = ({
  tree,
  examinedAlertKey,
}) => {
  // --- State ---
  const [filterPattern, setFilterPattern] = useState("");
  const [checkedAlertsMap, setCheckedAlertsMap] = useState<CheckedAlertKeysMap>(
    {},
  );
  const [snackbarState, setSnackbarState] = useState<SnackbarStateType>({
    open: false,
    message: "",
    severity: "info",
  });

  // --- Snackbar Handler ---
  const handleSnackbarClose = useCallback(
    (_event?: React.SyntheticEvent | Event, reason?: string) => {
      if (reason === "clickaway") {
        return;
      }
      setSnackbarState((prev) => ({ ...prev, open: false }));
    },
    [],
  );

  const showSnackbar = useCallback(
    (message: string, severity: SnackbarStateType["severity"]) => {
      setSnackbarState({ open: true, message, severity });
    },
    [],
  );

  // --- Data Fetching ---
  const alertStreams = useMemo(() => {
    if (!tree?.name) return [];
    return [tree.name];
  }, [tree]);

  const {
    data: alertsResponseMap,
    error: fetchAlertsError,
    isLoading: fetchingAlerts,
  } = useQuery<CombinedAlertsResult, Error>(
    ["alerts", alertStreams.join(",")],
    async () => {
      if (alertStreams.length === 0) return { unresolved: [], resolved: [] };
      const responses = await Promise.all(
        alertStreams.map((stream) => fetchAlertsForStream(stream)),
      );
      const combined: CombinedAlertsResult = { unresolved: [], resolved: [] };
      responses.forEach((resp) => {
        combined.unresolved.push(...(resp.alerts ?? []));
        combined.resolved.push(...(resp.resolved ?? []));
      });
      return combined;
    },
    {
      enabled: alertStreams.length > 0,
      refetchInterval: REFRESH_INTERVAL_MS,
    },
  );

  const {
    data: annotationsMap,
    error: fetchAnnotationsError,
    isLoading: fetchingAnnotations,
  } = useQuery<
    AnnotationsQueryFnData,
    Error,
    AnnotationsData,
    AnnotationsQueryKey
  >(["annotations", tree?.name], () => fetchAnnotations(tree?.name), {
    enabled: !!tree?.name,
    refetchInterval: REFRESH_INTERVAL_MS,
    select: (data: AnnotationsQueryFnData | undefined): AnnotationsData => {
      const map: AnnotationsData = {};
      data?.forEach((ann) => {
        if (ann.key) {
          try {
            const key = decodeURIComponent(ann.key);
            map[key] = ann;
          } catch (e) {
            console.error("Failed to decode annotation key:", ann.key, e);
          }
        }
      });
      return map;
    },
  });

  // --- Hooks for Actions ---
  const handleBulkActionComplete = useCallback(() => {
    setCheckedAlertsMap({});
  }, []);

  const annotationActions = useAlertAnnotations({
    tree,
    annotationsMap,
    onActionSuccess: (message) => showSnackbar(message, "success"),
    onActionError: (error) => showSnackbar(error.message, "error"),
    onBulkActionComplete: handleBulkActionComplete,
  });

  // --- Data Processing ---
  const allAlerts = useMemo(() => {
    return computeProcessedAlerts(
      alertsResponseMap?.unresolved,
      alertsResponseMap?.resolved,
      annotationsMap,
    );
  }, [alertsResponseMap, annotationsMap]);

  const filteredAlerts = useMemo(() => {
    return filterAlertsByPattern(allAlerts, filterPattern, annotationsMap);
  }, [allAlerts, filterPattern, annotationsMap]);

  const categories = useMemo(
    () => computeCategories(filteredAlerts),
    [filteredAlerts],
  );

  const examinedAlert = useMemo(() => {
    if (!examinedAlertKey) return null;
    const decodedKey = decodeURIComponent(examinedAlertKey);
    return allAlerts.find((alert) => alert.key === decodedKey) ?? null;
  }, [allAlerts, examinedAlertKey]);

  const currentView =
    examinedAlertKey && examinedAlert ? "examineAlert" : "alertListPage";

  const checkedAlertsList = useMemo(() => {
    return allAlerts.filter((alert) => !!checkedAlertsMap[alert.key]);
  }, [checkedAlertsMap, allAlerts]);

  const hideJulie = useMemo(() => {
    if (
      fetchingAlerts ||
      fetchingAnnotations ||
      fetchAlertsError ||
      fetchAnnotationsError ||
      !tree
    ) {
      return true;
    }
    return allAlerts.length > 0;
  }, [
    fetchingAlerts,
    fetchingAnnotations,
    fetchAlertsError,
    fetchAnnotationsError,
    tree,
    allAlerts.length,
  ]);

  // --- Handlers ---
  const handleFilterChange = useCallback(
    (event: React.ChangeEvent<HTMLInputElement>) => {
      setFilterPattern(event.target.value);
    },
    [],
  );

  const handleItemCheckedChanged = useCallback(
    (alertKey: string, isChecked: boolean) => {
      setCheckedAlertsMap((prevMap) => {
        const newMap = { ...prevMap };
        if (isChecked) {
          newMap[alertKey] = true;
        } else {
          delete newMap[alertKey];
        }
        return newMap;
      });
    },
    [],
  );

  const handleUncheckAll = useCallback(() => {
    setCheckedAlertsMap({});
  }, []);

  const handleSelectAllFiltered = useCallback(() => {
    const newMap: CheckedAlertKeysMap = {};
    filteredAlerts.forEach((alert) => {
      newMap[alert.key] = true;
    });
    setCheckedAlertsMap(newMap);
  }, [filteredAlerts, setCheckedAlertsMap]);

  // --- Rendering Logic ---

  const renderListView = () => (
    <Box id="alertListPage">
      {!(fetchAlertsError || fetchAnnotationsError) &&
        (allAlerts.length > 0 || fetchingAlerts || fetchingAnnotations) && (
          <BulkActionBar
            selectedAlerts={checkedAlertsList}
            annotationsMap={annotationsMap}
            annotationActions={annotationActions}
            onUncheckAll={handleUncheckAll}
            onSelectAll={handleSelectAllFiltered}
            filteredAlertsCount={filteredAlerts.length}
            filterPattern={filterPattern}
            onFilterChange={handleFilterChange}
            totalAlertsAvailable={allAlerts.length}
          />
        )}

      {filterPattern &&
        allAlerts.length > 0 &&
        !(
          fetchingAlerts ||
          fetchingAnnotations ||
          fetchAlertsError ||
          fetchAnnotationsError
        ) && (
          <Typography
            variant="body2"
            color="textSecondary"
            sx={{ mt: 0, mb: 2, px: { xs: 0, sm: 1 } }}
          >
            Showing {filteredAlerts.length} of {allAlerts.length} alerts
            matching filter.
            <Link
              component="button"
              onClick={() => setFilterPattern("")}
              sx={{ ml: 1 }}
            >
              Clear
            </Link>
          </Typography>
        )}

      <Box id="alertsListContent">
        {(fetchingAlerts || fetchingAnnotations) && !alertsResponseMap && (
          <Box sx={{ display: "flex", justifyContent: "center", my: 4 }}>
            <CircularProgress />
          </Box>
        )}
        {(fetchAlertsError || fetchAnnotationsError) && (
          <Alert severity="error" sx={{ mb: 2 }}>
            Error fetching data:
            {fetchAlertsError && ` [Alerts: ${fetchAlertsError.message}]`}
            {fetchAnnotationsError &&
              ` [Annotations: ${fetchAnnotationsError.message}]`}
          </Alert>
        )}

        {!(
          fetchingAlerts ||
          fetchingAnnotations ||
          fetchAlertsError ||
          fetchAnnotationsError
        ) &&
          !hideJulie && (
            <Box id="noAlerts" textAlign="center" sx={{ my: 4 }}>
              <Typography variant="h5" component="h2" gutterBottom>
                Nice! There are no alerts right now. :)
              </Typography>
              <img
                src="/images/jparent-jump.gif"
                alt="Julie Jumping"
                title="Julie Jumping"
                style={{ maxWidth: "200px", marginTop: "10px" }}
              />
            </Box>
          )}

        {!(
          fetchingAlerts ||
          fetchingAnnotations ||
          fetchAlertsError ||
          fetchAnnotationsError
        ) &&
          allAlerts.length > 0 && (
            <>
              {categories.map((cat) => {
                const categoryAlerts = filterAlertsByCategory(
                  filteredAlerts,
                  cat,
                );
                if (categoryAlerts.length === 0) return null;

                return (
                  <AlertCategory
                    key={cat}
                    alerts={categoryAlerts}
                    annotations={annotationsMap}
                    getAnnotation={getAnnotationInternal}
                    categoryTitle={getCategoryTitle(cat)}
                    treeName={tree?.name ?? ""}
                    tree={tree}
                    checkedAlertKeys={checkedAlertsMap}
                    onCheckedKeyChange={handleItemCheckedChanged}
                    annotationActions={annotationActions}
                    collapseByDefault={cat === 10000}
                    isInfraFailuresSection={cat === 3}
                    isResolvedSection={cat === 10000}
                  />
                );
              })}
              {filterPattern &&
                filteredAlerts.length === 0 &&
                categories.length > 0 && (
                  <Typography sx={{ my: 2, fontStyle: "italic" }}>
                    No alerts match the current filter.
                  </Typography>
                )}
            </>
          )}
      </Box>

      <BugQueueComponent
        bugQueueLabel={tree?.bug_queue_label}
        hotlistId={tree?.hotlist_id}
        treeDisplayName={tree?.display_name}
      />
    </Box>
  );

  const renderExamineView = () => (
    <Box id="examineAlertPage">
      <Button
        onClick={() => {
          const newUrl = window.location.pathname.replace(
            /\/examine\/[^/]+$/,
            "",
          );
          window.history.pushState({}, "", newUrl);
          // This simple history.back() might be sufficient if the URL change triggers re-render
          window.history.back();
        }}
        sx={{ mb: 2 }}
        size="small"
      >
        &larr; Back to List
      </Button>
      {examinedAlert && tree ? (
        <>
          <AlertItem
            alert={examinedAlert}
            annotation={getAnnotationInternal(annotationsMap, examinedAlert)}
            tree={tree}
            examining={true}
            checked={false}
            onCheckChange={() => {}}
            collapseByDefault={false}
            annotationActions={annotationActions}
          />
          <ExamineComponent alert={examinedAlert} />
        </>
      ) : (
        <Typography sx={{ my: 3 }}>
          {examinedAlertKey
            ? `Alert with key "${decodeURIComponent(examinedAlertKey)}" not found or still loading.`
            : "No alert selected for examination."}
        </Typography>
      )}
    </Box>
  );

  // --- Main Return ---
  return (
    <Box>
      {" "}
      {/* Consistent padding for the entire view */}
      {currentView === "alertListPage" ? renderListView() : renderExamineView()}
      <Snackbar
        open={snackbarState.open}
        autoHideDuration={6000}
        onClose={handleSnackbarClose}
        anchorOrigin={{ vertical: "bottom", horizontal: "center" }}
      >
        <Alert
          onClose={handleSnackbarClose}
          severity={snackbarState.severity}
          sx={{ width: "100%" }}
          variant="filled"
          elevation={6}
        >
          {snackbarState.message}
        </Alert>
      </Snackbar>
      <LinkBugDialog
        open={annotationActions.isLinkBugDialogOpen}
        alerts={annotationActions.linkBugDialogAlerts}
        bugId={annotationActions.linkBugDialogBugId}
        autosnooze={annotationActions.linkBugDialogAutosnooze}
        snoozeMinutes={annotationActions.linkBugDialogSnoozeMinutes}
        isLoading={annotationActions.isLoading}
        error={annotationActions.error}
        onClose={annotationActions.closeLinkBugDialog}
        onSubmit={annotationActions.submitLinkBug}
        setBugId={annotationActions.setLinkBugDialogBugId}
        setAutosnooze={annotationActions.setLinkBugDialogAutosnooze}
        setSnoozeMinutes={annotationActions.setLinkBugDialogSnoozeMinutes}
      />
      <SnoozeDialog
        open={annotationActions.isSnoozeDialogOpen}
        alerts={annotationActions.snoozeDialogAlerts}
        snoozeMinutes={annotationActions.snoozeDialogSnoozeMinutes}
        isLoading={annotationActions.isLoading}
        error={annotationActions.error}
        onClose={annotationActions.closeSnoozeDialog}
        onSubmit={annotationActions.submitSnooze}
        setSnoozeMinutes={annotationActions.setSnoozeDialogSnoozeMinutes}
      />
      <GroupDialog
        open={annotationActions.isGroupDialogOpen}
        alerts={annotationActions.groupDialogAlerts}
        groupName={annotationActions.groupDialogGroupName}
        mergeBugs={annotationActions.groupDialogMergeBugs}
        isLoading={annotationActions.isLoading}
        error={annotationActions.error}
        onClose={annotationActions.closeGroupDialog}
        onSubmit={annotationActions.submitGroup}
        setGroupName={annotationActions.setGroupDialogGroupName}
        setMergeBugs={annotationActions.setGroupDialogMergeBugs}
      />
      <UngroupDialog
        open={annotationActions.isUngroupDialogOpen}
        alerts={annotationActions.ungroupDialogAlerts}
        isLoading={annotationActions.isLoading}
        error={annotationActions.error}
        onClose={annotationActions.closeUngroupDialog}
        onSubmit={annotationActions.submitUngroup}
      />
      <CommentDialog
        open={annotationActions.isCommentDialogOpen}
        alerts={annotationActions.commentDialogAlerts}
        annotationsMap={annotationsMap}
        commentText={annotationActions.commentDialogText}
        onClose={annotationActions.closeCommentDialog}
        onSubmit={annotationActions.submitComment}
        setCommentText={annotationActions.setCommentDialogText}
        annotationActions={annotationActions}
      />
    </Box>
  );
};
