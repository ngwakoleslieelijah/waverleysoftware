declare global {
  interface Window {
    ethereum?: {
      isMetaMask?: boolean;
      request: (...args: any[]) => Promise<any>;
      on: (event: string, callback: (...args: any[]) => void) => void;
      removeListener: (event: string, callback: (...args: any[]) => void) => void;
      removeAllListeners: (event?: string) => void;
      selectedAddress?: string | null;
    };
  }
}

export interface Certificate {
  tokenId: string;
  studentId: string;
  certificateHash: string;
  metadataURI: string;
  issuanceDate: number;
  isValid: boolean;
}

export interface CertificateMetadata {
  name: string;
  description: string;
  image: string;
  attributes: {
    course: string;
    grade: string;
    issueDate: string;
    validUntil?: string;
    achievementType: string;
  };
}

export {};