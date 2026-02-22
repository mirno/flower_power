import type { FlowerLot } from "../types/flower";

interface FlowerCardProps {
  lot: FlowerLot;
}

export function FlowerCard({ lot }: FlowerCardProps) {
  return (
    <article className="panel overflow-hidden p-0">
      <img
        src={lot.photoUrl}
        alt={lot.name}
        className="h-56 w-full object-cover"
        loading="lazy"
      />
      <div className="space-y-4 p-5">
        <div>
          <h2 className="font-display text-3xl text-petal-ink">{lot.name}</h2>
          <p className="text-sm text-petal-ink/70">{lot.species}</p>
        </div>

        <dl className="grid grid-cols-2 gap-3 text-sm">
          <div>
            <dt className="label">Company</dt>
            <dd className="mt-1 text-petal-ink">{lot.companyName}</dd>
          </div>
          <div>
            <dt className="label">Country</dt>
            <dd className="mt-1 text-petal-ink">{lot.country}</dd>
          </div>
          <div>
            <dt className="label">Amount</dt>
            <dd className="mt-1 text-petal-ink">{lot.amount} stems</dd>
          </div>
          <div>
            <dt className="label">Min Stam Length</dt>
            <dd className="mt-1 text-petal-ink">{lot.stamLengthCmMin} cm</dd>
          </div>
          <div>
            <dt className="label">Ripeness</dt>
            <dd className="mt-1 text-petal-ink">{lot.ripeness}%</dd>
          </div>
          <div>
            <dt className="label">Lighting</dt>
            <dd className="mt-1 capitalize text-petal-ink">{lot.lightingStrategy}</dd>
          </div>
          <div>
            <dt className="label">Color</dt>
            <dd className="mt-1 text-petal-ink">{lot.color}</dd>
          </div>
          <div>
            <dt className="label">Locations</dt>
            <dd className="mt-1 text-petal-ink">{lot.location.join(", ")}</dd>
          </div>
        </dl>
      </div>
    </article>
  );
}
