import CategoryOutlinedIcon from "@mui/icons-material/CategoryOutlined";
import Inventory2OutlinedIcon from "@mui/icons-material/Inventory2Outlined";
import StorefrontOutlinedIcon from "@mui/icons-material/StorefrontOutlined";
import {
  Box,
  Paper,
  Stack,
  Typography,
} from "@mui/material";

export default function ProductSummary({ products }) {
  const totalProducts = products.length;

  const totalInventory = products.reduce(
    (total, product) => total + Number(product.stock || 0),
    0,
  );

  const totalCategories = new Set(
    products
      .map((product) => product.category?.trim().toLowerCase())
      .filter(Boolean),
  ).size;

  return (
    <Box
      sx={{
        display: "grid",
        gridTemplateColumns: {
          xs: "1fr",
          sm: "repeat(3, 1fr)",
        },
        gap: 2,
        mb: 3,
      }}
    >
      <SummaryCard
        title="Products"
        value={totalProducts}
        subtitle="Products currently displayed"
        icon={<StorefrontOutlinedIcon />}
      />

      <SummaryCard
        title="Inventory"
        value={totalInventory}
        subtitle="Available units"
        icon={<Inventory2OutlinedIcon />}
      />

      <SummaryCard
        title="Categories"
        value={totalCategories}
        subtitle="Unique categories"
        icon={<CategoryOutlinedIcon />}
      />
    </Box>
  );
}

function SummaryCard({
  title,
  value,
  subtitle,
  icon,
}) {
  return (
    <Paper
      variant="outlined"
      sx={{
        p: 2.5,
        borderRadius: 2,
      }}
    >
      <Stack
        direction="row"
        alignItems="center"
        justifyContent="space-between"
        spacing={2}
      >
        <Box>
          <Typography
            variant="body2"
            color="text.secondary"
            fontWeight={600}
          >
            {title}
          </Typography>

          <Typography
            variant="h4"
            fontWeight={700}
            sx={{ my: 0.5 }}
          >
            {Number(value).toLocaleString()}
          </Typography>

          <Typography
            variant="body2"
            color="text.secondary"
          >
            {subtitle}
          </Typography>
        </Box>

        <Box
          sx={{
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            width: 48,
            height: 48,
            borderRadius: 2,
            bgcolor: "primary.main",
            color: "primary.contrastText",
            flexShrink: 0,
          }}
        >
          {icon}
        </Box>
      </Stack>
    </Paper>
  );
}