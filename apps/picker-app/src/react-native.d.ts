declare module "react-native" {
  export const Platform: {
    OS: string;
  };

  export const AppState: {
    addEventListener(event: "change", listener: (state: string) => void): { remove(): void };
  };

  export const Linking: {
    addEventListener(event: "url", listener: (event: { url: string }) => void): { remove(): void };
  };
}
