import en from "../src/shared/i18n/messages/en.json";
import vi from "../src/shared/i18n/messages/vi.json";

const messagesByLocale: Record<string, any> = { en, vi };

const nextIntl = {
  defaultLocale: "vi",
  messagesByLocale,
};

export default nextIntl;
