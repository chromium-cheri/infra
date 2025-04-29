// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React from "react";
import {
  AppBar,
  Toolbar,
  Typography,
  Button,
  TextField,
  Box,
  Checkbox,
} from "@mui/material";
import { Search as SearchIcon } from "@mui/icons-material";
import { AlertJson, AnnotationsData } from "../server_json";
import { useBulkActions, BulkActionHandlers } from "../hooks/use_bulk_actions";
import { AlertAnnotationActions } from "../hooks/use_alert_annotations";

interface ExtendedAlertAnnotationActions extends AlertAnnotationActions {
  clearSnoozeForAlerts: (alertKeys: string[]) => Promise<void>;
  isLoading: boolean;
}

interface BulkActionBarProps {
  selectedAlerts: AlertJson[];
  annotationsMap: AnnotationsData | undefined;
  annotationActions: ExtendedAlertAnnotationActions;
  onUncheckAll: () => void;
  onSelectAll: () => void;
  filteredAlertsCount: number;
  filterPattern: string;
  onFilterChange: (event: React.ChangeEvent<HTMLInputElement>) => void;
  totalAlertsAvailable: number;
}

export const BulkActionBar: React.FC<BulkActionBarProps> = ({
  selectedAlerts,
  annotationsMap,
  annotationActions,
  onUncheckAll,
  onSelectAll,
  filteredAlertsCount,
  filterPattern,
  onFilterChange,
  totalAlertsAvailable,
}) => {
  const {
    canLinkBug,
    handleLinkBugBulk,
    handleGroupBulk,
    handleUngroupBulk,
    isActionLoading,
    snoozeButtonText,
    handleSnoozeOrUnsnoozeBulk,
    isSnoozeButtonDisabled,
    canGroup,
    canUngroup,
  }: BulkActionHandlers = useBulkActions({
    selectedAlerts,
    annotationsMap,
    annotationActions,
  });

  const selectionCount = selectedAlerts.length;

  const handleSelectAllToggle = (
    event: React.ChangeEvent<HTMLInputElement>,
  ) => {
    if (event.target.checked) {
      onSelectAll();
    } else {
      onUncheckAll();
    }
  };

  const isAllSelected =
    selectionCount > 0 && selectionCount === filteredAlertsCount;
  const isIndeterminate =
    selectionCount > 0 && selectionCount < filteredAlertsCount;

  return (
    <AppBar
      position="sticky"
      sx={{
        top: 0,
        backgroundColor: "background.paper",
        color: "text.primary",
        mb: 0,
        zIndex: (theme) => theme.zIndex.appBar - 1, // Ensure it's below main app bar if any
        borderBottom: (theme) => `1px solid ${theme.palette.divider}`,
      }}
      elevation={0}
    >
      <Toolbar variant="dense" disableGutters>
        <Checkbox
          size="small"
          indeterminate={isIndeterminate}
          checked={isAllSelected}
          onChange={handleSelectAllToggle}
          disabled={filteredAlertsCount === 0 && totalAlertsAvailable === 0} // Disable if no alerts at all
          sx={{ mr: 1, padding: "0.5 0.5 0.5 0.8" }}
          inputProps={{ "aria-label": "select all alerts" }}
        />

        {/* Filter Input */}
        <Box
          sx={{
            flexGrow: 1,
            display: "flex",
            alignItems: "center",
            mr: 2, // Margin to separate from selection count or buttons
            minWidth: "200px", // Give filter some base width
          }}
        >
          <SearchIcon sx={{ mr: 1, color: "text.secondary" }} />
          <TextField
            fullWidth
            variant="standard"
            placeholder={
              totalAlertsAvailable > 0
                ? "Filter alerts by regex..."
                : "No alerts to filter"
            }
            value={filterPattern}
            onChange={onFilterChange}
            disabled={totalAlertsAvailable === 0}
            InputProps={{
              disableUnderline: false,
              sx: { fontSize: "0.875rem" },
            }}
          />
        </Box>

        {/* Selection Count (Only if items are selected) */}
        {selectionCount > 0 && (
          <Typography
            variant="body2"
            sx={{ whiteSpace: "nowrap", color: "text.secondary", mr: 2 }}
          >
            {selectionCount} selected
          </Typography>
        )}

        {/* Action Buttons - Always rendered, disabled based on selectionCount and specific logic */}
        <Box sx={{ display: "flex", alignItems: "center", flexShrink: 0 }}>
          <Button
            onClick={handleLinkBugBulk}
            disabled={selectionCount === 0 || !canLinkBug || isActionLoading}
          >
            Link Bug
          </Button>
          <Button
            onClick={handleSnoozeOrUnsnoozeBulk}
            sx={{ ml: 1 }}
            disabled={
              selectionCount === 0 || isSnoozeButtonDisabled || isActionLoading
            }
          >
            {snoozeButtonText}
          </Button>
          <Button
            onClick={handleUngroupBulk}
            sx={{ ml: 1 }}
            disabled={selectionCount === 0 || !canUngroup || isActionLoading}
          >
            Ungroup
          </Button>
          <Button
            onClick={handleGroupBulk}
            sx={{ ml: 1 }}
            disabled={selectionCount === 0 || !canGroup || isActionLoading}
          >
            Group
          </Button>
        </Box>
      </Toolbar>
    </AppBar>
  );
};
