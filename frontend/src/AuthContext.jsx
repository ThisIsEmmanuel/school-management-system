
import { createContext, useContext, useState } from 'react';

const AuthContext = createContext(null);

function readSavedAuth() {
  try {
    const saved = localStorage.getItem('sms_auth');

    if (!saved) return null;

    const parsed = JSON.parse(saved);

    // A valid session must contain both a token and a user object.
    if (
      !parsed ||
      typeof parsed.token !== 'string' ||
      !parsed.token.trim() ||
      !parsed.user ||
      typeof parsed.user !== 'object' ||
      Array.isArray(parsed.user)
    ) {
      localStorage.removeItem('sms_auth');
      return null;
    }

    return parsed;
  } catch {
    // Handle malformed JSON or unavailable browser storage.
    try {
      localStorage.removeItem('sms_auth');
    } catch {
      // Storage may be unavailable; continue without a saved session.
    }

    return null;
  }
}

export function AuthProvider({ children }) {
  const [auth, setAuth] = useState(readSavedAuth);

  function login(token, user) {
    const value = { token, user };

    setAuth(value);

    try {
      localStorage.setItem('sms_auth', JSON.stringify(value));
    } catch {
      // The current session can still work until the page is refreshed.
    }
  }

  function logout() {
    setAuth(null);

    try {
      localStorage.removeItem('sms_auth');
    } catch {
      // Continue logging out even if browser storage is unavailable.
    }
  }

  return (
    <AuthContext.Provider value={{ auth, login, logout }}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  return useContext(AuthContext);
}
