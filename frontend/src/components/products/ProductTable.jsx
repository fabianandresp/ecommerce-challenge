import DeleteOutlinedIcon from "@mui/icons-material/DeleteOutlined";
import EditOutlinedIcon from "@mui/icons-material/EditOutlined";
import ShoppingCartOutlinedIcon from "@mui/icons-material/ShoppingCartOutlined";
import {
  Box,
  Chip,
  IconButton,
  Paper,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Tooltip,
  Typography,
} from "@mui/material";

function formatPrice(value) {
  return new Intl.NumberFormat("en-US", {
    style: "currency",
    currency: "USD",
  }).format(value);
}

export default function ProductTable({
  products,
  onEdit,
  onDelete,
  onPurchase,
}) {
  if (products.length === 0) {
    return (
      <Paper sx={{ p: 5, textAlign: "center" }}>
        <Typography variant="h6">No products found</Typography>

        <Typography color="text.secondary" sx={{ mt: 1 }}>
          Try changing the search criteria or create a new product.
        </Typography>
      </Paper>
    );
  }

  return (
    <TableContainer component={Paper}>
      <Table>
        <TableHead>
          <TableRow>
            <TableCell>Name</TableCell>
            <TableCell>SKU</TableCell>
            <TableCell>Category</TableCell>
            <TableCell align="right">Price</TableCell>
            <TableCell align="center">Stock</TableCell>
            <TableCell align="right">Weight</TableCell>
            <TableCell align="center">Actions</TableCell>
          </TableRow>
        </TableHead>

        <TableBody>
          {products.map((product) => (
            <TableRow key={product.id} hover>
              <TableCell>
                <Box>
                  <Typography fontWeight={600}>
                    {product.name}
                  </Typography>

                  {product.description && (
                    <Typography
                      variant="body2"
                      color="text.secondary"
                      sx={{
                        maxWidth: 300,
                        overflow: "hidden",
                        textOverflow: "ellipsis",
                        whiteSpace: "nowrap",
                      }}
                    >
                      {product.description}
                    </Typography>
                  )}
                </Box>
              </TableCell>

              <TableCell>{product.sku}</TableCell>

              <TableCell>
                <Chip
                  label={product.category}
                  size="small"
                  variant="outlined"
                />
              </TableCell>

              <TableCell align="right">
                {formatPrice(product.price)}
              </TableCell>

              <TableCell align="center">
                <Chip
                  label={product.stock}
                  size="small"
                  color={product.stock > 0 ? "success" : "default"}
                />
              </TableCell>

              <TableCell align="right">
                {product.weightKg} kg
              </TableCell>

              <TableCell align="center">
                <Tooltip title="Edit">
                  <IconButton
                    color="primary"
                    onClick={() => onEdit(product)}
                  >
                    <EditOutlinedIcon />
                  </IconButton>
                </Tooltip>

                <Tooltip title="Delete">
                  <IconButton
                    color="error"
                    onClick={() => onDelete(product)}
                  >
                    <DeleteOutlinedIcon />
                  </IconButton>
                </Tooltip>

                <Tooltip
                  title={
                    product.stock > 0
                      ? "Purchase"
                      : "Out of stock"
                  }
                >
                  <span>
                    <IconButton
                      color="success"
                      disabled={product.stock <= 0}
                      onClick={() => onPurchase(product)}
                    >
                      <ShoppingCartOutlinedIcon />
                    </IconButton>
                  </span>
                </Tooltip>
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </TableContainer>
  );
}