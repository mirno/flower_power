import { useAuth } from "react-oidc-context";
import App from "../App";
import { REQUIRED_BID_SCOPE } from "../lib/constants";
import type { AuthUiState, SessionIdentity } from "../types/session";

function getProfileString(
  profile: Record<string, unknown> | undefined,
  key: string,
): string | undefined {
  if (!profile) {
    return undefined;
  }

  const value = profile[key];

  return typeof value === "string" ? value : undefined;
}

export function OAuthShell() {
  const auth = useAuth();
  const profile = auth.user?.profile as Record<string, unknown> | undefined;

  const identity: SessionIdentity = {
    mode: "oauth2",
    userId: getProfileString(profile, "sub") ?? "anonymous",
    displayName:
      getProfileString(profile, "preferred_username") ??
      getProfileString(profile, "name") ??
      "Auction User",
    isAuthenticated: auth.isAuthenticated,
    canBid:
      auth.isAuthenticated &&
      new Set(auth.user?.scopes ?? []).has(REQUIRED_BID_SCOPE),
  };

  const authUi: AuthUiState = {
    isOAuthEnabled: true,
    isLoading: auth.isLoading || Boolean(auth.activeNavigator),
    errorMessage: auth.error?.message,
    onLogin: () => {
      void auth.signinRedirect();
    },
    onLogout: () => {
      void auth.signoutRedirect();
    },
  };

  return <App identity={identity} authUi={authUi} />;
}
