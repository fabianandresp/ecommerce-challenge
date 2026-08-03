import {
  Alert,
  Box,
  Button,
  Chip,
  Collapse,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Divider,
  LinearProgress,
  List,
  ListItem,
  ListItemText,
  Stack,
  Typography,
} from "@mui/material";
import { useRef, useState } from "react";

import { importProducts } from "../../api/products";

export default function ImportProductsDialog({
  open,
  onClose,
  onImported,
}) {
  const inputRef = useRef(null);

  const [file, setFile] = useState(null);
  const [result, setResult] = useState(null);
  const [error, setError] = useState("");
  const [importing, setImporting] = useState(false);
  const [showErrors, setShowErrors] = useState(false);

  function resetDialog() {
    setFile(null);
    setResult(null);
    setError("");
    setImporting(false);
    setShowErrors(false);

    if (inputRef.current) {
      inputRef.current.value = "";
    }
  }

  function handleClose() {
    if (importing) {
      return;
    }

    resetDialog();
    onClose();
  }

  function handleFileChange(event) {
    const selectedFile = event.target.files?.[0];

    setResult(null);
    setError("");
    setShowErrors(false);

    if (!selectedFile) {
      setFile(null);
      return;
    }

    if (!selectedFile.name.toLowerCase().endsWith(".csv")) {
      setFile(null);
      setError("Please select a CSV file.");
      return;
    }

    setFile(selectedFile);
  }

  async function handleImport() {
    if (!file) {
      setError("Please select a CSV file.");
      return;
    }

    try {
      setImporting(true);
      setError("");

      const importResult = await importProducts(file);

      setResult(importResult);

      if (onImported) {
        await onImported(importResult);
      }
    } catch (requestError) {
      setError(
        requestError?.message ||
          "The CSV file could not be imported.",
      );
    } finally {
      setImporting(false);
    }
  }

  function formatFileSize(bytes) {
    if (bytes < 1024) {
      return `${bytes} B`;
    }

    if (bytes < 1024 * 1024) {
      return `${(bytes / 1024).toFixed(1)} KB`;
    }

    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
  }

  return (
    <Dialog
      open={open}
      onClose={handleClose}
      fullWidth
      maxWidth="md"
    >
      <DialogTitle>Import Products</DialogTitle>

      <DialogContent>
        <Stack spacing={3} sx={{ mt: 1 }}>
          <Typography color="text.secondary">
            Select a CSV file using the expected product structure.
            Valid rows will be imported and invalid rows will be
            reported individually.
          </Typography>

          {error && <Alert severity="error">{error}</Alert>}

          {!result && (
            <>
              <Box
                sx={{
                  border: "2px dashed",
                  borderColor: "divider",
                  borderRadius: 2,
                  p: 4,
                  textAlign: "center",
                  bgcolor: "background.default",
                }}
              >
                <Stack spacing={2} alignItems="center">
                  <Typography variant="h6">
                    Choose a CSV file
                  </Typography>

                  <Typography
                    variant="body2"
                    color="text.secondary"
                  >
                    Expected columns: name, sku, description,
                    category, price, stock and weight_kg.
                  </Typography>

                  <Button
                    variant="outlined"
                    component="label"
                    disabled={importing}
                  >
                    Select File

                    <input
                      ref={inputRef}
                      hidden
                      type="file"
                      accept=".csv,text/csv"
                      onChange={handleFileChange}
                    />
                  </Button>
                </Stack>
              </Box>

              {file && (
                <Box
                  sx={{
                    border: "1px solid",
                    borderColor: "divider",
                    borderRadius: 2,
                    p: 2,
                  }}
                >
                  <Stack
                    direction={{ xs: "column", sm: "row" }}
                    justifyContent="space-between"
                    alignItems={{ xs: "flex-start", sm: "center" }}
                    spacing={1}
                  >
                    <Box>
                      <Typography fontWeight={600}>
                        {file.name}
                      </Typography>

                      <Typography
                        variant="body2"
                        color="text.secondary"
                      >
                        {formatFileSize(file.size)}
                      </Typography>
                    </Box>

                    <Chip label="CSV" color="primary" />
                  </Stack>
                </Box>
              )}

              {importing && <LinearProgress />}
            </>
          )}

          {result && (
            <Stack spacing={3}>
              <Alert
                severity={
                  result.failed > 0 ? "warning" : "success"
                }
              >
                Import completed.
              </Alert>

              <Stack
                direction={{ xs: "column", sm: "row" }}
                spacing={2}
              >
                <SummaryCard
                  label="Processed"
                  value={result.totalRows}
                />

                <SummaryCard
                  label="Imported"
                  value={result.imported}
                />

                <SummaryCard
                  label="Failed"
                  value={result.failed}
                />
              </Stack>

              {result.errors?.length > 0 && (
                <>
                  <Divider />

                  <Button
                    variant="text"
                    onClick={() =>
                      setShowErrors((current) => !current)
                    }
                    sx={{ alignSelf: "flex-start" }}
                  >
                    {showErrors
                      ? "Hide validation errors"
                      : `Show validation errors (${result.errors.length})`}
                  </Button>

                  <Collapse in={showErrors}>
                    <List
                      sx={{
                        maxHeight: 320,
                        overflow: "auto",
                        border: "1px solid",
                        borderColor: "divider",
                        borderRadius: 2,
                      }}
                    >
                      {result.errors.map((item, index) => (
                        <ListItem
                          key={`${item.row}-${item.sku}-${index}`}
                          divider={
                            index < result.errors.length - 1
                          }
                        >
                          <ListItemText
                            primary={`Row ${item.row}${
                              item.sku ? ` · ${item.sku}` : ""
                            }`}
                            secondary={
                              item.field
                                ? `${item.field}: ${item.message}`
                                : item.message
                            }
                          />
                        </ListItem>
                      ))}
                    </List>
                  </Collapse>
                </>
              )}
            </Stack>
          )}
        </Stack>
      </DialogContent>

      <DialogActions>
        <Button
          onClick={handleClose}
          disabled={importing}
        >
          {result ? "Close" : "Cancel"}
        </Button>

        {!result && (
          <Button
            variant="contained"
            onClick={handleImport}
            disabled={!file || importing}
          >
            {importing ? "Importing..." : "Import Products"}
          </Button>
        )}
      </DialogActions>
    </Dialog>
  );
}

function SummaryCard({ label, value }) {
  return (
    <Box
      sx={{
        flex: 1,
        border: "1px solid",
        borderColor: "divider",
        borderRadius: 2,
        p: 2,
        textAlign: "center",
      }}
    >
      <Typography variant="h5" fontWeight={700}>
        {value}
      </Typography>

      <Typography color="text.secondary">
        {label}
      </Typography>
    </Box>
  );
}