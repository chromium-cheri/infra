// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React from "react";
import {
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Button,
  TextField,
  Checkbox,
  Box,
  Typography,
  Alert,
} from "@mui/material";
import { AlertJson } from "../../server_json";

interface LinkBugDialogProps {
  open: boolean;
  alerts: AlertJson[];
  bugId: string;
  autosnooze: boolean;
  snoozeMinutes: number;
  isLoading: boolean;
  error: Error | null;
  onClose: () => void;
  onSubmit: () => void;
  setBugId: (id: string) => void;
  setAutosnooze: (snooze: boolean) => void;
  setSnoozeMinutes: (minutes: number) => void;
}

export const LinkBugDialog: React.FC<LinkBugDialogProps> = ({
  open,
  alerts,
  bugId,
  autosnooze,
  snoozeMinutes,
  isLoading,
  error,
  onClose,
  onSubmit,
  setBugId,
  setAutosnooze,
  setSnoozeMinutes,
}) => {
  const isInvalidBugId = bugId.length > 0 && !/^\d+$/.test(bugId);

  return (
    <Dialog open={open} onClose={onClose} maxWidth="xs" fullWidth>
      <DialogTitle>Link Bug to {alerts.length} Alert(s)</DialogTitle>
      <DialogContent>
        <TextField
          autoFocus
          margin="dense"
          id="bugId"
          label="Bug ID (e.g., 12345)"
          type="text"
          fullWidth
          variant="standard"
          value={bugId}
          onChange={(e) => setBugId(e.target.value)}
          error={isInvalidBugId}
          helperText={isInvalidBugId ? "Digits only" : ""}
        />
        <Box sx={{ display: "flex", alignItems: "center", mt: 2 }}>
          <Checkbox
            checked={autosnooze}
            onChange={(e) => setAutosnooze(e.target.checked)}
            id="autosnooze"
          />
          <label
            htmlFor="autosnooze"
            style={{ marginRight: "10px", cursor: "pointer" }}
          >
            Snooze for:
          </label>
          <TextField
            margin="dense"
            id="linkBugSnoozeMinutes"
            type="number"
            variant="standard"
            value={snoozeMinutes}
            onChange={(e) => setSnoozeMinutes(parseInt(e.target.value, 10))}
            disabled={!autosnooze}
            sx={{ width: "80px" }}
            inputProps={{ min: 0 }} // Prevent negative numbers
          />
          <Typography variant="body2" sx={{ ml: 1 }}>
            minutes
          </Typography>
        </Box>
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
          disabled={!bugId || isInvalidBugId || isLoading}
        >
          {isLoading ? "Linking..." : "Link Bug"}
        </Button>
      </DialogActions>
    </Dialog>
  );
};
