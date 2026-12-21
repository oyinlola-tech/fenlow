import type { CSSProperties } from "react";

type DeviceStageProps = { width: number; height: number; children: React.ReactNode; label: string };

export function DeviceStage({ width, height, children, label }: DeviceStageProps) {
  const style = { "--stage-w": width, "--stage-h": height } as CSSProperties;
  return (
    <figure className="device-stage" aria-label={label}>
      <div className="device-stage-inner" style={style}>
        {children}
      </div>
    </figure>
  );
}
