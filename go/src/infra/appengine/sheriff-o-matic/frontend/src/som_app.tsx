// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React, { useState, useEffect, useMemo, useCallback } from "react";
import {
  BrowserRouter,
  Switch,
  Route,
  Link as RouterLink,
  Redirect,
  useLocation,
  useHistory,
} from "react-router-dom";
import {
  AppBar,
  Toolbar,
  IconButton,
  Typography,
  Box,
  Drawer,
  CircularProgress,
  CssBaseline,
  ThemeProvider,
  Alert,
  Link as MuiLink,
  Divider,
  useTheme,
} from "@mui/material";
import MenuIcon from "@mui/icons-material/Menu";
import RefreshIcon from "@mui/icons-material/Refresh";
import WarningAmberIcon from "@mui/icons-material/WarningAmber"; // For Staging Alert
import InfoOutlinedIcon from "@mui/icons-material/InfoOutlined"; // For LUCI Alert

import {
  QueryClientProvider,
  useQueryClient,
  useIsFetching,
} from "react-query";

import { AlertView } from "./alert_view";
import { queryClient, TreeJson } from "./server_json";
import { SomDrawer, SomSettings, StaticPageData } from "./som_drawer";
import { HelpPage } from "./help_page";
import { LegacyTreeStatusDisplay } from "./legacy_tree_status_display";

import { theme as appThemeInstance } from "./theme";

const AllStatusView = ({ trees }: { trees: Record<string, TreeJson> }) => (
  <Box sx={{ p: 2 }}>
    {" "}
    <Typography variant="h4" gutterBottom>
      All Tree Status
    </Typography>{" "}
    <Typography variant="body1">
      Status for {Object.keys(trees).length} trees...
    </Typography>{" "}
    {Object.values(trees).map((tree) => (
      <Box key={tree.name} sx={{ my: 1, p: 1, border: "1px solid #eee" }}>
        {" "}
        <Typography variant="h6" sx={{ fontSize: "1rem" }}>
          {tree.display_name}
        </Typography>{" "}
        <LegacyTreeStatusDisplay tree={tree} />{" "}
      </Box>
    ))}{" "}
  </Box>
);
const LoginInfo = ({
  user,
  logoutUrl,
}: {
  user?: string;
  logoutUrl?: string;
}) => {
  return (
    <Box
      sx={{ display: "flex", alignItems: "center", textAlign: "right", mr: 1 }}
    >
      {" "}
      {user ? (
        <>
          {" "}
          <Typography
            variant="body2"
            sx={{ mr: 1, color: appThemeInstance.palette.text.primary }}
          >
            {" "}
            {user}{" "}
          </Typography>{" "}
          {logoutUrl && (
            <MuiLink
              href={logoutUrl}
              variant="body2"
              sx={{
                color: appThemeInstance.palette.primary.main,
                textDecoration: "underline",
                "&:hover": { textDecoration: "underline" },
              }}
            >
              {" "}
              Logout{" "}
            </MuiLink>
          )}{" "}
        </>
      ) : (
        <Typography
          variant="body2"
          sx={{ color: appThemeInstance.palette.text.primary }}
        >
          {" "}
          Not logged in{" "}
        </Typography>
      )}{" "}
    </Box>
  );
};
const NotFoundPage = () => (
  <Box sx={{ p: 2 }}>
    {" "}
    <Typography variant="h4">Page Not Found</Typography>{" "}
    <Typography variant="body1">
      The page you are looking for does not exist.
    </Typography>{" "}
    <MuiLink component={RouterLink} to="/">
      Go to Home
    </MuiLink>{" "}
  </Box>
);

const drawerWidth = 256;
const staticPagesConfig: Record<string, StaticPageData> = {
  "help-som": { pageId: "helpSOM", displayText: "Help" },
};

declare global {
  interface Window {
    isStaging?: boolean;
    xsrfToken?: string;
    User?: string;
    LogoutUrl?: string;
  }
}

const SomApp: React.FC = () => {
  const [trees, setTrees] = useState<Record<string, TreeJson>>({});
  const [user, setUser] = useState<string | undefined>(undefined);
  const [logoutUrl, setLogoutUrl] = useState<string | undefined>(undefined);
  const [settings, setSettings] = useState<SomSettings>({
    collapseByDefault: true,
    defaultTree: null,
  });
  const [mobileOpen, setMobileOpen] = useState(false);

  const isStaging = typeof window !== "undefined" && !!window.isStaging;

  // State for dismissible banners in main content
  const [showStagingBanner, setShowStagingBanner] = useState(true);
  const [showLuciBanner, setShowLuciBanner] = useState(true);

  const location = useLocation();
  const history = useHistory();
  const queryClientHook = useQueryClient();

  const pathParts = useMemo(
    () => location.pathname.split("/").filter((p) => p),
    [location.pathname],
  );
  const pathIdentifier = useMemo(
    () => (pathParts.length > 0 ? pathParts[0] : ""),
    [pathParts],
  );
  const currentTree = useMemo(
    () => trees[pathIdentifier] ?? null,
    [pathIdentifier, trees],
  );
  const isFetchingGlobal = useIsFetching() > 0;
  const isPerfTree = currentTree?.name === "chromium.perf";

  useEffect(() => {
    const fetchInitialToken = async () => {
      /* ... XSRF token logic ... */
    };
    fetchInitialToken();
  }, []);
  useEffect(() => {
    /* ... trees, user, logoutUrl initialization from window ... */
    const jsonText = document.getElementById("trees-json")?.innerText;
    try {
      if (jsonText) {
        const treeList = JSON.parse(JSON.parse(jsonText)) as TreeJson[];
        const treesMap: Record<string, TreeJson> = {};
        treeList.forEach((tree) => {
          treesMap[tree.name] = tree;
        });
        setTrees(treesMap);
      } else {
        console.warn("Could not find #trees-json element.");
      }
    } catch (e) {
      console.error("Error parsing trees JSON:", e);
    }
    if (typeof window !== "undefined") {
      const globalUser = window.User;
      const globalLogoutUrl = window.LogoutUrl;
      if (
        globalUser &&
        globalUser !== "{{.User}}" &&
        globalUser.trim() !== ""
      ) {
        setUser(globalUser);
      } else {
        console.warn("User data not found/not replaced.");
        setUser(undefined);
      }
      if (
        globalLogoutUrl &&
        globalLogoutUrl !== "{{.LogoutUrl}}" &&
        globalLogoutUrl.trim() !== ""
      ) {
        setLogoutUrl(globalLogoutUrl);
      } else {
        console.warn("Logout URL not found/not replaced.");
        setLogoutUrl(undefined);
      }
    }
  }, []);
  useEffect(() => {
    /* ... settings initialization ... */
    try {
      const storedCollapse = localStorage.getItem(
        "somDrawer_collapseByDefault",
      );
      const storedDefaultTree = localStorage.getItem("somDrawer_defaultTree");
      const loadedSettings: SomSettings = {
        collapseByDefault: storedCollapse
          ? JSON.parse(storedCollapse) === true
          : true,
        defaultTree: storedDefaultTree ?? null,
      };
      setSettings(loadedSettings);
    } catch (e) {
      console.error("Failed to load settings from localStorage:", e);
      setSettings({ collapseByDefault: true, defaultTree: null });
    }
  }, []);

  const handleDrawerToggle = useCallback(
    () => setMobileOpen((prev) => !prev),
    [],
  );
  const handleRefresh = useCallback(() => {
    if (currentTree) {
      queryClientHook.invalidateQueries(["alerts", currentTree.name]);
      queryClientHook.invalidateQueries(["annotations", currentTree.name]);
    }
  }, [queryClientHook, currentTree]);
  const handleSettingsChange = useCallback(
    (newSettings: Partial<SomSettings>) => {
      setSettings((prevSettings) => {
        const updatedSettings = { ...prevSettings, ...newSettings };
        try {
          if (newSettings.collapseByDefault !== undefined)
            localStorage.setItem(
              "somDrawer_collapseByDefault",
              JSON.stringify(updatedSettings.collapseByDefault),
            );
          if (
            Object.prototype.hasOwnProperty.call(newSettings, "defaultTree")
          ) {
            if (updatedSettings.defaultTree === null)
              localStorage.removeItem("somDrawer_defaultTree");
            else
              localStorage.setItem(
                "somDrawer_defaultTree",
                updatedSettings.defaultTree,
              );
          }
        } catch (e) {
          console.error("Failed to save settings to localStorage:", e);
        }
        return updatedSettings;
      });
    },
    [],
  );
  const handlePathChange = useCallback(
    (newPath: string) => {
      history.push(newPath);
      if (mobileOpen) setMobileOpen(false);
    },
    [history, mobileOpen],
  );

  const handleDismissStagingBanner = () => setShowStagingBanner(false);
  const handleDismissLuciBanner = () => setShowLuciBanner(false);

  const drawerContent = (
    <SomDrawer
      open={true}
      trees={trees}
      tree={currentTree}
      staticPages={staticPagesConfig}
      path={location.pathname}
      settings={settings}
      onPathChange={handlePathChange}
      onSettingsChange={handleSettingsChange}
      drawerWidth={drawerWidth}
      onClose={handleDrawerToggle}
    />
  );

  return (
    <Box
      sx={{
        display: "flex",
        flexDirection: "column",
        minHeight: "100vh",
        bgcolor: appThemeInstance.palette.background.default,
      }}
    >
      <CssBaseline />
      <AppBar
        position="static"
        color="inherit"
        elevation={1}
        sx={{
          bgcolor: appThemeInstance.palette.background.paper,
          color: appThemeInstance.palette.text.primary,
          zIndex: (theme) => theme.zIndex.drawer + 1,
        }}
      >
        <Toolbar>
          <IconButton
            color="inherit"
            aria-label="open drawer"
            edge="start"
            onClick={handleDrawerToggle}
            sx={{ mr: 2, display: { md: "none" } }}
          >
            {" "}
            <MenuIcon />{" "}
          </IconButton>
          <Typography
            variant="h6"
            component="div"
            sx={{ flexGrow: 1, color: appThemeInstance.palette.text.primary }}
          >
            {" "}
            Sheriff-o-Matic{" "}
            {currentTree && ` > ${currentTree.display_name}`}{" "}
          </Typography>
          <LoginInfo user={user} logoutUrl={logoutUrl} />
          <IconButton
            color="inherit"
            onClick={handleRefresh}
            title="Refresh Data"
          >
            {" "}
            <RefreshIcon />{" "}
          </IconButton>
          {isFetchingGlobal && (
            <CircularProgress color="inherit" size={24} sx={{ ml: 1 }} />
          )}
        </Toolbar>
        {isPerfTree && (
          <Box
            sx={{
              bgcolor: "#e75d54",
              color: "#fff",
              p: 1,
              textAlign: "center",
            }}
          >
            {" "}
            <Typography variant="body2" component="span">
              {" "}
              Perfbot sheriffs should also check{" "}
              <MuiLink
                target="_blank"
                rel="noopener noreferrer"
                href="https://ci.chromium.org/p/chrome/g/chrome.perf/console"
                sx={{
                  color: "#fff",
                  fontWeight: "medium",
                  textDecoration: "underline",
                }}
              >
                {" "}
                the CI console{" "}
              </MuiLink>{" "}
              ...{" "}
            </Typography>{" "}
          </Box>
        )}
      </AppBar>

      <Box sx={{ display: "flex", flexGrow: 1, height: "calc(100vh - 64px)" }}>
        <Drawer
          variant="permanent"
          sx={{
            display: { xs: "none", md: "block" },
            "& .MuiDrawer-paper": {
              boxSizing: "border-box",
              width: drawerWidth,
              position: "relative",
              borderRight: `1px solid ${appThemeInstance.palette.divider}`,
              backgroundColor: appThemeInstance.palette.background.paper,
              height: "100%",
            },
          }}
          open
        >
          {drawerContent}
        </Drawer>

        <Box
          component="main"
          sx={{ flexGrow: 1, overflowY: "auto", height: "100%" }}
        >
          {/* Global Alerts moved here, above the main content padding */}
          <Box sx={{ width: "100%" }}>
            {" "}
            {/* Container for alerts, no extra padding from this Box */}
            {isStaging && showStagingBanner && (
              <Alert
                severity="warning"
                icon={<WarningAmberIcon fontSize="inherit" />}
                onClose={handleDismissStagingBanner}
                sx={{
                  borderRadius: 0,
                  m: 0,
                  p: (theme) => theme.spacing(0.5, 2),
                  borderBottom: `1px solid ${appThemeInstance.palette.divider}`,
                }} // Minimal margin/padding, border bottom
                square // Removes rounded corners
              >
                This is the staging server, you may want to use the{" "}
                <MuiLink
                  href="https://sheriff-o-matic.appspot.com"
                  target="_blank"
                  rel="noopener noreferrer"
                  underline="always"
                  color="inherit"
                >
                  production server
                </MuiLink>{" "}
                instead.
              </Alert>
            )}
            {showLuciBanner && (
              <Alert
                severity="info"
                icon={<InfoOutlinedIcon fontSize="inherit" />}
                onClose={handleDismissLuciBanner}
                sx={{
                  borderRadius: 0,
                  m: 0,
                  p: (theme) => theme.spacing(0.5, 2),
                  borderBottom:
                    isStaging && showStagingBanner
                      ? "none"
                      : `1px solid ${appThemeInstance.palette.divider}`,
                }} // No top border if staging banner is above
                square
              >
                Sheriff-o-Matic will soon be replaced by{" "}
                <MuiLink
                  href="https://ci.chromium.org/ui/labs/monitoringv2/chromium?alerts_tab=ungrouped"
                  target="_blank"
                  rel="noopener noreferrer"
                  underline="always"
                  color="inherit"
                >
                  LUCI Monitoring View
                </MuiLink>
                . For now SOM remains the primary on-call tool.
              </Alert>
            )}
          </Box>

          <Switch>
            <Route exact path="/">
              {" "}
              {settings.defaultTree && trees[settings.defaultTree] ? (
                <Redirect to={`/${settings.defaultTree}`} />
              ) : trees && Object.keys(trees).length > 0 ? (
                <Redirect to={`/${Object.keys(trees)[0]}`} />
              ) : (
                <Redirect to="/help-som" />
              )}{" "}
            </Route>
            <Route exact path="/help-som">
              {" "}
              <HelpPage />{" "}
            </Route>
            <Route exact path="/status">
              {" "}
              <AllStatusView trees={trees} />{" "}
            </Route>
            <Route
              exact
              path="/:treeName/status"
              render={({ match }) => {
                const treeName = match.params.treeName;
                const tree = treeName ? (trees[treeName] ?? null) : null;
                if (treeName && !tree && Object.keys(trees).length > 0)
                  return <NotFoundPage />;
                if (!tree && Object.keys(trees).length === 0)
                  return (
                    <CircularProgress
                      sx={{ display: "block", margin: "20px auto" }}
                    />
                  );
                if (!tree) return <Redirect to="/help-som" />;
                return <LegacyTreeStatusDisplay tree={tree} />;
              }}
            />
            <Route
              exact
              path="/:treeName"
              render={({ match }) => {
                const treeName = match.params.treeName;
                const tree = treeName ? (trees[treeName] ?? null) : null;
                if (treeName && !tree && Object.keys(trees).length > 0)
                  return <NotFoundPage />;
                if (!tree && Object.keys(trees).length === 0)
                  return (
                    <CircularProgress
                      sx={{ display: "block", margin: "20px auto" }}
                    />
                  );
                if (!tree) return <Redirect to="/help-som" />;
                return <AlertView tree={tree} user={user} />;
              }}
            />
            <Route
              path="/:treeName/examine/:alertKey"
              render={({ match }) => {
                const treeName = match.params.treeName;
                const alertKey = match.params.alertKey;
                const tree = treeName ? (trees[treeName] ?? null) : null;
                const decodedAlertKey = alertKey
                  ? decodeURIComponent(alertKey)
                  : null;
                if (treeName && !tree && Object.keys(trees).length > 0)
                  return <NotFoundPage />;
                if (!tree && Object.keys(trees).length === 0)
                  return (
                    <CircularProgress
                      sx={{ display: "block", margin: "20px auto" }}
                    />
                  );
                if (!tree) return <Redirect to="/help-som" />;
                return (
                  <AlertView
                    tree={tree}
                    examinedAlertKey={decodedAlertKey}
                    user={user}
                  />
                );
              }}
            />
            <Route path="*">
              {" "}
              <NotFoundPage />{" "}
            </Route>
          </Switch>
        </Box>
      </Box>

      <Drawer
        variant="temporary"
        open={mobileOpen}
        onClose={handleDrawerToggle}
        ModalProps={{ keepMounted: true }}
        sx={{
          display: { xs: "block", md: "none" },
          "& .MuiDrawer-paper": {
            boxSizing: "border-box",
            width: drawerWidth,
            backgroundColor: appThemeInstance.palette.background.paper,
          },
        }}
      >
        {drawerContent}
      </Drawer>
    </Box>
  );
};

const App: React.FC = () => (
  <ThemeProvider theme={appThemeInstance}>
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <SomApp />
      </BrowserRouter>
    </QueryClientProvider>
  </ThemeProvider>
);

export default App;
