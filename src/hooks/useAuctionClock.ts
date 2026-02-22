import { useCallback, useEffect, useState } from "react";

interface UseAuctionClockArgs {
  minPriceCents: number;
  maxPriceCents: number;
  stepCents: number;
  tickMs: number;
}

export function useAuctionClock({
  minPriceCents,
  maxPriceCents,
  stepCents,
  tickMs,
}: UseAuctionClockArgs) {
  const [currentPriceCents, setCurrentPriceCents] = useState(minPriceCents);
  const [isRunning, setIsRunning] = useState(true);

  const start = useCallback(() => {
    if (currentPriceCents >= maxPriceCents) {
      return;
    }

    setIsRunning(true);
  }, [currentPriceCents, maxPriceCents]);

  const pause = useCallback(() => {
    setIsRunning(false);
  }, []);

  const reset = useCallback(() => {
    setCurrentPriceCents(minPriceCents);
    setIsRunning(true);
  }, [minPriceCents]);

  useEffect(() => {
    if (!isRunning) {
      return;
    }

    const intervalId = window.setInterval(() => {
      setCurrentPriceCents((previous) => {
        const next = Math.min(previous + stepCents, maxPriceCents);

        if (next >= maxPriceCents) {
          setIsRunning(false);
        }

        return next;
      });
    }, tickMs);

    return () => {
      window.clearInterval(intervalId);
    };
  }, [isRunning, maxPriceCents, stepCents, tickMs]);

  return {
    currentPriceCents,
    isRunning,
    start,
    pause,
    reset,
  };
}
