// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React, { useState, useMemo, useEffect, useCallback } from "react";
import {
  Box,
  Typography,
  Link,
  Checkbox,
  Collapse,
  Tooltip,
  IconButton,
} from "@mui/material";
import { UnfoldMore, UnfoldLess } from "@mui/icons-material";
import { useTheme } from "@mui/material/styles";

import { AlertItem } from "./alert_item";
import {
  AlertJson,
  AnnotationJson,
  TreeJson,
  AnnotationsData,
} from "./server_json";
import { AlertAnnotationActions } from "./hooks/use_alert_annotations";

type GetAnnotationFunc = (
  annotations: AnnotationsData | null | undefined,
  alert: AlertJson,
) => AnnotationJson | null;

export interface AlertCategoryProps {
  alerts: AlertJson[];
  annotations: AnnotationsData | null | undefined;
  getAnnotation: GetAnnotationFunc;
  categoryTitle: string;
  treeName: string;
  tree: TreeJson | null;
  collapseByDefault?: boolean; // For individual AlertItems, not the category itself initially
  tooltip?: string;
  isInfraFailuresSection?: boolean;
  isResolvedSection?: boolean;
  checkedAlertKeys: Record<string, boolean>;
  onCheckedKeyChange: (alertKey: string, isChecked: boolean) => void;
  annotationActions: AlertAnnotationActions;
}

export const AlertCategory: React.FC<AlertCategoryProps> = ({
  alerts,
  annotations,
  getAnnotation,
  categoryTitle,
  tree,
  tooltip = "",
  isInfraFailuresSection = false,
  isResolvedSection = false,
  checkedAlertKeys,
  onCheckedKeyChange,
  annotationActions,
}) => {
  const theme = useTheme();

  // isCategoryOpen directly controls the visibility of all items in the category
  const [isCategoryOpen, setIsCategoryOpen] = useState(!isInfraFailuresSection);

  useEffect(() => {
    // Infra failures section starts collapsed, others start open by default
    setIsCategoryOpen(!isInfraFailuresSection);
  }, [isInfraFailuresSection]);

  const allInCategoryChecked = useMemo(() => {
    if (!alerts || alerts.length === 0) return false;
    return alerts.every((alert) => !!checkedAlertKeys[alert.key]);
  }, [alerts, checkedAlertKeys]);

  const isIndeterminate = useMemo(() => {
    if (!alerts || alerts.length === 0) return false;
    const numChecked = alerts.filter(
      (alert) => !!checkedAlertKeys[alert.key],
    ).length;
    return numChecked > 0 && numChecked < alerts.length;
  }, [alerts, checkedAlertKeys]);

  const handleToggleCategory = useCallback(
    () => setIsCategoryOpen((prev) => !prev),
    [],
  );

  const handleCheckAllChange = useCallback(
    (event: React.ChangeEvent<HTMLInputElement>) => {
      const isChecked = event.target.checked;
      alerts.forEach((alert) => {
        if (!!checkedAlertKeys[alert.key] !== isChecked) {
          onCheckedKeyChange(alert.key, isChecked);
        }
      });
    },
    [alerts, onCheckedKeyChange, checkedAlertKeys],
  );

  const handleItemCheckChange = useCallback(
    (alertKey: string, isChecked: boolean) => {
      onCheckedKeyChange(alertKey, isChecked);
    },
    [onCheckedKeyChange],
  );

  const categoryHeaderBgColor = isResolvedSection
    ? theme.palette.grey[50]
    : theme.palette.grey[100];

  return (
    <Box sx={{ mb: 0.5 }}>
      <Box
        sx={{
          display: "flex",
          alignItems: "center",
          minHeight: "40px",
          padding: theme.spacing(0, 1, 0, 0.5),
          borderTop: `1px solid ${theme.palette.divider}`,
          borderBottom: `1px solid ${theme.palette.divider}`,
          bgcolor: categoryHeaderBgColor,
          position: "relative",
          "&:hover": {
            bgcolor: theme.palette.action.hover,
          },
          flexWrap: "nowrap",
          cursor: "pointer", // Make the whole header clickable to toggle category
        }}
        onClick={handleToggleCategory} // Toggle category on header click
      >
        <Box
          sx={{
            display: "flex",
            alignItems: "center",
            flexGrow: 1,
            overflow: "hidden",
            pr: 1,
          }}
        >
          <Checkbox
            title="Select all alerts in this category"
            indeterminate={isIndeterminate}
            checked={allInCategoryChecked}
            onChange={handleCheckAllChange}
            onClick={(e) => e.stopPropagation()} // Prevent header click when clicking checkbox
            size="small"
            sx={{ padding: theme.spacing(0.5), mr: 0.5 }}
            aria-label={`Select all alerts in category ${categoryTitle}`}
          />
          <Tooltip title={tooltip || categoryTitle} placement="top-start">
            <Typography
              variant="subtitle2"
              component="span"
              sx={{
                fontWeight: theme.typography.fontWeightMedium,
                color: theme.palette.text.primary,
                whiteSpace: "nowrap",
                overflow: "hidden",
                textOverflow: "ellipsis",
              }}
            >
              {categoryTitle}
            </Typography>
          </Tooltip>
          {!isResolvedSection && (
            <Typography
              component="span"
              variant="caption"
              color="textSecondary"
              sx={{ ml: 1, whiteSpace: "nowrap" }}
            >
              ({alerts.length})
            </Typography>
          )}
        </Box>

        <Box sx={{ display: "flex", alignItems: "center", flexShrink: 0 }}>
          <Tooltip
            title={isCategoryOpen ? "Collapse Category" : "Expand Category"}
          >
            {/* IconButton's onClick will also trigger the parent Box onClick, which is fine */}
            <IconButton
              size="small"
              aria-label={
                isCategoryOpen ? "Collapse Category" : "Expand Category"
              }
            >
              {isCategoryOpen ? <UnfoldLess /> : <UnfoldMore />}
            </IconButton>
          </Tooltip>
        </Box>
      </Box>

      {isInfraFailuresSection && (
        <Box
          sx={{
            padding: theme.spacing(1, 2),
            fontSize: "0.875rem",
            borderBottom: `1px solid ${theme.palette.divider}`,
            bgcolor: theme.palette.info.light,
            color: theme.palette.info.contrastText,
            display: "flex",
            flexWrap: "wrap",
            alignItems: "center",
            gap: 1,
          }}
        >
          <span>
            There are {alerts.length} infra failures currently affecting your
            tree.{" "}
            <Link
              href="https://g.co/bugatrooper"
              target="_blank"
              color="inherit"
              sx={{ textDecoration: "underline" }}
            >
              Contact a trooper
            </Link>{" "}
            for help with these.
          </span>
          <Link
            component="button"
            onClick={handleToggleCategory}
            sx={{ cursor: "pointer", textDecoration: "underline" }}
            color="inherit"
          >
            Click here to {isCategoryOpen ? "hide" : "show"} the alerts.
          </Link>
        </Box>
      )}

      {/* Collapsible Alert List - Controlled by isCategoryOpen */}
      <Collapse in={isCategoryOpen} timeout="auto" unmountOnExit>
        <Box
          sx={{
            display: "flex",
            flexDirection: "column",
            alignItems: "stretch",
          }}
        >
          {alerts.map((alert) => {
            const annotation = getAnnotation(annotations, alert);
            const isChecked = !!checkedAlertKeys[alert.key];
            return (
              <Box key={alert.key}>
                <AlertItem
                  alert={alert}
                  annotation={annotation}
                  tree={tree}
                  examining={false}
                  checked={isChecked}
                  onCheckChange={(newCheckedState) =>
                    handleItemCheckChange(alert.key, newCheckedState)
                  }
                  annotationActions={annotationActions}
                />
              </Box>
            );
          })}
        </Box>
      </Collapse>
    </Box>
  );
};
