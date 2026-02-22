export interface SessionIdentity {
  mode: "demo" | "oauth2";
  userId: string;
  displayName: string;
  isAuthenticated: boolean;
  canBid: boolean;
}

export interface AuthUiState {
  isOAuthEnabled: boolean;
  isLoading: boolean;
  errorMessage?: string;
  onLogin?: () => void;
  onLogout?: () => void;
}
