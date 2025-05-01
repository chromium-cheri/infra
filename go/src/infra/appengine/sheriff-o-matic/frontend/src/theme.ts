// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { createTheme, alpha } from "@mui/material/styles";

export const theme = createTheme({
  palette: {
    primary: {
      main: "#1A73E8",
      contrastText: "#ffffff",
    },
    text: {
      primary: "#202124",
      secondary: "#5F6368",
      disabled: "#80868B",
    },
    background: {
      default: "#ffffff", // Build from white - Page background
      paper: "#ffffff", // Component background (like Cards, Drawer, AppBar)
    },
    error: {
      main: "#D93025",
      contrastText: "#ffffff",
    },
    warning: {
      main: "#F9AB00",
      contrastText: "#202124", // Dark text on yellow for readability
    },
    info: {
      main: "#1A73E8",
      contrastText: "#ffffff",
    },
    success: {
      main: "#1E8E3E",
      contrastText: "#ffffff",
    },
    grey: {
      50: "#F8F9FA",
      100: "#F1F3F4",
      200: "#E8EAED",
      300: "#DADCE0", // Hairline, Dividers
      400: "#BDC1C6",
      500: "#9AA0A6",
      600: "#80868B", // For disabled text, less important icons
      700: "#5F6368", // Body text, secondary icons, labels
      800: "#3C4043", // Sub-headers, primary body text (as per guide's Body 2 Roboto 14/20 example)
      900: "#202124", // Primary text, headlines
    },
    divider: "#DADCE0",
  },
  typography: {
    fontFamily: '"Roboto", "Helvetica", "Arial", sans-serif',
    h1: {
      fontFamily: '"Google Sans", "Roboto", "Helvetica", "Arial", sans-serif',
      fontWeight: 400,
      fontSize: "2.5rem",
      lineHeight: 1.2,
      color: "#202124",
    },
    h2: {
      fontFamily: '"Google Sans", "Roboto", "Helvetica", "Arial", sans-serif',
      fontWeight: 400,
      fontSize: "2rem",
      lineHeight: 1.25,
      color: "#202124",
    },
    h3: {
      fontFamily: '"Google Sans", "Roboto", "Helvetica", "Arial", sans-serif',
      fontWeight: 400,
      fontSize: "1.75rem",
      lineHeight: 1.28,
      color: "#202124",
    },
    h4: {
      fontFamily: '"Google Sans", "Roboto", "Helvetica", "Arial", sans-serif',
      fontSize: "1.5rem", // 24px
      lineHeight: 1.333, // 32px
      fontWeight: 400,
      color: "#202124",
    },
    h5: {
      fontFamily: '"Google Sans", "Roboto", "Helvetica", "Arial", sans-serif',
      fontSize: "1.375rem", // 22px
      lineHeight: 1.27, // 28px
      fontWeight: 400,
      color: "#202124",
    },
    h6: {
      fontFamily: '"Google Sans", "Roboto", "Helvetica", "Arial", sans-serif',
      fontSize: "1.125rem", // 18px
      lineHeight: 1.333, // 24px
      fontWeight: 500, // Medium weight often used for AppBar titles
      color: "#202124",
    },
    subtitle1: {
      // For slightly more emphasized text than body1
      fontFamily: '"Roboto", "Helvetica", "Arial", sans-serif',
      fontSize: "1rem", // 16px
      fontWeight: 400, // Or 500 if it needs more emphasis than body1
      lineHeight: 1.5, // 24px
      color: "#202124",
    },
    subtitle2: {
      fontFamily: '"Roboto", "Helvetica", "Arial", sans-serif',
      fontSize: "0.875rem", // 14px
      lineHeight: 1.43, // ~20px
      fontWeight: 500, // Roboto Medium
      letterSpacing: "0.01786em", // For +0.25px on 14px font (0.25/14)
      color: "#202124",
    },
    body1: {
      fontFamily: '"Roboto", "Helvetica", "Arial", sans-serif',
      fontSize: "0.875rem", // 14px
      lineHeight: 1.43, // ~20px (14 * 1.43 = 20.02)
      fontWeight: 400,
      letterSpacing: "0.01429em", // For +0.20px on 14px font (0.20/14)
      color: "#3C4043",
    },
    body2: {
      // Secondary body text, less critical info. Guide example: "Body Text" generally G Grey 700
      fontFamily: '"Roboto", "Helvetica", "Arial", sans-serif',
      fontSize: "0.875rem", // 14px. If a smaller size is needed for true secondary, consider 12px.
      lineHeight: 1.43, // ~20px
      fontWeight: 400,
      letterSpacing: "0.01429em", // Consistent with body1 or adjust if needed
      color: "#5F6368",
    },
    button: {
      fontFamily: '"Roboto", "Helvetica", "Arial", sans-serif',
      textTransform: "none", // Guide examples show sentence/title case
      fontWeight: 500, // Medium weight
      fontSize: "0.875rem", // 14px (to fit 24dp dense button height)
    },
    caption: {
      fontFamily: '"Roboto", "Helvetica", "Arial", sans-serif',
      fontSize: "0.75rem", // 12px
      lineHeight: 1.66, // ~20px
      color: "#5F6368",
    },
    overline: {
      fontFamily: '"Roboto", "Helvetica", "Arial", sans-serif',
      fontSize: "0.625rem", // 10px
      fontWeight: 400,
      textTransform: "uppercase",
      lineHeight: 2.66, // ~26px
      color: "#5F6368",
    },
  },
  components: {
    MuiCssBaseline: {
      styleOverrides: (themeParam) => `
        body {
          color: ${themeParam.palette.text.secondary};
          background-color: ${themeParam.palette.background.default};
        }
        strong, b {
          font-weight: ${themeParam.typography.fontWeightMedium || 500}; // Roboto Medium for bold
        }
      `,
    },
    MuiAppBar: {
      defaultProps: {
        elevation: 1,
        color: "inherit",
      },
      styleOverrides: {
        root: ({ theme: themeParam }) => ({
          backgroundColor: themeParam.palette.background.paper,
          color: themeParam.palette.text.primary,
        }),
      },
    },
    MuiButton: {
      defaultProps: {
        disableElevation: true, // Guide's buttons appear flat
        size: "small", // Default to dense buttons
      },
      styleOverrides: {
        // Override for 'small' size to match the guide's "Dense (24dp tall)"
        sizeSmall: ({ theme: themeParam }) => ({
          height: "24px",
          paddingTop: 0,
          paddingBottom: 0,
          paddingLeft: themeParam.spacing(1), // 8px, adjust as needed for balance
          paddingRight: themeParam.spacing(1),
          // fontSize is inherited from typography.button
        }),
        outlined: ({ theme: themeParam }) => ({
          // Generic hairline
          borderColor: themeParam.palette.divider,
          color: themeParam.palette.text.secondary,
        }),
        outlinedPrimary: ({ theme: themeParam }) => ({
          // Hairline for primary actions
          borderColor: alpha(themeParam.palette.primary.main, 0.5), // Lighter primary border
          color: themeParam.palette.primary.main,
        }),
      },
    },
    MuiIconButton: {
      defaultProps: {
        size: "small", // Default to dense icon buttons
      },
      styleOverrides: {
        // Override for 'small' size to match "Dense (20x20dp)" icon buttons
        // with an 18px icon inside.
        sizeSmall: {
          width: "20px",
          height: "20px",
          padding: "1px", // Minimal padding for an 18px icon
          "& .MuiSvgIcon-root": {
            // Target the SVG icon directly
            fontSize: "18px", // Guide: 18px icons typically used within buttons
          },
        },
      },
    },
    MuiDrawer: {
      styleOverrides: {
        paper: ({ theme: themeParam }) => ({
          backgroundColor: themeParam.palette.background.paper,
          borderRight: `1px solid ${themeParam.palette.divider}`,
        }),
      },
    },
    MuiLink: {
      defaultProps: {
        underline: "hover",
      },
      styleOverrides: {
        root: ({ theme: themeParam }) => ({
          color: themeParam.palette.primary.main, // Default link to primary color
        }),
      },
    },
    MuiAlert: {
      // Callouts
      styleOverrides: {
        root: {
          paddingTop: "4px", // Reduced from MUI default 6px
          paddingBottom: "4px", // Reduced from MUI default 6px
          paddingLeft: "12px", // Reduced from MUI default 16px
          paddingRight: "12px", // Reduced from MUI default 16px
          // Standard MUI icons should align reasonably with these paddings.
        },
        message: {
          paddingTop: "4px", // Reduced from MUI default 8px
          paddingBottom: "4px", // Reduced from MUI default 8px
        },
        icon: {
          paddingTop: "4px", // Align icon with the denser message area.
          paddingBottom: "4px", // Align icon with the denser message area.
          marginRight: "8px", // Reduced from MUI default 12px
        },
      },
    },
    MuiDivider: {
      styleOverrides: {
        root: ({ theme: themeParam }) => ({
          borderColor: themeParam.palette.divider,
        }),
      },
    },
    MuiList: {
      // For sidebar navigation or other lists needing density
      defaultProps: {
        dense: true,
      },
    },
    MuiListItemText: {
      // Primarily for sidebar/nav items if using List dense
      styleOverrides: {
        primary: ({ theme: themeParam }) => ({
          color: themeParam.palette.text.primary,
          fontSize: themeParam.typography.body2.fontSize, // Typically 14px for dense list items
        }),
        secondary: ({ theme: themeParam }) => ({
          color: themeParam.palette.text.secondary,
          fontSize: themeParam.typography.caption.fontSize, // Typically 12px
        }),
      },
    },
    MuiListItemIcon: {
      // Primarily for sidebar/nav items if using List dense
      styleOverrides: {
        root: ({ theme: themeParam }) => ({
          color: themeParam.palette.text.secondary,
          minWidth: "40px", // Adjust based on icon size (e.g., 18px icon + padding)
          // Default MUI dense minWidth is 36px. If icon is 18px, 18 + (2 * ~8px padding) = ~34px.
          // This ensures text alignment.
          "& .MuiSvgIcon-root": {
            fontSize: "18px", // Guide: 18px icons in buttons/text
          },
        }),
      },
    },
    MuiTextField: {
      // Added for density
      defaultProps: {
        size: "small",
        variant: "outlined", // Assuming outlined is the standard
      },
    },
    MuiChip: {
      // Added for density
      defaultProps: {
        size: "small",
      },
    },
    MuiAccordion: {
      defaultProps: {},
    },
    MuiAccordionSummary: {
      styleOverrides: {
        root: ({ theme: themeParam }) => ({
          minHeight: "32px", // Denser feel, aligning with dense buttons
          "&.Mui-expanded": {
            minHeight: "32px",
          },
          paddingLeft: themeParam.spacing(1.5), // 12px, adjust as needed
          paddingRight: themeParam.spacing(1.5),
        }),
        content: ({ theme: themeParam }) => ({
          marginTop: themeParam.spacing(0.5), // 4px vertical margin for content
          marginBottom: themeParam.spacing(0.5),
          "&.Mui-expanded": {
            marginTop: themeParam.spacing(0.5),
            marginBottom: themeParam.spacing(0.5),
          },
        }),
      },
    },
  },
});
