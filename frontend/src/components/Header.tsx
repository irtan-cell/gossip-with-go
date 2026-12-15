import AppBar from "@mui/material/AppBar";
import Box from "@mui/material/Box";
import Button from "@mui/material/Button";
import Toolbar from "@mui/material/Toolbar";
import Typography from "@mui/material/Typography";
import { Link } from "react-router-dom";

function Header() {
  return (
    <>
      <AppBar position="fixed">
        <Toolbar sx={{ gap: 1 }}>
          <Typography
            component={Link}
            to="/"
            variant="h6"
            sx={{
              color: "inherit",
              textDecoration: "none",
            }}
          >
            Gossip with Go
          </Typography>

          <Box sx={{ flexGrow: 1 }} />

          <Button
            component={Link}
            to="/register"
            variant="contained"
            sx={{
              backgroundColor: "primary.dark",
            }}
          >
            Register
          </Button>
          <Button
            component={Link}
            to="/login"
            variant="contained"
            sx={{
              backgroundColor: "primary.light",
            }}
          >
            Log in
          </Button>
        </Toolbar>
      </AppBar>

      {/* Offset content below the fixed app bar. */}
      <Toolbar />
    </>
  );
}

export default Header;
