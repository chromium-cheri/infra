// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React, { useMemo } from "react";
import {
  Box,
  Typography,
  Link as MuiLink,
  CircularProgress,
  Alert,
  Tooltip,
  useTheme,
} from "@mui/material";
import { useQuery } from "react-query";
import { DateTime } from "luxon";

import { TreeJson } from "./server_json";
import { LinkifiedText } from "./components/linkified_text";

// --- Define expected legacy API response structure ---
interface LegacyStatusResponse {
  general_state: string;
  message: string;
  username: string;
  date: string; // Expected format: "YYYY-MM-DD HH:mm:ss" (assumed GMT/UTC)
}

// --- Status App Mapping (from TreeStatusBehavior) ---
// In theory we should use the new service directly, but this is all
// legacy and not worht the time to make it work.
const StatusApps: Record<string, string> = {
  android: "https://chromium-status.appspot.com/",
  chromium: "https://chromium-status.appspot.com",
  chromeos: "https://chromiumos-status.appspot.com",
  dart: "https://dart-status.appspot.com/",
  fuchsia: "https://fuchsia-stem-status.appspot.com/",
  infra: "https://infra-status.appspot.com/",
  "v8-roll": "https://v8-roll.appspot.com/",
  v8: "https://v8-status.appspot.com/",
  webrtc: "https://webrtc-status.appspot.com/",
};

// Helper to ensure consistent trailing slash
const ensureTrailingSlash = (url: string | undefined): string | undefined => {
  if (url && !url.endsWith("/")) {
    return url + "/";
  }
  return url;
};

// --- Component Props ---
interface LegacyTreeStatusDisplayProps {
  tree: TreeJson | null;
}

/**
 * Displays tree status fetched from a legacy SoM endpoint,
 * replicating the behavior of the old som-tree-status Polymer component.
 */
export const LegacyTreeStatusDisplay = ({
  tree,
}: LegacyTreeStatusDisplayProps) => {
  const theme = useTheme();
  const treeName = tree?.name;

  // --- Determine Status App URL and if Fetching is Enabled ---
  const statusAppUrlBase = useMemo(() => {
    if (!treeName || !(treeName in StatusApps)) {
      return null;
    }
    return ensureTrailingSlash(StatusApps[treeName]);
  }, [treeName]);

  const isEnabled = !!statusAppUrlBase;

  const legacyStatusFetcher = async (): Promise<LegacyStatusResponse> => {
    if (!isEnabled || !statusAppUrlBase) {
      throw new Error(
        "Status fetching is not enabled or configured for this tree.",
      );
    }
    const apiUrl = `${statusAppUrlBase}current?format=json`;
    const response = await fetch(apiUrl);
    if (!response.ok) {
      let errorBody = `Failed to fetch legacy status (${response.status} ${response.statusText}) from ${apiUrl}`;
      try {
        const errorData = await response.json();
        errorBody += ` - ${JSON.stringify(errorData)}`;
      } catch (e) {
        /* Ignore */
      }
      throw new Error(errorBody);
    }
    const data = await response.json();
    return data as LegacyStatusResponse;
  };

  const {
    data: statusData,
    isLoading,
    isError,
    error,
  } = useQuery<LegacyStatusResponse, Error>(
    ["legacyTreeStatus", treeName],
    legacyStatusFetcher,
    { enabled: isEnabled, staleTime: 60 * 1000, retry: 1 },
  );

  // --- Process Data for Display ---
  const displayStatusUrlBase = useMemo(
    () => (treeName ? (StatusApps[treeName] ?? "#") : "#"),
    [treeName],
  );

  const usernamePart = useMemo(() => {
    const email = statusData?.username;
    if (!email) return "Unknown";
    const cutoff = email.indexOf("@");
    return cutoff < 0 ? email : email.substring(0, cutoff);
  }, [statusData?.username]);

  const statusClass = statusData?.general_state?.toLowerCase() || "unknown";

  const dateTimeInfo = useMemo(() => {
    if (!statusData?.date) {
      return { relative: "Unknown", tooltip: "Date missing", isValid: false };
    }
    try {
      const dt = DateTime.fromSQL(statusData.date, { zone: "utc" });

      if (!dt.isValid) {
        console.warn(
          "Luxon failed to parse date:",
          statusData.date,
          dt.invalidReason,
          dt.invalidExplanation,
        );
        return {
          relative: "Invalid Date",
          tooltip: `Original: ${statusData.date} GMT`,
          isValid: false,
        };
      }

      const relative = dt.toRelative() ?? "just now";
      const formatString = "MMM d, yyyy, h:mm:ss a ZZZZ";

      // FIX: Set tooltip text color to be light for dark tooltips
      const tooltipTextColor = theme.palette.common.white;

      const tooltipContent = (
        <Box sx={{ textAlign: "left", p: 0.5 }}>
          <Typography
            variant="caption"
            display="block"
            sx={{ color: tooltipTextColor }}
          >
            Local: {dt.toLocal().toFormat(formatString)}
          </Typography>
          <Typography
            variant="caption"
            display="block"
            sx={{ color: tooltipTextColor }}
          >
            GMT: {dt.toUTC().toFormat(formatString)}
          </Typography>
          <Typography
            variant="caption"
            display="block"
            sx={{ color: tooltipTextColor }}
          >
            PST: {dt.setZone("America/Los_Angeles").toFormat(formatString)}
          </Typography>
        </Box>
      );

      return { relative, tooltip: tooltipContent, isValid: true };
    } catch (e) {
      console.error("Error processing date with Luxon:", e);
      return {
        relative: "Error Processing Date",
        tooltip: `Original: ${statusData.date} GMT`,
        isValid: false,
      };
    }
  }, [statusData?.date, theme.palette.common.white]);

  // --- Render Logic ---

  if (!tree) {
    return null;
  }
  if (!isEnabled) {
    return (
      <Alert severity="info" sx={{ m: 1 }}>
        Status reporting is not configured for {tree.display_name || treeName}.
      </Alert>
    );
  }

  return (
    <Box sx={{ width: "100%" }}>
      {" "}
      {/* Ensure it takes available width if used in flex containers */}
      {isLoading && (
        <CircularProgress
          size={24}
          sx={{ display: "block", mx: "auto", my: 1 }}
        />
      )}
      {isError && !isLoading && (
        <Alert severity="error" sx={{ m: 1 }}>
          Error fetching tree status from{" "}
          <MuiLink
            href={displayStatusUrlBase}
            target="_blank"
            rel="noopener noreferrer"
            sx={{ color: "inherit", fontWeight: "bold" }}
          >
            {displayStatusUrlBase}
          </MuiLink>
          : {error instanceof Error ? error.message : String(error)}
        </Alert>
      )}
      {!isLoading && !isError && statusData && (
        // Using MUI Alert's severity prop for consistent styling based on status
        <Alert
          severity={
            statusClass === "open"
              ? "success"
              : statusClass === "closed"
                ? "error"
                : "info"
          }
        >
          <Box sx={{ fontWeight: "bold" }}>Tree status ({statusClass})</Box>
          <LinkifiedText text={statusData.message || "No message"} />
          <Box>
            {" by "}
            <MuiLink
              href={`http://who/${statusData.username || ""}`}
              sx={{ color: "inherit", fontWeight: "bold" }}
              target="_blank"
              rel="noopener noreferrer"
            >
              {usernamePart}
            </MuiLink>{" "}
            <Tooltip title={dateTimeInfo.tooltip} arrow placement="bottom">
              <Box
                component="span"
                sx={{
                  textDecoration: dateTimeInfo.isValid
                    ? "underline dotted"
                    : "none",
                  cursor: dateTimeInfo.isValid ? "help" : "default",
                }}
              >
                {dateTimeInfo.relative}
              </Box>
            </Tooltip>
            {" ("}
            <MuiLink
              href={displayStatusUrlBase}
              target="_blank"
              rel="noopener noreferrer"
              sx={{ color: "inherit" }}
            >
              More
            </MuiLink>
            {")"}
          </Box>
        </Alert>
      )}
    </Box>
  );
};
