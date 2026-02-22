import {
  ALLOWED_BID_AMOUNTS_CENTS,
  BID_COLOR_OPTIONS,
  REQUIRED_BID_SCOPE,
} from "../lib/constants";

interface BidControlsProps {
  currentPriceCents: number;
  selectedAmountCents: number;
  selectedColor: string;
  canBid: boolean;
  isAuthenticated: boolean;
  isOAuthEnabled: boolean;
  isClockRunning: boolean;
  feedback?: string;
  onAmountChange: (value: number) => void;
  onColorChange: (value: string) => void;
  onBid: () => void;
  onUndoLastBid: () => void;
  onStartClock: () => void;
  onPauseClock: () => void;
  onResetClock: () => void;
}

function formatAmount(cents: number): string {
  return `€${(cents / 100).toFixed(2)}`;
}

export function BidControls({
  currentPriceCents,
  selectedAmountCents,
  selectedColor,
  canBid,
  isAuthenticated,
  isOAuthEnabled,
  isClockRunning,
  feedback,
  onAmountChange,
  onColorChange,
  onBid,
  onUndoLastBid,
  onStartClock,
  onPauseClock,
  onResetClock,
}: BidControlsProps) {
  const bidAmountReached = selectedAmountCents <= currentPriceCents;
  const canSubmitBid = canBid && isAuthenticated && bidAmountReached;

  return (
    <div className="panel">
      <h2 className="label mb-3">Bidding Console</h2>

      <div className="grid gap-5 lg:grid-cols-2">
        <div>
          <label className="label mb-2 block" htmlFor="bid-amount">
            Bid Amount
          </label>
          <select
            id="bid-amount"
            value={selectedAmountCents}
            onChange={(event) => onAmountChange(Number(event.target.value))}
            className="w-full rounded-xl border border-petal-ink/20 bg-white px-3 py-2 text-sm text-petal-ink outline-none ring-petal-accent transition focus:ring-2"
          >
            {ALLOWED_BID_AMOUNTS_CENTS.map((amount) => (
              <option
                key={amount}
                value={amount}
                disabled={amount > currentPriceCents}
              >
                {formatAmount(amount)} {amount > currentPriceCents ? "(wait for clock)" : ""}
              </option>
            ))}
          </select>
          <p className="mt-2 text-xs text-petal-ink/60">
            Clock currently allows bids up to {formatAmount(currentPriceCents)}.
          </p>
        </div>

        <div>
          <p className="label mb-2">Bid Color</p>
          <div className="flex flex-wrap gap-2">
            {BID_COLOR_OPTIONS.map((colorOption) => {
              const selected = colorOption.toLowerCase() === selectedColor.toLowerCase();

              return (
                <button
                  key={colorOption}
                  type="button"
                  onClick={() => onColorChange(colorOption)}
                  className="h-8 w-8 rounded-full border-2 transition"
                  style={{
                    backgroundColor: colorOption,
                    borderColor: selected ? "#1d6f5f" : "transparent",
                    boxShadow: selected ? "0 0 0 2px rgba(29,111,95,0.2)" : "none",
                  }}
                  aria-label={`Select bid color ${colorOption}`}
                />
              );
            })}
          </div>
          <p className="mt-2 text-xs text-petal-ink/60">
            Selected colors are reused and persisted in local storage.
          </p>
        </div>
      </div>

      <div className="mt-5 flex flex-wrap gap-3">
        <button
          type="button"
          onClick={onBid}
          disabled={!canSubmitBid}
          className="rounded-xl bg-petal-accent px-4 py-2 text-sm font-semibold text-white disabled:cursor-not-allowed disabled:bg-petal-accent/40"
        >
          Place Bid
        </button>
        <button
          type="button"
          onClick={onUndoLastBid}
          className="rounded-xl border border-petal-ink/20 bg-white px-4 py-2 text-sm font-semibold text-petal-ink"
        >
          Pop Last Bid
        </button>
      </div>

      <div className="mt-5 flex flex-wrap gap-3 border-t border-petal-ink/10 pt-4">
        <button
          type="button"
          onClick={onStartClock}
          disabled={isClockRunning}
          className="rounded-xl border border-petal-ink/20 bg-white px-4 py-2 text-sm font-semibold text-petal-ink disabled:cursor-not-allowed disabled:opacity-50"
        >
          Start Clock
        </button>
        <button
          type="button"
          onClick={onPauseClock}
          disabled={!isClockRunning}
          className="rounded-xl border border-petal-ink/20 bg-white px-4 py-2 text-sm font-semibold text-petal-ink disabled:cursor-not-allowed disabled:opacity-50"
        >
          Pause Clock
        </button>
        <button
          type="button"
          onClick={onResetClock}
          className="rounded-xl border border-petal-ink/20 bg-white px-4 py-2 text-sm font-semibold text-petal-ink"
        >
          Reset Auction
        </button>
      </div>

      {isOAuthEnabled && !isAuthenticated ? (
        <p className="mt-4 rounded-lg border border-amber-300/80 bg-amber-100/80 px-3 py-2 text-xs text-amber-900">
          Sign in through OAuth2 to bid.
        </p>
      ) : null}

      {isOAuthEnabled && isAuthenticated && !canBid ? (
        <p className="mt-4 rounded-lg border border-red-300/80 bg-red-100/80 px-3 py-2 text-xs text-red-900">
          Authenticated user lacks required scope `{REQUIRED_BID_SCOPE}`.
        </p>
      ) : null}

      {!bidAmountReached ? (
        <p className="mt-4 rounded-lg border border-amber-300/80 bg-amber-100/80 px-3 py-2 text-xs text-amber-900">
          Wait until the clock reaches {formatAmount(selectedAmountCents)}.
        </p>
      ) : null}

      {feedback ? (
        <p className="mt-4 rounded-lg border border-petal-ink/15 bg-white px-3 py-2 text-xs text-petal-ink/80">
          {feedback}
        </p>
      ) : null}
    </div>
  );
}
