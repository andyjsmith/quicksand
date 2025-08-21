export interface NetworkConfig {
  management: {
    bridge: string;
    ip: string;
  }
  isolated: {
    enabled: boolean;
  },
  internet: {
    enabled: boolean;
    bridge: string;
  },
  custom: [
    {
      name: string;
      enabled: boolean;
      bridge: string;
    }
  ]
}