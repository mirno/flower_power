export const BID_STEP_CENTS = 10;
export const MIN_BID_CENTS = 10;
export const MAX_BID_CENTS = 100;
export const CLOCK_DOT_COUNT = 100;
export const AUCTION_TICK_MS = 1400;
export const REQUIRED_BID_SCOPE = "auction:bid";

export const ALLOWED_BID_AMOUNTS_CENTS = Array.from(
  { length: MAX_BID_CENTS / BID_STEP_CENTS },
  (_, index) => (index + 1) * BID_STEP_CENTS,
);

export const BID_COLOR_OPTIONS = [
  "#D7263D",
  "#F46036",
  "#2E294E",
  "#1B998B",
  "#C5D86D",
  "#3A86FF",
  "#FF006E",
];
