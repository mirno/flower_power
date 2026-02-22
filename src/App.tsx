import { useEffect, useMemo, useState } from "react";
import { AuctionClock } from "./components/AuctionClock";
import { BidControls } from "./components/BidControls";
import { BidStackPanel } from "./components/BidStackPanel";
import { FlowerCard } from "./components/FlowerCard";
import { flowerLots } from "./data/flowerLots";
import {
  AUCTION_TICK_MS,
  BID_STEP_CENTS,
  MAX_BID_CENTS,
  MIN_BID_CENTS,
} from "./lib/constants";
import { BidStack } from "./lib/bidStack";
import { useAuctionClock } from "./hooks/useAuctionClock";
import type { BidEntry } from "./types/auction";
import type { AuthUiState, SessionIdentity } from "./types/session";

interface AppProps {
  identity: SessionIdentity;
  authUi: AuthUiState;
}

const SELECTED_COLOR_STORAGE_KEY = "flower-power:selected-color";
const DEFAULT_LOT = flowerLots[0];

if (!DEFAULT_LOT) {
  throw new Error("At least one flower lot is required.");
}

function getBidStorageKey(lotId: string): string {
  return `flower-power:bids:${lotId}`;
}

function formatAmount(cents: number): string {
  return `€${(cents / 100).toFixed(2)}`;
}

function createBidId(): string {
  if (typeof crypto !== "undefined" && "randomUUID" in crypto) {
    return crypto.randomUUID();
  }

  return `${Date.now()}-${Math.random().toString(16).slice(2)}`;
}

function parseBidEntry(value: unknown): BidEntry | null {
  if (!value || typeof value !== "object") {
    return null;
  }

  const item = value as Partial<BidEntry>;

  if (
    typeof item.id !== "string" ||
    typeof item.bidderId !== "string" ||
    typeof item.bidderName !== "string" ||
    typeof item.amountCents !== "number" ||
    typeof item.color !== "string" ||
    typeof item.createdAtIso !== "string"
  ) {
    return null;
  }

  return {
    id: item.id,
    bidderId: item.bidderId,
    bidderName: item.bidderName,
    amountCents: item.amountCents,
    color: item.color,
    createdAtIso: item.createdAtIso,
  };
}

function loadBidStack(lotId: string): BidStack<BidEntry> {
  try {
    const raw = window.localStorage.getItem(getBidStorageKey(lotId));

    if (!raw) {
      return new BidStack<BidEntry>();
    }

    const parsed = JSON.parse(raw);

    if (!Array.isArray(parsed)) {
      return new BidStack<BidEntry>();
    }

    const safeBids = parsed
      .map(parseBidEntry)
      .filter((entry): entry is BidEntry => entry !== null);

    return BidStack.from(safeBids);
  } catch {
    return new BidStack<BidEntry>();
  }
}

function saveBidStack(lotId: string, stack: BidStack<BidEntry>): void {
  try {
    window.localStorage.setItem(
      getBidStorageKey(lotId),
      JSON.stringify(stack.serialize()),
    );
  } catch {
    // Persisting bids is best effort in this POC.
  }
}

function loadSelectedColor(): string {
  try {
    return window.localStorage.getItem(SELECTED_COLOR_STORAGE_KEY) ?? "#D7263D";
  } catch {
    return "#D7263D";
  }
}

function saveSelectedColor(color: string): void {
  try {
    window.localStorage.setItem(SELECTED_COLOR_STORAGE_KEY, color);
  } catch {
    // Persisting selected color is best effort in this POC.
  }
}

function App({ identity, authUi }: AppProps) {
  const [selectedLotId, setSelectedLotId] = useState(DEFAULT_LOT.id);
  const selectedLot =
    flowerLots.find((lot) => lot.id === selectedLotId) ?? DEFAULT_LOT;

  const {
    currentPriceCents,
    isRunning,
    start: startClock,
    pause: pauseClock,
    reset: resetClock,
  } = useAuctionClock({
    minPriceCents: MIN_BID_CENTS,
    maxPriceCents: MAX_BID_CENTS,
    stepCents: BID_STEP_CENTS,
    tickMs: AUCTION_TICK_MS,
  });

  const [selectedAmountCents, setSelectedAmountCents] = useState(MIN_BID_CENTS);
  const [selectedColor, setSelectedColor] = useState(loadSelectedColor);
  const [bidStack, setBidStack] = useState(() => loadBidStack(DEFAULT_LOT.id));
  const [feedback, setFeedback] = useState<string>();

  useEffect(() => {
    saveSelectedColor(selectedColor);
  }, [selectedColor]);

  useEffect(() => {
    setBidStack(loadBidStack(selectedLot.id));
    setSelectedAmountCents(MIN_BID_CENTS);
    setFeedback(undefined);
    resetClock();
  }, [resetClock, selectedLot.id]);

  useEffect(() => {
    saveBidStack(selectedLot.id, bidStack);
  }, [bidStack, selectedLot.id]);

  useEffect(() => {
    if (selectedAmountCents > currentPriceCents) {
      setSelectedAmountCents(currentPriceCents);
    }
  }, [currentPriceCents, selectedAmountCents]);

  const bidsTopFirst = useMemo(
    () => bidStack.toArray({ topFirst: true }),
    [bidStack],
  );

  const bidColorByAmount = useMemo(() => {
    const map: Record<number, string> = {};

    for (const bid of bidStack.toArray()) {
      map[bid.amountCents] = bid.color;
    }

    return map;
  }, [bidStack]);

  function placeBid() {
    if (!identity.isAuthenticated) {
      setFeedback("Sign in before placing bids.");
      return;
    }

    if (!identity.canBid) {
      setFeedback("User token does not include the required bid scope.");
      return;
    }

    if (selectedAmountCents > currentPriceCents) {
      setFeedback(
        `Clock has not reached ${formatAmount(selectedAmountCents)} yet.`,
      );
      return;
    }

    const bid: BidEntry = {
      id: createBidId(),
      bidderId: identity.userId,
      bidderName: identity.displayName,
      amountCents: selectedAmountCents,
      color: selectedColor,
      createdAtIso: new Date().toISOString(),
    };

    setBidStack((previous) => previous.push(bid));
    setFeedback(
      `Bid ${formatAmount(selectedAmountCents)} pushed to stack for ${selectedLot.name}.`,
    );
  }

  function popLastBid() {
    setBidStack((previous) => {
      const result = previous.pop();

      if (result.value) {
        setFeedback(
          `Removed ${formatAmount(result.value.amountCents)} from stack top.`,
        );
      } else {
        setFeedback("Stack already empty.");
      }

      return result.stack;
    });
  }

  return (
    <div className="min-h-screen bg-[radial-gradient(circle_at_12%_8%,#fffef9_0%,#f4f6ed_50%,#dae4d5_100%)] font-body text-petal-ink">
      <div className="mx-auto max-w-7xl px-4 py-8 lg:px-6">
        <header className="panel mb-6">
          <div className="flex flex-wrap items-start justify-between gap-4">
            <div>
              <p className="label mb-2">Flower Power</p>
              <h1 className="font-display text-4xl leading-tight text-petal-ink lg:text-5xl">
                Clock Auction POC
              </h1>
              <p className="mt-2 max-w-2xl text-sm text-petal-ink/70">
                Inspired by Dutch flower auction clocks with stacked bids,
                discrete 10-cent steps, and a round 100-dot clock face.
              </p>
            </div>
            <div className="min-w-64 rounded-xl border border-petal-ink/15 bg-white px-4 py-3 text-sm">
              <p className="label mb-1">Session</p>
              <p className="font-semibold text-petal-ink">
                {identity.displayName}
              </p>
              <p className="text-petal-ink/60">
                {identity.mode === "oauth2" ? "OAuth2" : "Demo"} mode
              </p>
              {authUi.errorMessage ? (
                <p className="mt-2 rounded-md bg-red-100 px-2 py-1 text-xs text-red-700">
                  {authUi.errorMessage}
                </p>
              ) : null}
              <div className="mt-3 flex flex-wrap gap-2">
                {authUi.isOAuthEnabled ? (
                  identity.isAuthenticated ? (
                    <button
                      type="button"
                      onClick={authUi.onLogout}
                      className="rounded-lg border border-petal-ink/20 bg-white px-3 py-1.5 text-xs font-semibold text-petal-ink"
                    >
                      Sign out
                    </button>
                  ) : (
                    <button
                      type="button"
                      onClick={authUi.onLogin}
                      disabled={authUi.isLoading}
                      className="rounded-lg bg-petal-accent px-3 py-1.5 text-xs font-semibold text-white disabled:cursor-not-allowed disabled:bg-petal-accent/40"
                    >
                      {authUi.isLoading ? "Connecting..." : "Sign in"}
                    </button>
                  )
                ) : (
                  <span className="rounded-lg bg-petal-bg px-3 py-1.5 text-xs text-petal-ink/70">
                    OAuth not configured. Running demo user.
                  </span>
                )}
              </div>
            </div>
          </div>
        </header>

        <main className="grid gap-6 lg:grid-cols-[minmax(0,1.15fr)_minmax(0,0.85fr)]">
          <section className="space-y-6">
            <div className="panel">
              <label className="label mb-2 block" htmlFor="lot-selector">
                Active Flower Lot
              </label>
              <select
                id="lot-selector"
                value={selectedLot.id}
                onChange={(event) => setSelectedLotId(event.target.value)}
                className="w-full rounded-xl border border-petal-ink/20 bg-white px-3 py-2 text-sm text-petal-ink outline-none ring-petal-accent transition focus:ring-2"
              >
                {flowerLots.map((lot) => (
                  <option key={lot.id} value={lot.id}>
                    {lot.name} ({lot.id})
                  </option>
                ))}
              </select>
            </div>

            <FlowerCard lot={selectedLot} />

            <BidControls
              currentPriceCents={currentPriceCents}
              selectedAmountCents={selectedAmountCents}
              selectedColor={selectedColor}
              canBid={identity.canBid}
              isAuthenticated={identity.isAuthenticated}
              isOAuthEnabled={authUi.isOAuthEnabled}
              isClockRunning={isRunning}
              feedback={feedback}
              onAmountChange={setSelectedAmountCents}
              onColorChange={setSelectedColor}
              onBid={placeBid}
              onUndoLastBid={popLastBid}
              onStartClock={startClock}
              onPauseClock={pauseClock}
              onResetClock={resetClock}
            />

            <BidStackPanel bidsTopFirst={bidsTopFirst} />
          </section>

          <section>
            <AuctionClock
              currentPriceCents={currentPriceCents}
              bidColorByAmount={bidColorByAmount}
            />
          </section>
        </main>
      </div>
    </div>
  );
}

export default App;
