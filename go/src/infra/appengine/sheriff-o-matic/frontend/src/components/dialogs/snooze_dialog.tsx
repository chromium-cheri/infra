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
  Box,
  Typography,
  Alert,
} from "@mui/material";
import { AlertJson } from "../../server_json";

interface SnoozeDialogProps {
  open: boolean;
  alerts: AlertJson[];
  snoozeMinutes: number;
  isLoading: boolean;
  error: Error | null;
  onClose: () => void;
  onSubmit: () => void;
  setSnoozeMinutes: (minutes: number) => void;
}

export const SnoozeDialog: React.FC<SnoozeDialogProps> = ({
  open,
  alerts,
  snoozeMinutes,
  isLoading,
  error,
  onClose,
  onSubmit,
  setSnoozeMinutes,
}) => {
  const handleMinutesChange = (event: React.ChangeEvent<HTMLInputElement>) => {
    // Ensure value is non-negative integer
    const value = parseInt(event.target.value, 10);
    setSnoozeMinutes(isNaN(value) || value < 0 ? 0 : value);
  };

  return (
    <Dialog open={open} onClose={onClose} maxWidth="xs" fullWidth>
      <DialogTitle>Snooze {alerts.length} Alert(s)</DialogTitle>
      <DialogContent>
        <Box sx={{ display: "flex", alignItems: "center", mt: 1 }}>
          <label htmlFor="snoozeMinutes" style={{ marginRight: "10px" }}>
            Snooze for:
          </label>
          <TextField
            autoFocus
            margin="dense"
            id="snoozeMinutes"
            type="number"
            variant="standard"
            value={snoozeMinutes}
            onChange={handleMinutesChange}
            sx={{ width: "80px" }}
            inputProps={{ min: 0, step: 1 }} // Prevent negative numbers, allow integer steps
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
        <Button onClick={onSubmit} disabled={isLoading}>
          {isLoading ? "Snoozing..." : "Snooze"}
        </Button>
      </DialogActions>
    </Dialog>
  );
};
