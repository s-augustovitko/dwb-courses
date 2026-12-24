export type PaymentConfig = {
  provider: "culqi";
  publicKey: string;
  rsaId: string;
  rsaPublicKey: string;
  checkoutUrl: string;
  threeDsUrl: string;
};

type PayStatus = "PAID" | "REQUIRES_AUTHENTICATION" | "FAILED" | "PROCESSING";

export type PayResponse = { status: PayStatus; message: string };
