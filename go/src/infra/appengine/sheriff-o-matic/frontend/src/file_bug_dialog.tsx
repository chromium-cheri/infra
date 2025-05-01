// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React, { useState, useEffect, useCallback, useMemo } from "react";
import {
  Alert,
  Button,
  CircularProgress,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Link,
  TextField,
  Typography,
  Box,
  Checkbox,
  FormControlLabel,
} from "@mui/material";

import { AlertJson, TreeJson } from "./server_json";
import { isTrooperAlertType } from "./alert_types";
import { AlertAnnotationActions } from "./hooks/use_alert_annotations";

// Default snooze time
const DEFAULT_SNOOZE_MINUTES_ON_LINK = 60 * 24; // e.g., 24 hours

interface FileBugDialogProps {
  alerts: AlertJson[];
  tree: TreeJson;
  open: boolean;
  onClose: () => void;
  annotationActions: AlertAnnotationActions;
}

export const FileBugDialog = (props: FileBugDialogProps) => {
  const { open, onClose, tree, alerts, annotationActions } = props;
  const [bugId, setBugId] = useState("");
  const [autoSnooze, setAutoSnooze] = useState(true);

  // Reset local state when dialog opens/closes or alerts change
  useEffect(() => {
    if (open) {
      setBugId("");
      setAutoSnooze(true); // Default to snoozing on link
    }
  }, [open]);

  const handleLinkBugClick = useCallback(async () => {
    const trimmedBugId = bugId.trim();
    if (!trimmedBugId || !/^\d+$/.test(trimmedBugId)) {
      console.error("Invalid Bug ID");
      return;
    }

    if (!tree || !alerts || alerts.length === 0) {
      console.error("Missing tree or alerts data for linking.");
      return;
    }

    const projectId = null;

    const change: any = {
      bugs: [
        {
          id: trimmedBugId,
          projectId: projectId,
        },
      ],
    };

    if (autoSnooze) {
      const snoozeTime =
        Date.now() + DEFAULT_SNOOZE_MINUTES_ON_LINK * 60 * 1000;
      change.snoozeTime = Math.floor(snoozeTime / 1000); // Epoch seconds
    }

    try {
      // Call the direct change function from the hook for each alert
      await Promise.all(
        alerts.map((alert) =>
          annotationActions.submitDirectAnnotationChange({
            alertKey: alert.key,
            type: "add",
            change: change,
          }),
        ),
      );
      onClose(); // Close dialog after successful linking
    } catch (error) {
      console.error("Error during bug linking process:", error);
      // Errors displayed via annotationActions.error prop
    }
  }, [bugId, tree, alerts, annotationActions, onClose, autoSnooze]);

  // Generate the bug link only when needed
  const bugLinkHref = useMemo(() => {
    if (!tree || !alerts || alerts.length === 0) return "#";
    return fileBugLink(tree, alerts); // Generate b.corp link
  }, [tree, alerts]);

  return (
    <Dialog open={open} onClose={onClose} maxWidth="sm" fullWidth>
      <DialogTitle>File a New Bug</DialogTitle>
      <DialogContent>
        {/* Display errors from the annotation hook */}
        {annotationActions.error && !annotationActions.isLoading && (
          <Alert severity="error" sx={{ mb: 2 }}>
            Error linking bug: {annotationActions.error.message}
          </Alert>
        )}
        {/* Display loading indicator */}
        {annotationActions.isLoading && (
          <Box
            sx={{
              display: "flex",
              justifyContent: "center",
              alignItems: "center",
              p: 3,
            }}
          >
            <CircularProgress size={24} sx={{ mr: 1 }} />
            <Typography>Linking Bug...</Typography>
          </Box>
        )}

        {/* Hide main content when loading */}
        {!annotationActions.isLoading && (
          <>
            <Typography sx={{ mb: 1 }}>
              Please use the following link to pre-fill a bug report in the
              Google Issue Tracker:
            </Typography>
            <Link
              target="_blank"
              href={bugLinkHref}
              rel="noopener noreferrer"
              sx={{
                fontWeight: "medium",
                display: "inline-block",
                mb: 2,
                wordBreak: "break-all",
              }}
            >
              Create Bug Report for {tree.display_name || tree.name}
            </Link>
            <Typography sx={{ mb: 1 }}>
              After creating the bug, paste the numeric Bug ID below to link it
              to the selected alert(s).
            </Typography>
            <TextField
              sx={{ marginTop: "10px", marginBottom: "10px" }}
              label="Bug ID (Numbers Only)"
              variant="outlined"
              fullWidth
              autoFocus
              value={bugId}
              onChange={(e) => setBugId(e.target.value)}
              error={bugId.length > 0 && !/^\d+$/.test(bugId)} // Basic validation
              helperText={
                bugId.length > 0 && !/^\d+$/.test(bugId)
                  ? "Please enter numbers only"
                  : ""
              }
              disabled={annotationActions.isLoading}
            />
            <FormControlLabel
              control={
                <Checkbox
                  checked={autoSnooze}
                  onChange={(e) => setAutoSnooze(e.target.checked)}
                  disabled={annotationActions.isLoading}
                />
              }
              label={`Automatically snooze alert(s) for ${DEFAULT_SNOOZE_MINUTES_ON_LINK} minutes when linking`}
            />
          </>
        )}
      </DialogContent>
      <DialogActions>
        <Button onClick={onClose} disabled={annotationActions.isLoading}>
          Close
        </Button>
        <Button
          onClick={handleLinkBugClick}
          variant="contained"
          disabled={
            !bugId || !/^\d+$/.test(bugId) || annotationActions.isLoading
          } // Disable if bugId invalid or loading
        >
          Link Bug
        </Button>
      </DialogActions>
    </Dialog>
  );
};

// --- Helper Functions (Updated) ---

const fileBugLink = (tree: TreeJson, alerts: AlertJson[]): string => {
  const description = bugComment(tree, alerts);
  const summary = bugSummary(tree, alerts);
  const labels = bugLabels(tree, alerts);

  // Construct b.corp link
  const params = new URLSearchParams();
  params.set("title", summary);
  // Issue Tracker uses 'description' parameter for the main body
  params.set("description", description);

  // Add hotlist ID if available
  if (tree.hotlist_id) {
    params.set("hotlistIds", tree.hotlist_id);
  }

  // Add labels if the issuetracker endpoint supports it via URL (may vary)
  if (labels.length > 0) {
    params.set("labels", labels.join(","));
  }

  params.set("status", "NEW");
  params.set("type", "BUG");

  return `https://issuetracker.google.com/issues/new?${params.toString()}`;
};

const bugSummary = (tree: TreeJson, alerts: AlertJson[]): string => {
  // Prioritize first alert's title, add count if multiple
  let summary = "Build Failure"; // Default fallback
  if (alerts && alerts.length > 0) {
    summary = alerts[0].title || `Failure on ${tree.display_name || tree.name}`; // Use alert title or tree name
    if (alerts.length > 1) {
      summary += ` (+${alerts.length - 1} other alerts)`;
    }
  }
  // Limit summary length if needed
  const maxLength = 100;
  if (summary.length > maxLength) {
    summary = summary.substring(0, maxLength - 3) + "...";
  }
  return summary;
};

const bugComment = (tree: TreeJson, alerts: AlertJson[]): string => {
  // Generate a combined comment summarizing the alerts
  let comment = `Issue filed from Sheriff-o-Matic for ${tree.display_name || tree.name}\n\n`;
  comment += `Affected Alerts (${alerts.length}):\n`;
  comment += "====================\n";

  alerts.forEach((alert, index) => {
    comment += `Alert ${index + 1}:\n`;
    comment += `Title: ${alert.title || "N/A"}\n`;
    comment += `Key: ${alert.key}\n`; // Include alert key for reference
    if (alert.extension?.builders && alert.extension.builders.length > 0) {
      comment += `Builders (${alert.extension.builders.length}):\n`;
      alert.extension.builders.forEach((builder) => {
        comment += `- ${builder.name || "Unknown Builder"}\n`;
        if (builder.url) comment += `  Build Link: ${builder.url}\n`;
        // Add failure links if available - using 'any' cast if type isn't updated yet
        if ((builder as any).first_failure_url) {
          comment += `  First Failure: ${(builder as any).first_failure_url}\n`;
        }
        if ((builder as any).latest_failure_url) {
          comment += `  Latest Failure: ${(builder as any).latest_failure_url}\n`;
        }
      });
    } else {
      comment += `Builders: N/A\n`;
    }

    if (alert.links && alert.links.length > 0) {
      comment += `Links:\n`;
      alert.links.forEach(
        (link) => (comment += `- ${link.title || "Link"}: ${link.href}\n`),
      );
    } else {
      comment += `Links: N/A\n`;
    }
    comment += "====================\n";
  });

  // Add specific instructions if needed based on tree name or other properties
  // Example for potential 'android' tree check
  if (tree.name === "android") {
    comment += `\n------- Note for Android Sheriffs -------\n\n`;
    comment += `Please add appropriate component/owner...\n`;
    comment += `See go/bugatrooper for infra failures...\n`;
    comment += `------------------------------------------\n`;
  }

  return comment;
};

const bugLabels = (tree: TreeJson, alerts: AlertJson[]): string[] => {
  // Start with base label
  const labels = ["Filed-Via-SoM"]; // Label indicating origin

  // Add tree-specific labels if available (e.g., from tree.bug_queue_label)
  if (tree.bug_queue_label) {
    labels.push(tree.bug_queue_label);
  }

  // Add infra label if any alert is trooper-related
  // Ensure isTrooperAlertType correctly identifies infra/trooper issues
  if (alerts?.some((alert) => isTrooperAlertType(alert.type))) {
    // Use the label appropriate for Google Issue Tracker, e.g., 'Infra' or 'Infra-Trooper'
    labels.push("Infra-Trooper");
  }

  return labels;
};
