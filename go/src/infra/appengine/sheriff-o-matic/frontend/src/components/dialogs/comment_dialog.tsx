// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React from "react";
import {
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  TextField,
  Button,
  List,
  ListItem,
  ListItemText,
  Typography,
  Box,
  Divider,
  IconButton,
  CircularProgress,
} from "@mui/material";
import DeleteIcon from "@mui/icons-material/Delete";
import { AlertJson, AnnotationJson, AnnotationsData } from "../../server_json";
import { getAnnotationInternal } from "../../utils/alert_utils";
import { DateTime } from "luxon";
import { AlertAnnotationActions } from "../../hooks/use_alert_annotations";

// --- Helper Function for Formatting Comment Time ---
const formatCommentTimeForDisplay = (
  commentTime: string | number | undefined | null,
): string => {
  if (typeof commentTime === "string" && commentTime.trim() !== "") {
    const dt = DateTime.fromISO(commentTime);
    if (dt.isValid) {
      return ` - ${dt.toRelative()}`;
    } else {
      console.warn("Comment time is an invalid ISO string:", commentTime);
      return " (Invalid time)";
    }
  } else if (typeof commentTime === "number") {
    const dt = DateTime.fromSeconds(commentTime);
    if (dt.isValid) {
      return ` - ${dt.toRelative()}`;
    } else {
      console.warn("Comment time is an invalid epoch number:", commentTime);
      return " (Invalid time)";
    }
  }
  return "";
};

// --- Component Props ---
interface CommentDialogProps {
  open: boolean; // For the main comment dialog
  alerts: AlertJson[];
  annotationsMap: AnnotationsData | null | undefined;
  commentText: string;
  onClose: () => void; // For the main comment dialog
  onSubmit: () => Promise<void>; // For submitting new comment
  setCommentText: (text: string) => void;

  // Pass the whole annotationActions object
  annotationActions: AlertAnnotationActions;
}

// --- CommentDialog Component ---
export const CommentDialog: React.FC<CommentDialogProps> = ({
  open,
  alerts,
  annotationsMap,
  commentText,
  onClose,
  onSubmit,
  setCommentText,
  annotationActions, // Use this for delete actions and states
}) => {
  const primaryAlert = alerts && alerts.length > 0 ? alerts[0] : null;
  const primaryAnnotation = primaryAlert
    ? getAnnotationInternal(annotationsMap, primaryAlert)
    : null;
  const existingComments = primaryAnnotation?.comments || [];

  const isLoading = annotationActions.isLoading;
  const generalError = annotationActions.error; // General error from any annotation action

  const handleTextChange = (event: React.ChangeEvent<HTMLInputElement>) => {
    setCommentText(event.target.value);
  };

  const handleSubmitComment = async () => {
    await onSubmit();
  };

  const handleDeleteRequest = (commentIndex: number) => {
    if (primaryAlert) {
      annotationActions.openDeleteCommentConfirmDialog(
        primaryAlert.key,
        commentIndex,
      );
    }
  };

  return (
    <>
      {/* Main Comment Dialog */}
      <Dialog open={open} onClose={onClose} maxWidth="sm" fullWidth>
        <DialogTitle>
          Comments for:{" "}
          {primaryAlert?.title ||
            (alerts.length > 1 ? `${alerts.length} alerts` : "Alert")}
        </DialogTitle>
        <DialogContent dividers>
          {alerts.length > 1 && (
            <Typography variant="body2" color="textSecondary" gutterBottom>
              Adding comment to {alerts.length} selected alerts. Existing
              comments shown are for the first selected alert.
            </Typography>
          )}
          {existingComments.length > 0 && (
            <Box mb={2}>
              <Typography variant="subtitle2" gutterBottom>
                Existing Comments:
              </Typography>
              <List dense disablePadding>
                {existingComments.map((comment, index) => (
                  <React.Fragment key={index}>
                    <ListItem
                      sx={{
                        flexDirection: "column",
                        alignItems: "flex-start",
                        bgcolor: "grey.100",
                        borderRadius: 1,
                        mb: 1,
                        p: 1,
                        position: "relative", // For positioning delete icon
                      }}
                      secondaryAction={
                        <IconButton
                          edge="end"
                          aria-label="delete comment"
                          onClick={() => handleDeleteRequest(index)}
                          size="small"
                          disabled={isLoading}
                          sx={{
                            position: "absolute",
                            top: "4px",
                            right: "4px",
                          }}
                        >
                          <DeleteIcon fontSize="small" />
                        </IconButton>
                      }
                    >
                      <ListItemText
                        primary={
                          <Typography
                            variant="body2"
                            sx={{
                              whiteSpace: "pre-wrap",
                              pr: "30px" /* Space for delete icon */,
                            }}
                          >
                            {comment.text}
                          </Typography>
                        }
                        secondary={
                          <Typography variant="caption" color="textSecondary">
                            By: {comment.user || "Unknown"}
                            {formatCommentTimeForDisplay(comment.time)}
                          </Typography>
                        }
                      />
                    </ListItem>
                    {index < existingComments.length - 1 && (
                      <Divider sx={{ mb: 1, opacity: 0 }} />
                    )}
                  </React.Fragment>
                ))}
              </List>
            </Box>
          )}
          {existingComments.length > 0 && !isLoading && (
            <Divider sx={{ my: 2 }} />
          )}
          <TextField
            autoFocus
            margin="dense"
            id="comment-text"
            label="Add new comment"
            type="text"
            fullWidth
            multiline
            rows={3}
            variant="outlined"
            value={commentText}
            onChange={handleTextChange}
            disabled={isLoading}
          />
          {generalError && ( // Display general error from annotation actions
            <Typography color="error" variant="body2" sx={{ mt: 1 }}>
              Error: {generalError.message}
            </Typography>
          )}
        </DialogContent>
        <DialogActions>
          <Button onClick={onClose} color="primary" disabled={isLoading}>
            Cancel
          </Button>
          <Button
            onClick={handleSubmitComment}
            color="primary"
            variant="contained"
            disabled={isLoading || !commentText.trim()}
          >
            {isLoading ? "Submitting..." : "Submit Comment"}
          </Button>
        </DialogActions>
      </Dialog>

      {/* Confirmation Dialog for Deleting Comment */}
      <Dialog
        open={annotationActions.isDeleteCommentConfirmOpen}
        onClose={annotationActions.closeDeleteCommentConfirmDialog}
        aria-labelledby="delete-comment-confirmation-title"
      >
        <DialogTitle id="delete-comment-confirmation-title">
          Confirm Delete Comment
        </DialogTitle>
        <DialogContent>
          <Typography>
            Are you sure you want to delete this comment? This action cannot be
            undone.
          </Typography>
        </DialogContent>
        <DialogActions>
          <Button
            onClick={annotationActions.closeDeleteCommentConfirmDialog}
            color="primary"
            disabled={isLoading}
          >
            Cancel
          </Button>
          <Button
            onClick={async () => {
              await annotationActions.submitDeleteComment();
              // The closeDeleteConfirmDialog is called inside submitDeleteComment on success from the hook
            }}
            color="error" // Use error color for destructive actions
            variant="contained"
            disabled={isLoading}
          >
            {isLoading ? (
              <CircularProgress size={24} color="inherit" />
            ) : (
              "Delete Comment"
            )}
          </Button>
        </DialogActions>
      </Dialog>
    </>
  );
};
