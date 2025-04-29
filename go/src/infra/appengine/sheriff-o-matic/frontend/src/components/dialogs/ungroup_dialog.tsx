// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React from "react";
import {
  Dialog,
  DialogActions,
  DialogContent,
  DialogContentText,
  DialogTitle,
  Button,
  Alert,
} from "@mui/material";
import { AlertJson } from "../../server_json";

interface UngroupDialogProps {
  open: boolean;
  alerts: AlertJson[]; // These should be the actual group AlertJson objects selected
  isLoading: boolean;
  error: Error | null;
  onClose: () => void;
  onSubmit: () => void;
}

export const UngroupDialog: React.FC<UngroupDialogProps> = ({
  open,
  alerts,
  isLoading,
  error,
  onClose,
  onSubmit,
}) => {
  // Calculate the total number of sub-alerts that will be affected for the message
  const subAlertCount = alerts.reduce(
    (sum, group) => sum + (group.alerts?.length || 0),
    0,
  );
  const groupCount = alerts.length;

  return (
    <Dialog open={open} onClose={onClose} maxWidth="xs" fullWidth>
      <DialogTitle>Ungroup Selected Alert(s)?</DialogTitle>
      <DialogContent>
        <DialogContentText>
          This will remove all{" "}
          {subAlertCount > 0
            ? `${subAlertCount} sub-alert(s)`
            : "contained alerts"}{" "}
          within the selected {groupCount} group(s) from their respective
          groups. Are you sure?
        </DialogContentText>
        {/* Display error from the mutation hook if present */}
        {error && (
          <Alert severity="error" sx={{ mt: 2 }}>
            {error.message}
          </Alert>
        )}
      </DialogContent>
      <DialogActions>
        <Button onClick={onClose} disabled={isLoading}>
          Cancel
        </Button>
        <Button
          onClick={onSubmit}
          color="warning" // Use warning color for potentially destructive action
          disabled={isLoading}
        >
          {isLoading ? "Ungrouping..." : "Ungroup"}
        </Button>
      </DialogActions>
    </Dialog>
  );
};
