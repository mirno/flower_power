import { Fragment } from "react";
import { CLOCK_DOT_COUNT } from "../lib/constants";

interface AuctionClockProps {
  currentPriceCents: number;
  bidColorByAmount: Record<number, string>;
}

function positionFromAngle(angleDegrees: number, radiusPercent: number) {
  const radians = (angleDegrees * Math.PI) / 180;

  return {
    left: `${50 + Math.cos(radians) * radiusPercent}%`,
    top: `${50 + Math.sin(radians) * radiusPercent}%`,
  };
}

function formatAmount(cents: number): string {
  return `€${(cents / 100).toFixed(2)}`;
}

export function AuctionClock({
  currentPriceCents,
  bidColorByAmount,
}: AuctionClockProps) {
  const activeDot = Math.max(1, Math.min(CLOCK_DOT_COUNT, currentPriceCents));
  const needleAngle = (activeDot / CLOCK_DOT_COUNT) * 360 - 90;

  return (
    <div className="panel relative overflow-hidden">
      <h2 className="label mb-3">Round Auction Clock</h2>
      <div className="relative mx-auto aspect-square w-full max-w-[520px] rounded-full border border-petal-ink/20 bg-gradient-to-br from-white via-petal-bg to-petal-surface shadow-clock">
        <div
          className="absolute left-1/2 top-1/2 h-[38%] w-1 origin-bottom rounded-full bg-petal-warm"
          style={{
            transform: `translate(-50%, -100%) rotate(${needleAngle}deg)`,
          }}
        />

        <div className="absolute left-1/2 top-1/2 z-10 flex h-32 w-32 -translate-x-1/2 -translate-y-1/2 flex-col items-center justify-center rounded-full border border-petal-ink/20 bg-white/90 text-center shadow-lg">
          <p className="text-xs uppercase tracking-[0.18em] text-petal-ink/60">Current Bid</p>
          <p className="font-display text-4xl text-petal-accent">{formatAmount(currentPriceCents)}</p>
        </div>

        {Array.from({ length: CLOCK_DOT_COUNT }, (_, index) => {
          const slot = index + 1;
          const angle = (slot / CLOCK_DOT_COUNT) * 360 - 90;
          const dotPosition = positionFromAngle(angle, 42);
          const labelPosition = positionFromAngle(angle, 48);
          const isMajorMark = slot % 10 === 0;
          const isActive = slot <= activeDot;
          const bidColor = bidColorByAmount[slot];

          return (
            <Fragment key={slot}>
              <span
                className="absolute h-2.5 w-2.5 -translate-x-1/2 -translate-y-1/2 rounded-full border"
                style={{
                  ...dotPosition,
                  backgroundColor: bidColor ?? (isActive ? "#1d6f5f" : "rgba(255,255,255,0.9)"),
                  borderColor: isActive ? "#1d6f5f" : "rgba(36,59,47,0.2)",
                  boxShadow: bidColor ? `0 0 0 3px ${bidColor}33` : "none",
                }}
                aria-hidden="true"
              />
              {isMajorMark ? (
                <span
                  className="absolute -translate-x-1/2 -translate-y-1/2 font-display text-xs text-petal-ink/70"
                  style={labelPosition}
                  aria-hidden="true"
                >
                  {slot}
                </span>
              ) : null}
            </Fragment>
          );
        })}
      </div>
      <p className="mt-4 text-sm text-petal-ink/70">
        100 dots represent clock positions. Number labels are shown only at each 10th mark.
      </p>
    </div>
  );
}
