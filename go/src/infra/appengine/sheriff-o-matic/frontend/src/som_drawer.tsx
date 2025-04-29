// src/components/SomDrawer.tsx

import React, { useState, useEffect, useMemo } from "react";
import {
  List,
  ListItem,
  ListItemButton,
  ListItemIcon,
  ListItemText,
  Collapse,
  Typography,
  Checkbox,
  FormControlLabel,
  Link as MuiLink,
  Box,
  CircularProgress,
  Divider,
  useTheme,
  Alert,
} from "@mui/material";
import {
  Folder as FolderIcon,
  HelpOutline as HelpIcon,
  Settings as SettingsIcon,
  ExpandLess,
  ExpandMore,
  Link as LinkIconMui,
  PhoneInTalk as PhoneIcon,
  ErrorOutline as ErrorIcon,
} from "@mui/icons-material";
import { TreeJson } from "./server_json";
import { LegacyTreeStatusDisplay } from "./legacy_tree_status_display";

// --- Data Types ---

export interface StaticPageData {
  name?: string;
  displayText: string;
  pageId?: string;
}

interface RotationInfo {
  name: string;
  url: string;
  isTrooper?: boolean;
}

interface OnCallItem {
  name: string;
  people: string;
  isTrooper: boolean;
  isLoading: boolean;
  error?: string;
}

export interface SomSettings {
  collapseByDefault: boolean;
  defaultTree: string | null;
}

// --- Hardcoded Data ---
const ROTATIONS: Record<string, RotationInfo[]> = {
  android: [
    {
      name: "Android Sheriff",
      url: "https://chrome-ops-rotation-proxy.appspot.com/current/oncallator:chrome-android-sheriff",
    },
  ],
  chromeos: [
    {
      name: "Infra Triage (West)",
      url: "https://chrome-ops-rotation-proxy.appspot.com/current/oncallator:chromeos-infra-triage",
    },
    {
      name: "Infra Triage (East)",
      url: "https://chrome-ops-rotation-proxy.appspot.com/current/oncallator:cros-infra-triage-apac",
    },
    {
      name: "Sheriff (West)",
      url: "https://chrome-ops-rotation-proxy.appspot.com/current/oncallator:chromeos-sheriffs-west",
    },
    {
      name: "Sheriff (East)",
      url: "https://chrome-ops-rotation-proxy.appspot.com/current/oncallator:chromeos-sheriffs-east",
    },
    {
      name: "Gardener (APAC)",
      url: "https://chrome-ops-rotation-proxy.appspot.com/current/oncallator:chromeos-apac-gardeners",
    },
  ],
  chromium: [
    {
      name: "Chromium Sheriff",
      url: "https://chrome-ops-rotation-proxy.appspot.com/current/oncallator:chrome-build-sheriff",
    },
  ],
  chrome_browser_release: [
    {
      name: "Chrome Branch Sheriff",
      url: "https://chrome-ops-rotation-proxy.appspot.com/current/oncallator:chrome-branch-sheriff",
    },
  ],
  "chromium.perf": [
    {
      name: "Chromium Perf Sheriff",
      url: "https://chrome-ops-rotation-proxy.appspot.com/current/grotation:chromium-perf-bot-sheriff",
    },
  ],
  fuchsia: [
    {
      name: "Fuchsia Build Gardener",
      url: "https://chrome-ops-rotation-proxy.appspot.com/current/oncallator:fuchsia-build-gardener",
    },
  ],
};
const TROOPER_ROTATION: RotationInfo = {
  name: "Trooper",
  url: "https://chrome-ops-rotation-proxy.appspot.com/current/oncallator:chrome-ops-client-infra",
  isTrooper: true,
};

// --- Component Props ---
export interface SomDrawerProps {
  trees: Record<string, TreeJson> | null | undefined;
  staticPages: Record<string, StaticPageData> | null | undefined;
  tree: TreeJson | null | undefined;
  settings: SomSettings;
  path: string;
  onPathChange: (newPath: string) => void;
  onSettingsChange: (newSettings: Partial<SomSettings>) => void;
  open: boolean;
  onClose: () => void;
  drawerWidth?: number;
}

// --- Helper: Tree Status Display Logic ---
const TreeStatusDisplayForDrawer = ({
  tree,
}: {
  tree: TreeJson | null | undefined;
}) => {
  const [showInstructionalAlert, setShowInstructionalAlert] = useState(true);
  const handleDismissInstructionalAlert = () =>
    setShowInstructionalAlert(false);

  if (!tree) return null;

  const treeName = tree.name;
  const isChromeOS = treeName === "chromeos";
  const helpLink = "/help-som";
  const displayName = tree.display_name;

  return (
    <Box
      sx={{
        p: 2,
        borderBottom: (theme) => `1px solid ${theme.palette.divider}`,
      }}
    >
      <LegacyTreeStatusDisplay tree={tree} />
      {showInstructionalAlert && (
        <Alert
          severity="info"
          sx={{ mt: 1, ".MuiAlert-message": { typography: "body2" } }}
          onClose={handleDismissInstructionalAlert}
        >
          <Typography variant="body2">
            Start at the top and try to clear all the alerts. For additional
            guidance, see:{" "}
            {helpLink ? (
              <MuiLink
                href={helpLink}
                target="_blank"
                rel="noopener noreferrer"
              >
                {displayName || "Tree"} Help
              </MuiLink>
            ) : (
              <MuiLink
                href="/help-som"
                target="_blank"
                rel="noopener noreferrer"
              >
                The Help Page
              </MuiLink>
            )}
          </Typography>
          {isChromeOS && (
            <Typography variant="body2" sx={{ mt: 0.5 }}>
              Additional Resources:{" "}
              <MuiLink
                href="http://go/greenness-dashboard"
                target="_blank"
                rel="noopener noreferrer"
              >
                Greenness Dashboard
              </MuiLink>{" "}
              <MuiLink
                href="http://go/cros-cq-status"
                target="_blank"
                rel="noopener noreferrer"
              >
                CQ Status Dashboard
              </MuiLink>
            </Typography>
          )}
        </Alert>
      )}
    </Box>
  );
};

// --- React Component ---
export const SomDrawer: React.FC<SomDrawerProps> = ({
  trees,
  staticPages,
  tree,
  settings,
  path,
  onPathChange,
  onSettingsChange,
}) => {
  const theme = useTheme();
  const [openSections, setOpenSections] = useState({
    trees: true,
    help: true,
    onCall: true,
    settings: true,
  });
  const [currentOnCalls, setCurrentOnCalls] = useState<OnCallItem[]>([]);

  // Dismissible alert states for global messages are removed from here

  const treesList = useMemo(() => (trees ? Object.values(trees) : []), [trees]);
  const staticPageList = useMemo(() => {
    if (!staticPages) return [];
    return Object.entries(staticPages).map(([key, pageData]) => ({
      ...pageData,
      name: key,
    }));
  }, [staticPages]);

  const handleToggleSection = (section: keyof typeof openSections) =>
    setOpenSections((prev) => ({ ...prev, [section]: !prev[section] }));
  const handleSelectItem = (itemPath: string, isTree: boolean = false) => {
    onPathChange(`/${itemPath}`);
    if (isTree && itemPath) {
      onSettingsChange({ defaultTree: itemPath });
    }
  };
  const handleSettingsCheckboxChange = (
    event: React.ChangeEvent<HTMLInputElement>,
  ) => onSettingsChange({ collapseByDefault: event.target.checked });

  useEffect(() => {
    if (path === "/" && settings.defaultTree && trees?.[settings.defaultTree]) {
      onPathChange(`/${settings.defaultTree}`);
    }
  }, [path, settings.defaultTree, trees, onPathChange]);
  useEffect(() => {
    let isMounted = true;
    const rotationsForTree: RotationInfo[] = [];
    if (tree?.name && ROTATIONS[tree.name]) {
      rotationsForTree.push(...ROTATIONS[tree.name]);
    }
    rotationsForTree.unshift(TROOPER_ROTATION);
    const initialOnCalls: OnCallItem[] = rotationsForTree.map((r) => ({
      name: r.name,
      people: "Loading...",
      isTrooper: !!r.isTrooper,
      isLoading: true,
      error: undefined,
    }));
    setCurrentOnCalls(initialOnCalls);
    rotationsForTree.forEach((rotation, index) => {
      fetch(rotation.url)
        .then((response) => {
          if (!response.ok)
            throw new Error(`HTTP error! status: ${response.status}`);
          return response.json();
        })
        .then((data) => {
          if (isMounted) {
            setCurrentOnCalls((prev) => {
              const u = [...prev];
              if (u[index]) {
                u[index] = {
                  ...u[index],
                  people: data.emails?.join(", ") || "No emails found",
                  isLoading: false,
                  error: undefined,
                };
              }
              return u;
            });
          }
        })
        .catch((error) => {
          console.error(`Failed to fetch ${rotation.name}:`, error);
          if (isMounted) {
            setCurrentOnCalls((prev) => {
              const u = [...prev];
              if (u[index]) {
                u[index] = {
                  ...u[index],
                  people: "Error loading",
                  isLoading: false,
                  error: error.message || "Unknown error",
                };
              }
              return u;
            });
          }
        });
    });
    return () => {
      isMounted = false;
    };
  }, [tree]);

  const renderSectionHeader = (
    sectionKey: keyof typeof openSections,
    icon: React.ReactNode,
    title: string,
  ) => (
    <ListItemButton
      onClick={() => handleToggleSection(sectionKey)}
      sx={{ py: 1.5 }}
    >
      {" "}
      <ListItemIcon
        sx={{ minWidth: theme.spacing(5), color: theme.palette.text.secondary }}
      >
        {icon}
      </ListItemIcon>{" "}
      <ListItemText
        primary={title}
        primaryTypographyProps={{
          variant: "subtitle1",
          fontWeight: theme.typography.fontWeightMedium,
          color: theme.palette.text.primary,
        }}
      />{" "}
      {openSections[sectionKey] ? (
        <ExpandLess sx={{ color: theme.palette.text.secondary }} />
      ) : (
        <ExpandMore sx={{ color: theme.palette.text.secondary }} />
      )}{" "}
    </ListItemButton>
  );
  const renderMenuItem = (
    key: string,
    text: string,
    pathValue: string,
    isTree: boolean = false,
  ) => (
    <ListItemButton
      key={key}
      sx={{ pl: theme.spacing(5) }}
      onClick={() => handleSelectItem(pathValue, isTree)}
      selected={path === `/${pathValue}`}
    >
      {" "}
      <ListItemText
        primary={text}
        primaryTypographyProps={{
          variant: "body2",
          color: theme.palette.text.primary,
        }}
      />{" "}
    </ListItemButton>
  );
  const renderExternalLinkItem = (key: string, text: string, href: string) => (
    <ListItemButton
      key={key}
      sx={{ pl: theme.spacing(2) }}
      component="a"
      href={href}
      target="_blank"
      rel="noopener noreferrer"
    >
      {" "}
      <ListItemIcon
        sx={{ minWidth: theme.spacing(5), color: theme.palette.text.secondary }}
      >
        <LinkIconMui fontSize="small" />
      </ListItemIcon>{" "}
      <ListItemText
        primary={text}
        primaryTypographyProps={{
          variant: "body2",
          color: theme.palette.text.primary,
        }}
      />{" "}
    </ListItemButton>
  );

  return (
    <Box sx={{ display: "flex", flexDirection: "column", height: "100%" }}>
      {tree && <TreeStatusDisplayForDrawer tree={tree} />}

      {/* Scrollable Navigation List Area */}
      <Box
        sx={{
          flexGrow: 1,
          overflowY: "auto",
          overflowX: "hidden",
          pt: !tree ? 1 : 0,
        }}
      >
        {/* Content starts immediately if tree status is shown, else small top padding */}
        <List disablePadding>
          {renderSectionHeader(
            "trees",
            <FolderIcon fontSize="medium" />,
            "Trees",
          )}
          <Collapse in={openSections.trees} timeout="auto" unmountOnExit>
            <List component="div" disablePadding>
              {treesList.length > 0 ? (
                treesList.map((t) =>
                  renderMenuItem(t.name, t.display_name, t.name, true),
                )
              ) : (
                <ListItem sx={{ pl: theme.spacing(5) }}>
                  <ListItemText
                    secondary="No trees available."
                    secondaryTypographyProps={{
                      variant: "body2",
                      color: "text.secondary",
                    }}
                  />
                </ListItem>
              )}
            </List>
          </Collapse>
          <Divider sx={{ my: 1 }} />

          {renderSectionHeader(
            "help",
            <HelpIcon fontSize="medium" />,
            "Useful Links",
          )}
          <Collapse in={openSections.help} timeout="auto" unmountOnExit>
            <List component="div" disablePadding>
              {staticPageList.map((page) =>
                renderMenuItem(
                  page.name || page.pageId || page.displayText,
                  page.displayText,
                  page.name || page.pageId || "",
                ),
              )}
              {renderExternalLinkItem(
                "luci-analysis",
                "LUCI Analysis",
                "https://luci-analysis.appspot.com",
              )}
              {renderExternalLinkItem(
                "rotation-calendars",
                "Rotation Calendars",
                "https://goto.google.com/chromecals",
              )}
            </List>
          </Collapse>
          <Divider sx={{ my: 1 }} />

          {renderSectionHeader(
            "onCall",
            <PhoneIcon fontSize="medium" />,
            "Current On Calls",
          )}
          <Collapse in={openSections.onCall} timeout="auto" unmountOnExit>
            <List component="div" disablePadding sx={{ px: theme.spacing(2) }}>
              {currentOnCalls.length > 0 ? (
                currentOnCalls.map((rotation, index) => (
                  <ListItem
                    key={index}
                    sx={{
                      display: "flex",
                      flexDirection: "column",
                      alignItems: "flex-start",
                      py: 0.75,
                      mb: 0.5,
                    }}
                  >
                    <Typography
                      variant="body2"
                      sx={{
                        fontWeight: theme.typography.fontWeightMedium,
                        color: theme.palette.text.primary,
                        display: "flex",
                        alignItems: "center",
                      }}
                    >
                      {" "}
                      {rotation.name}{" "}
                      {rotation.isTrooper && (
                        <MuiLink
                          href="https://goto.google.com/bugatrooper"
                          target="_blank"
                          rel="noopener"
                          variant="caption"
                          sx={{
                            ml: 0.5,
                            color: theme.palette.primary.main,
                            lineHeight: "inherit",
                          }}
                        >
                          {" "}
                          (go/bugatrooper){" "}
                        </MuiLink>
                      )}{" "}
                    </Typography>
                    <Box
                      sx={{ display: "flex", alignItems: "center", mt: 0.25 }}
                    >
                      {" "}
                      {rotation.isLoading ? (
                        <CircularProgress
                          size={14}
                          sx={{ mr: 1, color: theme.palette.text.secondary }}
                        />
                      ) : rotation.error ? (
                        <ErrorIcon
                          fontSize="small"
                          color="error"
                          sx={{ mr: 1 }}
                        />
                      ) : null}{" "}
                      <Typography
                        variant="body2"
                        color={rotation.error ? "error" : "text.secondary"}
                      >
                        {" "}
                        {rotation.people}{" "}
                      </Typography>{" "}
                    </Box>
                  </ListItem>
                ))
              ) : (
                <ListItem sx={{ pl: theme.spacing(2) }}>
                  <ListItemText
                    secondary="No rotations for this tree."
                    secondaryTypographyProps={{
                      variant: "body2",
                      color: "text.secondary",
                    }}
                  />
                </ListItem>
              )}
            </List>
          </Collapse>
          <Divider sx={{ my: 1 }} />

          {renderSectionHeader(
            "settings",
            <SettingsIcon fontSize="medium" />,
            "Settings",
          )}
          <Collapse in={openSections.settings} timeout="auto" unmountOnExit>
            <Box sx={{ pl: theme.spacing(5), py: 1 }}>
              <FormControlLabel
                control={
                  <Checkbox
                    checked={settings.collapseByDefault}
                    onChange={handleSettingsCheckboxChange}
                    size="small"
                    sx={{
                      color: theme.palette.text.secondary,
                      "&.Mui-checked": { color: theme.palette.primary.main },
                    }}
                  />
                }
                label={
                  <Typography variant="body2" color="text.primary">
                    {" "}
                    Collapse alerts by default{" "}
                  </Typography>
                }
              />
            </Box>
          </Collapse>
        </List>
        <Box sx={{ height: theme.spacing(7.5) }} />
      </Box>
    </Box>
  );
};
