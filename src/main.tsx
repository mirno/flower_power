import React from "react";
import ReactDOM from "react-dom/client";
import { AuthProvider } from "react-oidc-context";
import App from "./App";
import { createOidcConfig, isOAuthConfigured } from "./auth/oauthConfig";
import { OAuthShell } from "./auth/OAuthShell";
import type { AuthUiState, SessionIdentity } from "./types/session";
import "./index.css";

const demoIdentity: SessionIdentity = {
  mode: "demo",
  userId: "demo-bidder",
  displayName: "Demo Bidder",
  isAuthenticated: true,
  canBid: true,
};

const demoAuthUi: AuthUiState = {
  isOAuthEnabled: false,
  isLoading: false,
};

const rootElement = document.getElementById("root");

if (!rootElement) {
  throw new Error("Root element with id 'root' was not found.");
}

const root = ReactDOM.createRoot(rootElement);

if (isOAuthConfigured()) {
  const oidcConfig = createOidcConfig();

  root.render(
    <React.StrictMode>
      <AuthProvider {...oidcConfig}>
        <OAuthShell />
      </AuthProvider>
    </React.StrictMode>,
  );
} else {
  root.render(
    <React.StrictMode>
      <App identity={demoIdentity} authUi={demoAuthUi} />
    </React.StrictMode>,
  );
}
