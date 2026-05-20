import { useCallback, useEffect, useRef, useState } from "react";

export function useEngineeringToast() {
  const [message, setMessage] = useState("");
  const [show, setShow] = useState(false);
  const timeoutRef = useRef<number | null>(null);

  const clearTimer = useCallback(() => {
    if (timeoutRef.current !== null) {
      window.clearTimeout(timeoutRef.current);
      timeoutRef.current = null;
    }
  }, []);

  const toast = useCallback((msg: string) => {
    clearTimer();
    setMessage(msg);
    setShow(true);
    timeoutRef.current = window.setTimeout(() => {
      setShow(false);
      timeoutRef.current = null;
    }, 2200);
  }, [clearTimer]);

  useEffect(() => clearTimer, [clearTimer]);

  return { message, show, toast };
}
