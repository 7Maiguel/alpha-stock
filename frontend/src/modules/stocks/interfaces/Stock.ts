export interface StockDTO {
  id: number;
  ticker: string;
  company: string;
  brokerage: string;
  action: string;
  rating_from: string;
  rating_to: string;
  target_from: number;
  target_to: number;
}

export interface Stock {
  id: number;
  ticker: string;
  company: string;
  brokerage: string;
  action: string;
  ratingFrom: string;
  ratingTo: string;
  targetFrom: string;
  targetTo: string;
}
