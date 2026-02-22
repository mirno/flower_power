import type { BidEntry } from "../types/auction";

interface BidStackPanelProps {
  bidsTopFirst: BidEntry[];
}

function formatAmount(cents: number): string {
  return `€${(cents / 100).toFixed(2)}`;
}

export function BidStackPanel({ bidsTopFirst }: BidStackPanelProps) {
  return (
    <div className="panel">
      <h2 className="label mb-3">Bid Stack (Top to Bottom)</h2>

      {bidsTopFirst.length === 0 ? (
        <p className="text-sm text-petal-ink/70">No bids yet for this lot.</p>
      ) : (
        <ul className="space-y-3">
          {bidsTopFirst.map((bid, index) => (
            <li
              key={bid.id}
              className="rounded-xl border border-petal-ink/10 bg-white p-3"
              style={{ borderLeftWidth: "8px", borderLeftColor: bid.color }}
            >
              <div className="flex flex-wrap items-center justify-between gap-2">
                <span className="font-semibold text-petal-ink">
                  {formatAmount(bid.amountCents)}
                </span>
                <span className="text-xs uppercase tracking-[0.14em] text-petal-ink/50">
                  {index === 0 ? "TOP" : `STACK ${bidsTopFirst.length - index}`}
                </span>
              </div>
              <p className="mt-1 text-sm text-petal-ink/80">{bid.bidderName}</p>
              <p className="mt-1 text-xs text-petal-ink/60">
                {new Date(bid.createdAtIso).toLocaleString()}
              </p>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
