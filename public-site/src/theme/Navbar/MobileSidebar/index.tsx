import { useEffect } from "react";
import { useNavbarMobileSidebar } from "@docusaurus/theme-common/internal";
import MobileSidebar from "@theme-original/Navbar/MobileSidebar";

export default function SiteMobileSidebar() {
  const { shown, toggle } = useNavbarMobileSidebar();
  useEffect(() => {
    if (!shown) return;
    const sidebar = document.querySelector<HTMLElement>(".navbar-sidebar");
    const opener = document.querySelector<HTMLElement>(".navbar__toggle");
    if (!sidebar) return;
    const close = sidebar.querySelector<HTMLElement>(".navbar-sidebar__close");
    let frame: number;
    const focusMenu = () => {
      if (!close || sidebar.contains(document.activeElement)) return;
      if (getComputedStyle(close).visibility === "visible") close.focus({ preventScroll: true });
      else frame = requestAnimationFrame(focusMenu);
    };
    frame = requestAnimationFrame(focusMenu);
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        event.preventDefault();
        opener?.focus();
        toggle();
      } else if (event.key === "Tab") {
        const items = Array.from(sidebar.querySelectorAll<HTMLElement>("a[href], button, [tabindex='0']"))
          .filter(item => item.tabIndex >= 0 && !item.closest("[inert]") && item.checkVisibility({ visibilityProperty: true }));
        const first = items[0];
        const last = items.at(-1);
        if (document.activeElement === (event.shiftKey ? first : last)) {
          event.preventDefault();
          (event.shiftKey ? last : first)?.focus();
        }
      }
    };
    document.addEventListener("keydown", onKey);
    return () => {
      cancelAnimationFrame(frame);
      document.removeEventListener("keydown", onKey);
      if (sidebar.contains(document.activeElement)) opener?.focus();
    };
  }, [shown, toggle]);
  return <MobileSidebar />;
}
