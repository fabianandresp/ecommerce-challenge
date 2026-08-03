import SearchIcon from "@mui/icons-material/Search";
import {
  Button,
  InputAdornment,
  Stack,
  TextField,
} from "@mui/material";
import { useState } from "react";

export default function SearchBar({
  initialValue = "",
  onSearch,
  disabled = false,
}) {
  const [value, setValue] = useState(initialValue);

  function handleSubmit(event) {
    event.preventDefault();
    onSearch(value.trim());
  }

  function handleClear() {
    setValue("");
    onSearch("");
  }

  return (
    <Stack
      component="form"
      direction={{ xs: "column", sm: "row" }}
      spacing={2}
      onSubmit={handleSubmit}
    >
      <TextField
        fullWidth
        label="Search products"
        placeholder="Name, SKU, description or category"
        value={value}
        disabled={disabled}
        onChange={(event) => setValue(event.target.value)}
        slotProps={{
          input: {
            startAdornment: (
              <InputAdornment position="start">
                <SearchIcon />
              </InputAdornment>
            ),
          },
        }}
      />

      <Button
        type="submit"
        variant="contained"
        disabled={disabled}
        sx={{ minWidth: 120 }}
      >
        Search
      </Button>

      <Button
        type="button"
        variant="outlined"
        disabled={disabled || value.length === 0}
        onClick={handleClear}
      >
        Clear
      </Button>
    </Stack>
  );
}