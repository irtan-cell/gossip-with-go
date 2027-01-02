export function validateCredentials(
  username: string,
  password: string,
): string | null {
  if (username.length < 3 || username.length > 30) {
    return "Username must be between 3 and 30 characters.";
  }

  if (!/^[a-zA-Z0-9_]+$/.test(username)) {
    return "Username may only contain letters, digits, and underscores.";
  }

  if (password.length < 8) {
    return "Password must be at least 8 characters.";
  }

  if (new TextEncoder().encode(password).length > 72) {
    return "Password is too long.";
  }

  return null;
}
