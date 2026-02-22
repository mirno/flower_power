export type LightingStrategy = "indoor" | "outdoor";

export interface FlowerLot {
  id: string;
  name: string;
  species: string;
  companyName: string;
  country: string;
  location: string[];
  photoUrl: string;
  color: string;
  amount: number;
  stamLengthCmMin: number;
  ripeness: number;
  lightingStrategy: LightingStrategy;
  harvestDate: string;
  notes?: string;
}
