import type { Preview } from "@storybook/nextjs-vite";
// import nextIntl from "./next-intl";
import { NextIntlClientProvider } from "next-intl";
import en from "../src/shared/i18n/messages/en.json";
import vi from "../src/shared/i18n/messages/vi.json";
import "../app/globals.css";

const messagesByLocale = { en, vi } as const;
type Locale = keyof typeof messagesByLocale;

const preview: Preview = {
  decorators: [
    (Story, ctx) => {
      const locale = (ctx.globals.locale ?? "vi") as Locale;
      const messages = messagesByLocale[locale] ?? vi;

      return (
        <NextIntlClientProvider
          locale={locale}
          messages={messages}
          timeZone="Asia/Ho_Chi_Minh"
        >
          <Story />
        </NextIntlClientProvider>
      );
    },
  ],
  initialGlobals: {
    locale: "vi",
    locales: {
      en: "English",
      vi: "Tiếng Việt",
    },
  },
  parameters: {
    nextjs: {
      appDirectory: true,
    },

    controls: {
      matchers: {
        color: /(background|color)$/i,
        date: /Date$/i,
      },
    },

    a11y: {
      // 'todo' - show a11y violations in the test UI only
      // 'error' - fail CI on a11y violations
      // 'off' - skip a11y checks entirely
      test: "todo",
    },
    // nextIntl,
  },
  globalTypes: {
    locale: {
      name: "Locale",
      description: "Internationalization locale",
      defaultValue: "vi",
      toolbar: {
        icon: "globe",
        items: [
          { value: "vi", title: "Tiếng Việt" },
          { value: "en", title: "English" },
        ],
      },
    },
  },
};

export default preview;
