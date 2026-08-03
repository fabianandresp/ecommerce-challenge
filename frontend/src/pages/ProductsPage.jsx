import AddIcon from "@mui/icons-material/Add";
import UploadFileIcon from "@mui/icons-material/UploadFile";
import {
  Alert,
  Box,
  Button,
  CircularProgress,
  Paper,
  Snackbar,
  Stack,
  Typography,
} from "@mui/material";
import { useEffect, useState } from "react";

import { createOrder } from "../api/orders";
import {
  createProduct,
  deleteProduct,
  getProducts,
  updateProduct,
} from "../api/products";
import ConfirmDialog from "../components/common/ConfirmDialog";
import PurchaseDialog from "../components/orders/PurchaseDialog";
import ImportProductsDialog from "../components/products/ImportProductsDialog";
import ProductFormDialog from "../components/products/ProductFormDialog";
import ProductSummary from "../components/products/ProductSummary";
import ProductTable from "../components/products/ProductTable";
import SearchBar from "../components/products/SearchBar";

export default function ProductsPage() {
  const [products, setProducts] = useState([]);
  const [query, setQuery] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [notification, setNotification] = useState("");

  const [productDialogOpen, setProductDialogOpen] = useState(false);
  const [selectedProduct, setSelectedProduct] = useState(null);

  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [productToDelete, setProductToDelete] = useState(null);
  const [deleting, setDeleting] = useState(false);

  const [purchaseDialogOpen, setPurchaseDialogOpen] = useState(false);
  const [productToPurchase, setProductToPurchase] = useState(null);

  const [importDialogOpen, setImportDialogOpen] = useState(false);

  useEffect(() => {
    let active = true;

    async function fetchInitialProducts() {
      try {
        const data = await getProducts();

        if (active) {
          setProducts(data);
        }
      } catch (requestError) {
        if (active) {
          setError(
            requestError?.message ||
              "Products could not be loaded.",
          );
        }
      } finally {
        if (active) {
          setLoading(false);
        }
      }
    }

    fetchInitialProducts();

    return () => {
      active = false;
    };
  }, []);

  async function loadProducts(searchQuery = "") {
    try {
      setLoading(true);
      setError("");

      const data = await getProducts({
        query: searchQuery,
      });

      setProducts(data);
    } catch (requestError) {
      setError(
        requestError?.message ||
          "Products could not be loaded.",
      );
    } finally {
      setLoading(false);
    }
  }

  async function handleSearch(value) {
    setQuery(value);
    await loadProducts(value);
  }

  function handleCreate() {
    setSelectedProduct(null);
    setProductDialogOpen(true);
  }

  function handleEdit(product) {
    setSelectedProduct(product);
    setProductDialogOpen(true);
  }

  function handleCloseProductDialog() {
    setProductDialogOpen(false);
    setSelectedProduct(null);
  }

  async function handleSaveProduct(payload) {
    if (selectedProduct) {
      await updateProduct(selectedProduct.id, payload);
      setNotification("Product updated successfully.");
    } else {
      await createProduct(payload);
      setNotification("Product created successfully.");
    }

    handleCloseProductDialog();
    await loadProducts(query);
  }

  function handleImport() {
    setImportDialogOpen(true);
  }

  function handleCloseImportDialog() {
    setImportDialogOpen(false);
  }

  async function handleImportCompleted(result) {
    setNotification(
      `${result.imported} products imported. ${result.failed} rows failed.`,
    );

    await loadProducts(query);
  }

  function handleDelete(product) {
    setProductToDelete(product);
    setDeleteDialogOpen(true);
  }

  function handleCloseDeleteDialog() {
    if (deleting) {
      return;
    }

    setDeleteDialogOpen(false);
    setProductToDelete(null);
  }

  async function handleConfirmDelete() {
    if (!productToDelete) {
      return;
    }

    try {
      setDeleting(true);
      setError("");

      await deleteProduct(productToDelete.id);

      setNotification("Product deleted successfully.");
      setDeleteDialogOpen(false);
      setProductToDelete(null);

      await loadProducts(query);
    } catch (requestError) {
      setError(
        requestError?.message ||
          "The product could not be deleted.",
      );
    } finally {
      setDeleting(false);
    }
  }

  function handlePurchase(product) {
    setProductToPurchase(product);
    setPurchaseDialogOpen(true);
  }

  function handleClosePurchaseDialog() {
    setPurchaseDialogOpen(false);
    setProductToPurchase(null);
  }

  async function handleConfirmPurchase(product, quantity) {
    const order = await createOrder(product.id, quantity);

    setNotification(
      `Purchase completed. Order #${order.id} created successfully.`,
    );

    handleClosePurchaseDialog();
    await loadProducts(query);
  }

  return (
    <Box>
      <Stack
        direction={{ xs: "column", md: "row" }}
        justifyContent="space-between"
        alignItems={{ xs: "stretch", md: "center" }}
        spacing={2}
        sx={{ mb: 3 }}
      >
        <Box>
          <Typography variant="h4">
            Products
          </Typography>

          <Typography color="text.secondary" sx={{ mt: 0.5 }}>
            Manage, search, import and purchase products.
          </Typography>
        </Box>

        <Stack
          direction={{ xs: "column", sm: "row" }}
          spacing={2}
        >
          <Button
            variant="outlined"
            startIcon={<UploadFileIcon />}
            onClick={handleImport}
          >
            Import CSV
          </Button>

          <Button
            variant="contained"
            startIcon={<AddIcon />}
            onClick={handleCreate}
          >
            New Product
          </Button>
        </Stack>
      </Stack>

      <ProductSummary products={products} />

      <Paper sx={{ p: 3, mb: 3 }}>
        <SearchBar
          initialValue={query}
          onSearch={handleSearch}
          disabled={loading}
        />
      </Paper>

      {error && (
        <Alert severity="error" sx={{ mb: 3 }}>
          {error}
        </Alert>
      )}

      <Stack
        direction="row"
        justifyContent="space-between"
        alignItems="center"
        sx={{ mb: 2 }}
      >
        <Typography variant="h6">
          Product catalog
        </Typography>

        <Typography color="text.secondary">
          {products.length} products found
        </Typography>
      </Stack>

      {loading ? (
        <Box
          sx={{
            display: "flex",
            justifyContent: "center",
            py: 8,
          }}
        >
          <CircularProgress />
        </Box>
      ) : (
        <ProductTable
          products={products}
          onEdit={handleEdit}
          onDelete={handleDelete}
          onPurchase={handlePurchase}
        />
      )}

      {productDialogOpen && (
        <ProductFormDialog
          key={selectedProduct?.id ?? "new-product"}
          open={productDialogOpen}
          product={selectedProduct}
          onClose={handleCloseProductDialog}
          onSubmit={handleSaveProduct}
        />
      )}

      <ConfirmDialog
        open={deleteDialogOpen}
        title="Delete product"
        message={
          productToDelete
            ? `Are you sure you want to delete "${productToDelete.name}"?`
            : ""
        }
        confirmText="Delete"
        loading={deleting}
        onConfirm={handleConfirmDelete}
        onClose={handleCloseDeleteDialog}
      />

      {purchaseDialogOpen && productToPurchase && (
        <PurchaseDialog
          key={`${productToPurchase.id}-${purchaseDialogOpen}`}
          open={purchaseDialogOpen}
          product={productToPurchase}
          onClose={handleClosePurchaseDialog}
          onPurchase={handleConfirmPurchase}
        />
      )}

      <ImportProductsDialog
        open={importDialogOpen}
        onClose={handleCloseImportDialog}
        onImported={handleImportCompleted}
      />

      <Snackbar
        open={Boolean(notification)}
        autoHideDuration={3000}
        message={notification}
        onClose={() => setNotification("")}
      />
    </Box>
  );
}