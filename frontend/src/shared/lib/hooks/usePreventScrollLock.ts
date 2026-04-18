import { useLayoutEffect } from "react";

const usePreventScrollLock = () => {
  useLayoutEffect(() => {
    const handler = (e: Event) => {
      if (document.body.getAttribute("data-scroll-locked") === "1") {
        e.stopImmediatePropagation();
      }
    };

    const eventTypes = ["wheel", "scroll", "touchmove"] as const;

    const options = { capture: true, passive: false };
    eventTypes.forEach((type) => {
      window.addEventListener(type, handler, options);
    });

    return () => {
      eventTypes.forEach((type) => {
        window.removeEventListener(type, handler, options);
      });
    };
  }, []);
};

export default usePreventScrollLock;
