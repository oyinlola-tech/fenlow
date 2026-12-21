"use client";

import { useEffect, useRef, useState } from "react";
import { workspaceRequest } from "../../lib/workspace-http";
import { Icon } from "../icon";

export function MediaThumbnail({
  workspaceId,
  mediaId,
  contentType,
}: {
  workspaceId: string;
  mediaId: string;
  contentType: string;
}) {
  const element = useRef<HTMLSpanElement>(null);
  const [url, setURL] = useState("");

  useEffect(() => {
    const target = element.current;
    if (!target) return;
    let active = true;
    const observer = new IntersectionObserver(([entry]) => {
      if (!entry.isIntersecting) return;
      observer.disconnect();
      workspaceRequest<{ url: string }>(
        workspaceId,
        `media/${encodeURIComponent(mediaId)}/preview/thumbnail`,
      )
        .then((result) => {
          if (active) setURL(result.url);
        })
        .catch(() => {});
    });
    observer.observe(target);
    return () => {
      active = false;
      observer.disconnect();
    };
  }, [workspaceId, mediaId]);

  return (
    <span ref={element} className="media-result-icon">
      {url ? (
        <img src={url} alt="" onError={() => setURL("")} />
      ) : (
        <Icon
          name={
            contentType.startsWith("image/")
              ? "images"
              : contentType.startsWith("video/")
                ? "video"
                : "file"
          }
          size={24}
        />
      )}
    </span>
  );
}
