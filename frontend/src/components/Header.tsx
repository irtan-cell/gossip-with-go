import AppBar from "@mui/material/AppBar";
import Box from "@mui/material/Box";
import Button from "@mui/material/Button";
import Toolbar from "@mui/material/Toolbar";
import Typography from "@mui/material/Typography";
import { Link } from "react-router-dom";

import { useAuth } from "../features/auth/useAuth";

function Header() {
  const { user, isLoading, logout } = useAuth();

  const handleLogout = async () => {
    await logout();
  };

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
          {!isLoading && !user && (
            <Box sx={{ display: "flex", alignItems: "center", gap: 1 }}>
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
            </Box>
          )}
          {!isLoading && user && (
            <Box sx={{ display: "flex", alignItems: "center", gap: 1 }}>
              <Typography variant="body1">{user.username}</Typography>
              <Button
                variant="contained"
                onClick={handleLogout}
                sx={{
                  backgroundColor: "primary.light",
                }}
              >
                Log out
              </Button>
            </Box>
          )}
        </Toolbar>
      </AppBar>

      {/* Offset content below the fixed app bar. */}
      <Toolbar />
    </>
  );
}

export default Header;
