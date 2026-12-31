import { useEffect, useState } from "react";
import { toast } from "sonner";
import { copyText } from "@/lib/clipboard";

export interface CopyableTextProps {
  text: string;
  className?: string;
}

/** Truncated text with a keyboard- and pointer-accessible preview and click-to-copy. */
export function CopyableText({ text, className = "" }: CopyableTextProps) {
  const [hovered, setHovered] = useState(false);
  const [focused, setFocused] = useState(false);
  const [dismissed, setDismissed] = useState(false);
  const showPreview = (hovered || focused) && !dismissed;
  useEffect(() => {
    if (!showPreview) return;
    const dismiss = (event: KeyboardEvent) => {
      if (event.key === "Escape") setDismissed(true);
    };
    document.addEventListener("keydown", dismiss);
    return () => document.removeEventListener("keydown", dismiss);
  }, [showPreview]);

  const handleCopy = async () => {
    if (await copyText(text)) {
      toast.success("Copied to clipboard", { duration: 2000 });
    } else {
      toast.error("Couldn't copy to clipboard");
    }
  };

  return (
    <span
      className="relative inline-block max-w-full align-middle"
      onPointerEnter={(event) => {
        if (event.pointerType === "touch") return;
        setHovered(true);
        setDismissed(false);
      }}
      onPointerLeave={() => setHovered(false)}
    >
      <button
        type="button"
        onClick={handleCopy}
        onFocus={(event) => {
          setFocused(event.currentTarget.matches(":focus-visible"));
          setDismissed(false);
        }}
        onBlur={() => setFocused(false)}
        aria-label={`Copy ${text}`}
        className={`block max-w-full truncate text-left decoration-dotted underline-offset-2 hover:underline ${className}`}
      >
        {text}
      </button>
      {/* The button already exposes the full value; do not announce the preview twice. */}
      <span
        aria-hidden="true"
        className={`absolute bottom-full left-0 z-10 max-w-xs pb-1 ${showPreview ? "block" : "hidden"}`}
      >
        <span className="block whitespace-normal break-all rounded-md border bg-popover px-2 py-1 text-xs text-popover-foreground shadow-lg">
          {text}
        </span>
      </span>
    </span>
  );
}
