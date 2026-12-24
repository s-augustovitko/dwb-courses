import type {
  DietaryPreference,
  PaymentMethod,
  RegistrationStatus,
} from "./registration";

export type DashboardEarning = {
  currencyCode: string;
  totalCents: number;
  paidCents: number;
};

type DashboardStatusCount = {
  status: RegistrationStatus;
  people: number;
};

type DashboardSessionCount = {
  sessionId: string;
  name: string;
  sessionDate: string;
  formTitle: string;
  status: RegistrationStatus;
  people: number;
};

type DashboardMealCount = {
  mealId: string;
  name: string;
  mealDate: string;
  formTitle: string;
  status: RegistrationStatus;
  /** Empty when the person did not pick one. */
  dietaryPreference: DietaryPreference | "";
  people: number;
};

type DashboardPaymentTotal = {
  currencyCode: string;
  currencyName: string;
  method: PaymentMethod;
  status: RegistrationStatus;
  amountCents: number;
};

export type Dashboard = {
  earnings: DashboardEarning[];
  statuses: DashboardStatusCount[];
  sessions: DashboardSessionCount[];
  meals: DashboardMealCount[];
  payments: DashboardPaymentTotal[];
  /** How many forms one filter may pick. */
  maxFormIds: number;
};
