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
  FormControlLabel,
  Alert,
} from "@mui/material";
import { AlertJson } from "../../server_json";

interface GroupDialogProps {
  open: boolean;
  alerts: AlertJson[];
  groupName: string;
  mergeBugs: boolean;
  isLoading: boolean;
  error: Error | null;
  onClose: () => void;
  onSubmit: () => void;
  setGroupName: (name: string) => void;
  setMergeBugs: (merge: boolean) => void;
}

export const GroupDialog: React.FC<GroupDialogProps> = ({
  open,
  alerts,
  groupName,
  mergeBugs,
  isLoading,
  error,
  onClose,
  onSubmit,
  setGroupName,
  setMergeBugs,
}) => {
  const handleNameChange = (event: React.ChangeEvent<HTMLInputElement>) => {
    setGroupName(event.target.value);
  };

  const handleMergeChange = (event: React.ChangeEvent<HTMLInputElement>) => {
    setMergeBugs(event.target.checked);
  };

  const isGroupNameEmpty = groupName.trim().length === 0;

  return (
    <Dialog open={open} onClose={onClose} maxWidth="sm" fullWidth>
      <DialogTitle>Group {alerts.length} Alert(s)</DialogTitle>
      <DialogContent>
        <TextField
          autoFocus
          margin="dense"
          id="groupName"
          label="Group Name"
          type="text"
          fullWidth
          variant="standard"
          value={groupName}
          onChange={handleNameChange}
          required
          error={isGroupNameEmpty} // Show error if name is empty after interaction (or on submit attempt)
          helperText={isGroupNameEmpty ? "Group name cannot be empty" : ""}
        />
        <Box sx={{ mt: 2 }}>
          <FormControlLabel
            control={
              <Checkbox
                checked={mergeBugs}
                onChange={handleMergeChange}
                id="mergeBugs"
                disabled={isLoading}
              />
            }
            label="Merge bugs from selected alerts into the group annotation"
          />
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
        <Button onClick={onSubmit} disabled={isGroupNameEmpty || isLoading}>
          {isLoading ? "Grouping..." : "Group"}
        </Button>
      </DialogActions>
    </Dialog>
  );
};
