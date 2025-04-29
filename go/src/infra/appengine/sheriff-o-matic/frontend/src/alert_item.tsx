// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React, { useState, useMemo, useEffect, useCallback } from "react";
import {
  Box,
  Typography,
  Link,
  Button,
  Checkbox,
  Collapse,
  RadioGroup,
  Radio,
  FormControlLabel,
  TextField,
  Tooltip,
  IconButton,
  useTheme,
  Menu,
  MenuItem,
  ListItemIcon,
  ListItemText,
  Chip,
} from "@mui/material";
import {
  Link as LinkIcon,
  BugReport,
  AlarmOff,
  Alarm,
  Close,
  QuestionAnswer,
  UnfoldMore,
  UnfoldLess,
  ArrowDropDown as ArrowDropDownIcon,
  Comment as CommentIcon,
  AccessAlarm as SnoozeIcon,
  BugReportOutlined as BugReportIconMui,
} from "@mui/icons-material";

import { BugChip } from "./bug_chip";
import { FileBugDialog } from "./file_bug_dialog";
import { ExtensionBuildFailure } from "./extension_build_failure";
import {
  AlertJson,
  TreeJson,
  Bug,
  AlertExtensionJson,
  AnnotationJson,
} from "./server_json";
import { AlertAnnotationActions } from "./hooks/use_alert_annotations";
import { DateTime } from "luxon";

export interface AlertItemProps {
  alert: AlertJson;
  annotation: AnnotationJson | null;
  tree: TreeJson | null;
  examining: boolean;
  checked: boolean;
  onCheckChange: (isChecked: boolean) => void;
  collapseByDefault?: boolean;
  annotationActions: AlertAnnotationActions;
}

// --- Helper Functions ---
const calculateDuration = (alert: AlertJson | null | undefined): string => {
  if (!alert?.start_time) return "";
  const start = DateTime.fromSeconds(alert.start_time);
  const now = DateTime.now();
  const duration = now.diff(start);
  return duration.toHuman({ maximumFractionDigits: 0 });
};
const computeSnoozeTimeLeft = (snoozeTimeEpoch?: number): string => {
  if (snoozeTimeEpoch === undefined || snoozeTimeEpoch === null) return "";
  const now = DateTime.now();
  const later = DateTime.fromSeconds(snoozeTimeEpoch);
  if (!later.isValid) {
    console.error("Invalid snoozeTime:", snoozeTimeEpoch, later.invalidReason);
    return "Invalid date";
  }
  const duration = later.diff(now);
  if (duration.as("seconds") <= 0) {
    return "Expired";
  }
  return duration.toHuman({ maximumFractionDigits: 0 });
};

// Updated function to format snooze time to local time
const formatSnoozeUntilTime = (snoozeTimeEpoch?: number): string => {
  if (snoozeTimeEpoch === undefined || snoozeTimeEpoch === null) return "";
  // Assume the epoch timestamp (seconds since epoch) is UTC
  const laterUTC = DateTime.fromSeconds(snoozeTimeEpoch, { zone: "utc" });
  if (!laterUTC.isValid) {
    console.error(
      "Invalid snoozeTime for UTC creation:",
      snoozeTimeEpoch,
      laterUTC.invalidReason,
    );
    return "Invalid date";
  }
  // Convert to the user's local time zone
  const laterLocal = laterUTC.toLocal();
  return laterLocal.toFormat("h:mm a"); // e.g., "12:42 PM"
};

const alertIsWebkit = (alert: AlertJson): boolean =>
  !!(alert.key && alert.key.includes("chromium.webkit"));
const getHelpLinkForAlert = (alert: AlertJson): string | null =>
  alertIsWebkit(alert) ? "http://www.chromium.org/blink/sheriffing" : null;
const getSelectedAlert = (selectedKey: string, alert: AlertJson): AlertJson => {
  if (selectedKey && alert.grouped && alert.alerts) {
    const subAlert = alert.alerts.find((a) => a.key === selectedKey);
    if (subAlert) return subAlert;
  }
  return alert;
};
const getLinks = (
  selectedKey: string,
  alert: AlertJson,
): { title: string; href: string }[] =>
  getSelectedAlert(selectedKey, alert).links || [];
const getImportantLinks = (
  selectedKey: string,
  alert: AlertJson,
): { title: string; href: string }[] => {
  const links = getSelectedAlert(selectedKey, alert).links;
  if (!links) return [];
  return links.filter(
    (link) => link.title && /(fail|log|step)/i.test(link.title),
  );
};
const haveOtherLinks = (selectedKey: string, alert: AlertJson): boolean => {
  const allLinks = getLinks(selectedKey, alert);
  const importantLinks = getImportantLinks(selectedKey, alert);
  return allLinks.length > importantLinks.length;
};

export const AlertItem: React.FC<AlertItemProps> = ({
  alert,
  annotation,
  tree,
  examining,
  checked,
  onCheckChange,
  collapseByDefault = true,
  annotationActions,
}) => {
  const theme = useTheme();

  const isResolved = useMemo(() => !!alert.resolved, [alert.resolved]);
  const snoozeTimeEpoch = useMemo(
    () => annotation?.snoozeTime,
    [annotation?.snoozeTime],
  );
  // snoozeTimeLeft is still useful for determining if *actively* snoozed vs expired
  const snoozeTimeLeft = useMemo(
    () => computeSnoozeTimeLeft(snoozeTimeEpoch),
    [snoozeTimeEpoch],
  );
  // snoozeUntilFormattedTime will now be in local time
  const snoozeUntilFormattedTime = useMemo(
    () => formatSnoozeUntilTime(snoozeTimeEpoch),
    [snoozeTimeEpoch],
  );

  const isSnoozed = useMemo(() => {
    if (!snoozeTimeEpoch) return false;
    return (
      snoozeTimeLeft !== "" &&
      snoozeTimeLeft !== "Expired" &&
      snoozeTimeLeft !== "Invalid date"
    );
  }, [snoozeTimeEpoch, snoozeTimeLeft]);

  const [internalIsCollapsed, setInternalIsCollapsed] = useState(() => {
    if (examining) return false;
    return collapseByDefault;
  });

  useEffect(() => {
    if (examining) {
      setInternalIsCollapsed(false);
    } else {
      setInternalIsCollapsed(collapseByDefault || isResolved || isSnoozed);
    }
  }, [examining, collapseByDefault, isResolved, isSnoozed]);

  const [selectedSubAlertKey, setSelectedSubAlertKey] = useState<string>("");
  const [isFileBugDialogOpen, setFileBugDialogOpen] = useState(false);
  const [groupNameEditValue, setGroupNameEditValue] = useState(alert.title);

  const [actionMenuAnchorEl, setActionMenuAnchorEl] =
    useState<null | HTMLElement>(null);
  const isActionMenuOpen = Boolean(actionMenuAnchorEl);

  const handleActionMenuOpen = (event: React.MouseEvent<HTMLElement>) => {
    event.stopPropagation();
    setActionMenuAnchorEl(event.currentTarget);
  };
  const handleActionMenuClose = (event?: React.MouseEvent<HTMLElement>) => {
    if (event) event.stopPropagation();
    setActionMenuAnchorEl(null);
  };

  const isDimmed = useMemo(
    () => isSnoozed || isResolved,
    [isSnoozed, isResolved],
  );
  const isEffectivelyCollapsed = useMemo(() => {
    if (examining) return false;
    return internalIsCollapsed;
  }, [internalIsCollapsed, examining]);

  useEffect(() => {
    setGroupNameEditValue(alert.title);
  }, [alert.title]);

  const bugs = useMemo(() => annotation?.bugs || [], [annotation?.bugs]);
  const numComments = useMemo(
    () => annotation?.comments?.length || 0,
    [annotation?.comments],
  );
  const latestComment = useMemo(() => {
    if (!annotation?.comments || annotation.comments.length === 0) return null;
    const comments = annotation.comments;
    return comments[comments.length - 1];
  }, [annotation?.comments]);

  const hasUngroup = useMemo(() => !!alert.grouped, [alert.grouped]);
  const currentAlertData = useMemo(
    () => getSelectedAlert(selectedSubAlertKey, alert),
    [selectedSubAlertKey, alert],
  );
  const currentExtension = useMemo(
    () => currentAlertData.extension as AlertExtensionJson | null,
    [currentAlertData],
  );
  const importantLinks = useMemo(
    () => getImportantLinks(selectedSubAlertKey, alert),
    [selectedSubAlertKey, alert],
  );
  const allLinks = useMemo(
    () => getLinks(selectedSubAlertKey, alert),
    [selectedSubAlertKey, alert],
  );
  const hasOtherLinksMemo = useMemo(
    () => haveOtherLinks(selectedSubAlertKey, alert),
    [selectedSubAlertKey, alert],
  );
  const helpLink = useMemo(() => getHelpLinkForAlert(alert), [alert]);
  const duration = useMemo(() => calculateDuration(alert), [alert.start_time]);
  const expandCollapseText = useMemo(
    () => (isEffectivelyCollapsed ? "expand" : "collapse"),
    [isEffectivelyCollapsed],
  );

  const handleToggleCollapse = useCallback(
    (event: React.MouseEvent<HTMLElement>) => {
      let target = event.target as HTMLElement;
      while (target && target !== event.currentTarget) {
        if (
          target.classList.contains("no-toggle") ||
          target.closest(".no-toggle") ||
          target.tagName === "INPUT" ||
          target.tagName === "BUTTON" ||
          target.tagName === "A" ||
          target.getAttribute("role") === "button" ||
          target.getAttribute("role") === "checkbox"
        ) {
          return;
        }
        target = target.parentElement!;
      }
      setInternalIsCollapsed((prev) => !prev);
    },
    [],
  );
  const handleCheckboxChange = useCallback(
    (event: React.ChangeEvent<HTMLInputElement>) => {
      onCheckChange(event.target.checked);
    },
    [onCheckChange],
  );
  const handleSubAlertChange = useCallback(
    (event: React.ChangeEvent<HTMLInputElement>) => {
      setSelectedSubAlertKey(event.target.value);
    },
    [],
  );
  const handleGroupNameChange = useCallback(
    (event: React.ChangeEvent<HTMLInputElement>) => {
      setGroupNameEditValue(event.target.value);
    },
    [],
  );
  const submitGroupNameChange = useCallback(() => {
    const trimmedName = groupNameEditValue.trim();
    if (trimmedName && trimmedName !== alert.title) {
      annotationActions.submitDirectAnnotationChange?.({
        alertKey: alert.key,
        type: "add",
        change: { group_id: trimmedName },
      });
    } else {
      setGroupNameEditValue(alert.title);
    }
  }, [groupNameEditValue, alert.key, alert.title, annotationActions]);
  const handleGroupNameBlur = useCallback(() => {
    submitGroupNameChange();
  }, [submitGroupNameChange]);
  const handleGroupNameKeyDown = useCallback(
    (event: React.KeyboardEvent<HTMLInputElement>) => {
      if (event.key === "Enter") {
        submitGroupNameChange();
        (event.target as HTMLInputElement).blur();
      } else if (event.key === "Escape") {
        setGroupNameEditValue(alert.title);
        (event.target as HTMLInputElement).blur();
      }
    },
    [submitGroupNameChange, alert.title],
  );
  const handleRemoveBug = useCallback(
    (bugToRemove: Bug) => {
      const change = {
        bugs: [{ id: bugToRemove.id, projectId: bugToRemove.projectId }],
      };
      annotationActions.submitDirectAnnotationChange?.({
        alertKey: alert.key,
        type: "remove",
        change: change,
      });
    },
    [alert.key, annotationActions],
  );
  const handleToggleSnooze = useCallback(() => {
    if (isSnoozed) {
      annotationActions.submitDirectAnnotationChange?.({
        alertKey: alert.key,
        type: "remove",
        change: { snoozeTime: true },
      });
    } else {
      annotationActions.openSnoozeDialog([alert]);
    }
    handleActionMenuClose();
  }, [isSnoozed, alert, annotationActions]);
  const handleUnSnoozeFromInfoRow = useCallback(
    (e: React.MouseEvent) => {
      e.stopPropagation();
      if (isSnoozed) {
        annotationActions.submitDirectAnnotationChange?.({
          alertKey: alert.key,
          type: "remove",
          change: { snoozeTime: true },
        });
      }
    },
    [isSnoozed, alert.key, annotationActions],
  );
  const handleFileBug = useCallback(() => {
    setFileBugDialogOpen(true);
    handleActionMenuClose();
  }, []);
  const handleCloseFileBugDialog = useCallback(
    () => setFileBugDialogOpen(false),
    [],
  );
  const handleLinkBug = useCallback(() => {
    annotationActions.openLinkBugDialog([alert]);
    handleActionMenuClose();
  }, [annotationActions, alert]);
  const handleUngroup = useCallback(() => {
    if (alert.grouped) {
      annotationActions.openUngroupDialog([alert]);
    }
    handleActionMenuClose();
  }, [annotationActions, alert.grouped]);
  const handleComment = useCallback(() => {
    annotationActions.openCommentDialog?.([alert]);
    handleActionMenuClose();
  }, [annotationActions, alert]);
  const stopPropagation = useCallback(
    (e: React.MouseEvent) => e.stopPropagation(),
    [],
  );

  if (!tree) {
    return (
      <Typography color="error" sx={{ p: 1 }}>
        Error: Tree data not available for alert item.
      </Typography>
    );
  }

  const alertRootSx = {
    transition: "opacity .25s, background-color .25s",
    borderBottom: `1px solid ${theme.palette.divider}`,
    opacity: isDimmed ? 0.65 : 1,
    backgroundColor: isDimmed
      ? theme.palette.grey[50]
      : theme.palette.background.paper,
    "&:hover": {
      backgroundColor: isDimmed
        ? theme.palette.grey[100]
        : theme.palette.action.hover,
    },
  };
  const alertTitleBarSx = {
    padding: theme.spacing(0.5, 0.5, 0.5, 0.5),
    position: "relative",
    display: "flex",
    alignItems: "center",
    flexDirection: "row",
    justifyContent: "space-between",
    cursor: "pointer",
    flexWrap: "nowrap",
    gap: theme.spacing(1),
  };
  const alertTitleSectionSx = {
    display: "flex",
    flexDirection: "row",
    alignItems: "center",
    flexWrap: "nowrap",
    gap: theme.spacing(1),
    minWidth: 0,
    flexGrow: 1,
  };
  const alertInfoSx = {
    padding: theme.spacing(1, 2, 1, 2),
    flexGrow: 1,
    minWidth: 0,
    color: theme.palette.text.secondary,
  };
  const alertExpandedSx = {
    borderTop: `1px dotted ${theme.palette.divider}`,
    display: "flex",
    flexDirection: "column",
    paddingTop: theme.spacing(0.5),
  };

  const infoRowSx = {
    display: "flex",
    alignItems: "center",
    justifyContent: "space-between",
    gap: theme.spacing(1.5),
    padding: theme.spacing(0.25, 1, 0.75, 5),
    flexWrap: "nowrap",
    borderTop: `1px solid ${theme.palette.divider}`,
    mt: "-1px",
    bgcolor: isDimmed ? theme.palette.grey[50] : theme.palette.background.paper,
    minHeight: theme.spacing(4),
  };

  const infoRowLeftSectionSx = {
    display: "flex",
    alignItems: "center",
    gap: theme.spacing(1.5),
    flexGrow: 1,
    minWidth: 0,
    overflow: "hidden",
  };

  const bugsSectionSx = {
    display: "flex",
    alignItems: "center",
    gap: theme.spacing(0.5),
    flexShrink: 0,
  };

  const latestCommentSx = {
    color: theme.palette.text.secondary,
    cursor: "pointer",
    flexGrow: 1,
    minWidth: 50,
    "&:hover": {
      textDecoration: "underline",
    },
  };

  const snoozeInfoSx = {
    display: "flex",
    alignItems: "center",
    gap: theme.spacing(0.5),
    color: theme.palette.text.secondary,
    flexShrink: 0,
  };

  const showInfoRow = bugs.length > 0 || isSnoozed || latestComment;

  return (
    <Box sx={alertRootSx}>
      {tree && (
        <FileBugDialog
          alerts={alert.grouped && alert.alerts ? alert.alerts : [alert]}
          tree={tree}
          open={isFileBugDialogOpen}
          onClose={handleCloseFileBugDialog}
          annotationActions={annotationActions}
        />
      )}
      <Box
        sx={alertTitleBarSx}
        onClick={handleToggleCollapse}
        aria-expanded={!isEffectivelyCollapsed}
      >
        <Box sx={alertTitleSectionSx}>
          {!examining && (
            <Checkbox
              className="no-toggle"
              checked={checked}
              onChange={handleCheckboxChange}
              onClick={stopPropagation}
              title="Select alert"
              aria-labelledby={`alert-title-${alert.key}`}
              size="small"
              sx={{ padding: theme.spacing(0.5), mr: 0.5 }}
            />
          )}
          <Box
            sx={{
              fontWeight: "bold",
              display: "flex",
              alignItems: "center",
              flexWrap: "nowrap",
              gap: 0.5,
              overflow: "hidden",
            }}
          >
            {isResolved && (
              <Typography
                component="span"
                sx={{ mr: 0.5, color: "success.main", whiteSpace: "nowrap" }}
              >
                Resolved:
              </Typography>
            )}
            {isSnoozed && !showInfoRow && (
              <Typography
                component="span"
                sx={{ mr: 0.5, color: "text.disabled", whiteSpace: "nowrap" }}
              >
                Snoozed (until {snoozeUntilFormattedTime}):
              </Typography>
            )}
            {hasUngroup ? (
              <>
                {" "}
                <Typography
                  component="span"
                  sx={{ mr: 0.5, whiteSpace: "nowrap" }}
                >
                  Group:
                </Typography>{" "}
                <TextField
                  id={`group-name-${alert.key}`}
                  className="no-toggle"
                  variant="standard"
                  value={groupNameEditValue}
                  onChange={handleGroupNameChange}
                  onBlur={handleGroupNameBlur}
                  onKeyDown={handleGroupNameKeyDown}
                  onClick={stopPropagation}
                  size="small"
                  aria-label={`Group name for ${alert.key}, current value ${groupNameEditValue}`}
                  InputProps={{
                    disableUnderline: true,
                    sx: {
                      fontWeight: "bold",
                      fontSize: "inherit",
                      lineHeight: "inherit",
                      height: "auto",
                    },
                  }}
                  sx={{
                    mr: 0.5,
                    minWidth: "150px",
                    maxWidth: "400px",
                    verticalAlign: "baseline",
                    "& .MuiInputBase-input": { padding: "1px 2px" },
                  }}
                />{" "}
                <Typography
                  component="span"
                  variant="caption"
                  color="textSecondary"
                  sx={{ whiteSpace: "nowrap" }}
                >
                  ({alert.alerts?.length} alerts)
                </Typography>{" "}
              </>
            ) : (
              <Typography
                id={`alert-title-${alert.key}`}
                variant="body2"
                component="h3"
                sx={{
                  display: "inline",
                  fontWeight:
                    bugs.length > 0 || showInfoRow
                      ? theme.typography.fontWeightMedium
                      : theme.typography.fontWeightRegular,
                  mr: 1,
                  whiteSpace: "nowrap",
                  overflow: "hidden",
                  textOverflow: "ellipsis",
                  color: theme.palette.text.primary,
                }}
                title={alert.title}
              >
                {" "}
                {alert.title}{" "}
              </Typography>
            )}
            {helpLink && (
              <Box component="span" sx={{ ml: 1, fontSize: "0.9em" }}>
                (
                <Link
                  href={helpLink}
                  target="_blank"
                  onClick={stopPropagation}
                  className="no-toggle"
                >
                  Help?
                </Link>
                )
              </Box>
            )}
          </Box>
          {bugs.length > 0 && !showInfoRow && (
            <Box
              className="no-toggle"
              sx={{
                ml: 0.5,
                display: "flex",
                alignItems: "center",
                flexWrap: "wrap",
                gap: theme.spacing(0.5),
              }}
              onClick={stopPropagation}
            >
              <Tooltip
                title={bugs.map((b) => `${b.projectId}/${b.id}`).join(", ")}
              >
                <Chip
                  icon={<BugReportIconMui fontSize="small" />}
                  label={bugs.length}
                  size="small"
                  variant="outlined"
                  sx={{ cursor: "default" }}
                />
              </Tooltip>
            </Box>
          )}
        </Box>

        <Box
          sx={{
            display: "flex",
            alignItems: "center",
            flexShrink: 0,
            color: "text.secondary",
            ml: 1,
          }}
          className="no-toggle"
          onClick={stopPropagation}
        >
          <Button
            variant="outlined"
            size="small"
            onClick={(e) => {
              e.stopPropagation();
              handleLinkBug();
            }}
            disabled={annotationActions.isLoading}
            startIcon={<LinkIcon />}
            sx={{
              borderTopRightRadius: 0,
              borderBottomRightRadius: 0,
              minWidth: "90px",
            }}
            className="no-toggle"
          >
            {" "}
            Link Bug{" "}
          </Button>
          <Button
            variant="outlined"
            size="small"
            aria-controls={
              isActionMenuOpen ? "alert-item-action-menu" : undefined
            }
            aria-haspopup="true"
            aria-expanded={isActionMenuOpen ? "true" : undefined}
            onClick={handleActionMenuOpen}
            sx={{
              borderTopLeftRadius: 0,
              borderBottomLeftRadius: 0,
              borderLeft: `1px solid ${theme.palette.divider}`,
              paddingLeft: theme.spacing(0.5),
              paddingRight: theme.spacing(0.5),
              minWidth: theme.spacing(4),
            }}
            className="no-toggle"
            disabled={annotationActions.isLoading}
          >
            {" "}
            <ArrowDropDownIcon />{" "}
          </Button>
          <Menu
            id="alert-item-action-menu"
            anchorEl={actionMenuAnchorEl}
            open={isActionMenuOpen}
            onClose={(e: object, reason: "backdropClick" | "escapeKeyDown") => {
              if ((e as React.MouseEvent)?.stopPropagation)
                (e as React.MouseEvent).stopPropagation();
              handleActionMenuClose();
            }}
            MenuListProps={{
              "aria-labelledby": "alert-item-actions-button",
              dense: true,
            }}
            PaperProps={{ elevation: 2, sx: { minWidth: "180px" } }}
          >
            <MenuItem
              onClick={handleFileBug}
              disabled={annotationActions.isLoading}
            >
              {" "}
              <ListItemIcon>
                <BugReport fontSize="small" />
              </ListItemIcon>{" "}
              <ListItemText>File New Bug</ListItemText>{" "}
            </MenuItem>
            <MenuItem
              onClick={handleToggleSnooze}
              disabled={annotationActions.isLoading}
            >
              {" "}
              <ListItemIcon>
                {isSnoozed ? (
                  <Alarm fontSize="small" />
                ) : (
                  <AlarmOff fontSize="small" />
                )}
              </ListItemIcon>{" "}
              <ListItemText>
                {isSnoozed ? "Unsnooze" : "Snooze Alert"}
              </ListItemText>{" "}
            </MenuItem>
            {hasUngroup && (
              <MenuItem
                onClick={handleUngroup}
                disabled={annotationActions.isLoading}
              >
                {" "}
                <ListItemIcon>
                  <Close fontSize="small" />
                </ListItemIcon>{" "}
                <ListItemText>Ungroup</ListItemText>{" "}
              </MenuItem>
            )}
            <MenuItem onClick={handleComment}>
              {" "}
              <ListItemIcon>
                <QuestionAnswer fontSize="small" />
              </ListItemIcon>{" "}
              <ListItemText>Comment ({numComments})</ListItemText>{" "}
            </MenuItem>
          </Menu>
          <Tooltip title={expandCollapseText + " details"} placement="top">
            <IconButton
              size="small"
              onClick={(e) => {
                e.stopPropagation();
                handleToggleCollapse(e);
              }}
              aria-label={expandCollapseText + " details"}
              className="no-toggle"
              sx={{ color: "text.secondary" }}
            >
              {isEffectivelyCollapsed ? (
                <UnfoldMore fontSize="small" />
              ) : (
                <UnfoldLess fontSize="small" />
              )}
            </IconButton>
          </Tooltip>
        </Box>
      </Box>

      {showInfoRow && (
        <Box sx={infoRowSx}>
          <Box sx={infoRowLeftSectionSx}>
            {bugs.length > 0 && (
              <Box
                sx={bugsSectionSx}
                className="no-toggle"
                onClick={stopPropagation}
              >
                {bugs.map((bug) => (
                  <BugChip
                    key={`${bug.projectId}-${bug.id}`}
                    bug={bug}
                    onRemove={() => handleRemoveBug(bug)}
                    size="small"
                    sx={{ mr: 0.5 }}
                  />
                ))}
              </Box>
            )}
            {latestComment && (
              <Tooltip
                title={latestComment.text || "View comment details"}
                placement="top-start"
              >
                <Typography
                  variant="caption"
                  noWrap
                  onClick={(e) => {
                    e.stopPropagation();
                    handleComment();
                  }}
                  sx={{
                    ...latestCommentSx,
                    display: "flex",
                    alignItems: "center",
                    minWidth: 0, // For ellipsis in flex child
                  }}
                >
                  <CommentIcon
                    fontSize="inherit"
                    sx={{
                      mr: 0.5,
                      color: theme.palette.action.active,
                      verticalAlign: "middle",
                      flexShrink: 0,
                    }}
                  />
                  <Box
                    component="span"
                    sx={{
                      overflow: "hidden",
                      textOverflow: "ellipsis",
                      whiteSpace: "nowrap",
                    }}
                  >
                    {latestComment.text}
                  </Box>
                </Typography>
              </Tooltip>
            )}
          </Box>

          {isSnoozed && (
            <Box
              sx={snoozeInfoSx}
              className="no-toggle"
              onClick={stopPropagation}
            >
              <SnoozeIcon
                fontSize="inherit"
                sx={{ color: theme.palette.action.active, mr: 0.5 }}
              />
              <Typography variant="caption">
                Snoozed until: {snoozeUntilFormattedTime}
              </Typography>
              <Button
                variant="outlined"
                size="small"
                onClick={handleUnSnoozeFromInfoRow}
                aria-label="Unsnooze alert"
                sx={{
                  ml: 1,
                  textTransform: "none",
                  py: 0,
                  px: 0.5,
                  lineHeight: "normal",
                }} // Dense button
                disabled={annotationActions.isLoading}
                className="no-toggle"
              >
                Unsnooze
              </Button>
            </Box>
          )}
        </Box>
      )}

      <Collapse in={!isEffectivelyCollapsed} timeout="auto" unmountOnExit>
        <Box sx={alertExpandedSx}>
          <Box sx={alertInfoSx}>
            {hasUngroup && alert.alerts && alert.alerts.length > 0 && (
              <Box
                sx={{
                  borderBottom: `1px solid ${theme.palette.divider}`,
                  mb: 1,
                }}
              >
                {" "}
                <RadioGroup
                  row
                  value={selectedSubAlertKey}
                  onChange={handleSubAlertChange}
                  sx={{
                    fontSize: "0.8em",
                    maxHeight: "80px",
                    overflowY: "auto",
                    padding: theme.spacing(0.5, 0),
                  }}
                >
                  {" "}
                  <FormControlLabel
                    value=""
                    control={<Radio size="small" sx={{ py: 0.25 }} />}
                    label="Merged alert view"
                  />{" "}
                  {alert.alerts.map((subalert) => (
                    <FormControlLabel
                      key={subalert.key}
                      value={subalert.key}
                      control={<Radio size="small" sx={{ py: 0.25 }} />}
                      label={
                        subalert.title ||
                        `Alert ${subalert.key.substring(0, 6)}`
                      }
                      sx={{ mr: 1 }}
                      title={subalert.title}
                    />
                  ))}{" "}
                </RadioGroup>{" "}
              </Box>
            )}
            {importantLinks.length > 0 && (
              <Box sx={{ margin: theme.spacing(0.5, 0) }}>
                {" "}
                <Typography
                  component="span"
                  sx={{ mr: 1, fontWeight: 500, fontSize: "0.875rem" }}
                >
                  Useful Links:
                </Typography>{" "}
                {importantLinks.map((link, index) => (
                  <React.Fragment key={link.href + index}>
                    {" "}
                    <Link
                      sx={{ ml: 0.5, mr: 0.5, fontSize: "0.875rem" }}
                      target="_blank"
                      href={link.href}
                      rel="noopener noreferrer"
                    >
                      {link.title || "link"}
                    </Link>{" "}
                    {index < importantLinks.length - 1 && " | "}{" "}
                  </React.Fragment>
                ))}{" "}
                {hasOtherLinksMemo && (
                  <details
                    style={{ fontSize: "0.9em", marginTop: theme.spacing(0.5) }}
                  >
                    {" "}
                    <summary
                      style={{ cursor: "pointer", display: "inline-block" }}
                    >
                      Show all links ({allLinks.length})
                    </summary>{" "}
                    <Box
                      sx={{
                        fontSize: "8pt",
                        margin: theme.spacing(0.5, 0, 0.5, 1),
                      }}
                    >
                      {" "}
                      {allLinks.map((link) => (
                        <Box key={link.href + "_all"} sx={{ mb: 0.5 }}>
                          {" "}
                          <Link
                            sx={{ mr: 0.5 }}
                            target="_blank"
                            href={link.href}
                            rel="noopener noreferrer"
                          >
                            {link.title || link.href}
                          </Link>{" "}
                        </Box>
                      ))}{" "}
                    </Box>{" "}
                  </details>
                )}{" "}
              </Box>
            )}
            <ExtensionBuildFailure
              tree={tree?.name || ""}
              type={currentAlertData?.type}
              bugs={bugs}
              extension={currentExtension}
            />
          </Box>
        </Box>
      </Collapse>
    </Box>
  );
};
