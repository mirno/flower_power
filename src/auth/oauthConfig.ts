import type { AuthProviderProps } from "react-oidc-context";

const authority = import.meta.env.VITE_OAUTH_AUTHORITY as string | undefined;
const clientId = import.meta.env.VITE_OAUTH_CLIENT_ID as string | undefined;
const scope = (import.meta.env.VITE_OAUTH_SCOPE as string | undefined) ??
  "openid profile email auction:bid";
const redirectPath =
  (import.meta.env.VITE_OAUTH_REDIRECT_PATH as string | undefined) ?? "/";
const postLogoutRedirectPath =
  (import.meta.env.VITE_OAUTH_POST_LOGOUT_REDIRECT_PATH as string | undefined) ??
  "/";

function normalizePath(path: string): string {
  if (path.startsWith("/")) {
    return path;
  }

  return `/${path}`;
}

export function isOAuthConfigured(): boolean {
  return Boolean(authority && clientId);
}

export function createOidcConfig(): AuthProviderProps {
  if (!authority || !clientId) {
    throw new Error(
      "Missing OAuth configuration. Define VITE_OAUTH_AUTHORITY and VITE_OAUTH_CLIENT_ID.",
    );
  }

  return {
    authority,
    client_id: clientId,
    redirect_uri: `${window.location.origin}${normalizePath(redirectPath)}`,
    post_logout_redirect_uri: `${window.location.origin}${normalizePath(postLogoutRedirectPath)}`,
    scope,
    response_type: "code",
    monitorSession: true,
    automaticSilentRenew: true,
    loadUserInfo: true,
    onSigninCallback: () => {
      const cleanUrl = `${window.location.pathname}${window.location.hash}`;
      window.history.replaceState({}, document.title, cleanUrl);
    },
  };
}
