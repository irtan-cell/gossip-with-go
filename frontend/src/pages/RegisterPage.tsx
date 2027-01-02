import { useState, type SubmitEvent } from "react";
import { Link, useNavigate } from "react-router-dom";

import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import Button from "@mui/material/Button";
import Stack from "@mui/material/Stack";
import TextField from "@mui/material/TextField";
import Typography from "@mui/material/Typography";

import { validateCredentials } from "../features/auth/validation";
import type { ErrorResponse } from "../types/api";

function RegisterPage() {
  const navigate = useNavigate();

  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");

  const [error, setError] = useState("");
  const [isSubmitting, setIsSubmitting] = useState(false);

  const handleRegister = async (event: SubmitEvent<HTMLFormElement>) => {
    event.preventDefault();
    setError("");
    const trimmedUsername = username.trim();
    const validationError = validateCredentials(trimmedUsername, password);
    if (validationError) {
      setError(validationError);
      return;
    }

    if (password !== confirmPassword) {
      setError("Passwords do not match.");
      return;
    }

    setIsSubmitting(true);

    try {
      const response = await fetch(
        "http://localhost:8080/api/v1/auth/register",
        {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
          },
          body: JSON.stringify({
            username: trimmedUsername,
            password,
          }),
        },
      );

      if (!response.ok) {
        const data: ErrorResponse = await response.json();
        setError(data.error);
        return;
      }

      navigate("/login");
    } catch (requestError) {
      console.error("Registration request failed:", requestError);
      setError("Unable to connect to the server. Please try again.");
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <Box
      component="form"
      onSubmit={handleRegister}
      sx={{
        maxWidth: 400,
        mx: "auto",
      }}
    >
      <Stack spacing={2}>
        <Typography variant="h4" component="h1">
          Register
        </Typography>
        <TextField
          id="username"
          label="Username"
          value={username}
          onChange={(event) => setUsername(event.target.value)}
          required
        />
        <TextField
          id="password"
          type="password"
          label="Password"
          value={password}
          onChange={(event) => setPassword(event.target.value)}
          required
        />
        <TextField
          id="confirm-password"
          type="password"
          label="Confirm password"
          value={confirmPassword}
          onChange={(event) => setConfirmPassword(event.target.value)}
          required
        />
        {error && <Alert severity="error">{error}</Alert>}
        <Typography variant="body2">
          Already registered? <Link to="/login">Login</Link>
        </Typography>
        <Button type="submit" variant="contained" disabled={isSubmitting}>
          {isSubmitting ? "Creating account..." : "Sign up"}
        </Button>
      </Stack>
    </Box>
  );
}

export default RegisterPage;
