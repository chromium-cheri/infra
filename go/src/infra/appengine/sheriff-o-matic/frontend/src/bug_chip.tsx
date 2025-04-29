// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React from "react";
import { Chip, Tooltip, CircularProgress, useTheme } from "@mui/material";
import CloseIcon from "@mui/icons-material/Close";
import { useQuery } from "react-query";

// Assuming obtainAuthState and gapi types are correctly set up globally or imported
import { obtainAuthState } from "./auth_state";

// Constants for Google Issue Tracker API
const GOOGLE_ISSUE_TRACKER_API_ROOT =
  "https://issuetracker.corp.googleapis.com";
const GOOGLE_ISSUE_TRACKER_DISCOVERY_PATH = "/$discovery/rest";
const API_VERSION = "v3";

// --- Type Definitions ---
interface Bug {
  id: string;
  projectId: string;
  summary?: string;
  status?: string;
}

export interface BugChipProps {
  bug: Bug;
  onRemove: () => void;
  sx?: object;
  size?: "small" | "medium";
}

interface IssueState {
  title: string;
  status: string;
  severity?: string;
}
interface IssueTrackerIssue {
  issueId?: string;
  issueState?: IssueState;
}

export const BugChip = ({
  bug,
  onRemove,
  sx,
  size = "small",
}: BugChipProps) => {
  const theme = useTheme();

  const isGoogleIssueTrackerBug =
    bug.projectId === "b" || bug.projectId === "chromium";

  const bugURL = isGoogleIssueTrackerBug
    ? `https://issuetracker.google.com/issues/${bug.id}`
    : `#`;

  const bugLabel = isGoogleIssueTrackerBug
    ? `b/${bug.id}`
    : `${bug.projectId}/${bug.id}`;

  const {
    data: issueTrackerData,
    error: fetchError,
    isLoading: isLoadingIssueData,
  } = useQuery(
    ["issuetracker", "getIssue", bug.id],
    async () => {
      const authState = await obtainAuthState();
      const gapiInstance = (window as any).gapi;

      if (!gapiInstance || !gapiInstance.client) {
        console.error("GAPI client not available.");
        throw new Error("GAPI client not available.");
      }

      gapiInstance.client.setToken({ access_token: authState.accessToken });

      if (!gapiInstance.client.corp_issuetracker) {
        await gapiInstance.client.load(
          GOOGLE_ISSUE_TRACKER_API_ROOT + GOOGLE_ISSUE_TRACKER_DISCOVERY_PATH,
          API_VERSION,
        );
      }
      const request = (gapiInstance.client as any).corp_issuetracker.issues.get(
        { issueId: bug.id },
      );
      return request;
    },
    {
      enabled: isGoogleIssueTrackerBug,
      staleTime: 5 * 60 * 1000,
      select: (gapiResponse: any) =>
        gapiResponse?.result as IssueTrackerIssue | null,
    },
  );

  const issueState = issueTrackerData?.issueState;

  let tooltipTitle = "";
  if (isGoogleIssueTrackerBug) {
    if (isLoadingIssueData) {
      tooltipTitle = "Loading details...";
    } else if (fetchError) {
      tooltipTitle = `Error loading details for b/${bug.id}`;
      console.error(tooltipTitle, fetchError);
    } else if (issueState) {
      tooltipTitle = `${issueState.title || "No title"} (${issueState.status || "No status"})`;
    } else {
      tooltipTitle = `Details for b/${bug.id}`;
    }
  } else {
    if (bug.summary || bug.status) {
      tooltipTitle = `${bug.summary || "No summary"} (${bug.status || "No status"})`;
    } else {
      tooltipTitle = `Details for ${bug.projectId}/${bug.id}`;
    }
  }

  const handleChipClick = (event: React.MouseEvent<HTMLAnchorElement>) => {
    const target = event.target as HTMLElement;
    if (target.closest(".MuiChip-deleteIcon")) {
      event.preventDefault();
    }
    if (bugURL === "#") {
      event.preventDefault();
    }
  };

  const isClickableChip = bugURL !== "#";

  return (
    <Tooltip title={tooltipTitle} arrow placement="top">
      <Chip
        icon={
          isLoadingIssueData && isGoogleIssueTrackerBug ? (
            <CircularProgress
              size={14}
              sx={{ color: "inherit", marginLeft: "5px" }}
            />
          ) : undefined
        }
        variant="outlined"
        label={bugLabel}
        onClick={isClickableChip ? handleChipClick : undefined}
        href={isClickableChip ? bugURL : undefined}
        component={isClickableChip ? "a" : "div"}
        target={isClickableChip ? "_blank" : undefined}
        rel={isClickableChip ? "noopener noreferrer" : undefined}
        size={size}
        clickable={isClickableChip}
        onDelete={onRemove}
        deleteIcon={<CloseIcon sx={{ fontSize: "1rem" }} />}
        sx={{
          cursor: isClickableChip ? "pointer" : "default",
          "& .MuiChip-label": {
            fontSize: "0.8125rem", // 13px
          },
          "& .MuiChip-deleteIcon": {
            fontSize: "1rem", // 16px
            color: theme.palette.text.secondary,
            "&:hover": {
              color: theme.palette.text.primary,
            },
          },
          ...sx,
        }}
        className="no-toggle"
      />
    </Tooltip>
  );
};
