import {
  Alert,
  Button,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Stack,
  TextField,
  Typography,
} from "@mui/material";
import { useState } from "react";

export default function PurchaseDialog({
  open,
  product,
  onClose,
  onPurchase,
}) {
  const [quantity, setQuantity] = useState("1");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  async function handleSubmit(event) {
    event.preventDefault();

    if (!product) {
      return;
    }

    const parsedQuantity = Number(quantity);

    if (!Number.isInteger(parsedQuantity) || parsedQuantity <= 0) {
      setError("Quantity must be a positive integer.");
      return;
    }

    if (parsedQuantity > product.stock) {
      setError("Quantity cannot exceed available stock.");
      return;
    }

    try {
      setSubmitting(true);
      setError("");

      await onPurchase(product, parsedQuantity);
    } catch (purchaseError) {
      setError(
        purchaseError?.message ||
          "The purchase could not be completed.",
      );
    } finally {
      setSubmitting(false);
    }
  }

  const total =
    product && quantity
      ? Number(product.price) * Number(quantity)
      : 0;

  return (
    <Dialog
      open={Boolean(open)}
      onClose={submitting ? undefined : onClose}
      fullWidth
      maxWidth="sm"
    >
      <DialogTitle>Purchase Product</DialogTitle>

      <DialogContent>
        {error && (
          <Alert severity="error" sx={{ mt: 1, mb: 2 }}>
            {error}
          </Alert>
        )}

        {product && (
          <Stack
            component="form"
            id="purchase-form"
            spacing={2}
            sx={{ mt: 1 }}
            onSubmit={handleSubmit}
          >
            <Stack spacing={0.5}>
              <Typography variant="h6">
                {product.name}
              </Typography>

              <Typography color="text.secondary">
                SKU: {product.sku}
              </Typography>

              <Typography color="text.secondary">
                Available stock: {product.stock}
              </Typography>

              <Typography color="text.secondary">
                Unit price: ${Number(product.price).toFixed(2)}
              </Typography>

              <Typography variant="body2" color="text.secondary">
                Payment is simulated for this challenge.
              </Typography>
            </Stack>

            <TextField
              required
              fullWidth
              type="number"
              label="Quantity"
              value={quantity}
              onChange={(event) => setQuantity(event.target.value)}
              slotProps={{
                htmlInput: {
                  min: 1,
                  max: product.stock,
                  step: 1,
                },
              }}
            />

            <Typography fontWeight={600}>
              Total: ${total.toFixed(2)}
            </Typography>
          </Stack>
        )}
      </DialogContent>

      <DialogActions>
        <Button onClick={onClose} disabled={submitting}>
          Cancel
        </Button>

        <Button
          type="submit"
          form="purchase-form"
          variant="contained"
          color="success"
          disabled={submitting || !product}
        >
          {submitting ? "Processing..." : "Confirm Purchase"}
        </Button>
      </DialogActions>
    </Dialog>
  );
}