import { RequestAudit } from "./request-audit";
import { useMemo, useState } from "react";
import { createStaffApi } from "../../shared/api";
import type { StaffSession } from "../../shared/session";
import { staffPermissions as permission } from "../../shared/permissions";
import { Overview } from "./overview";
import { CustomerSearch } from "./customer-search";
import { StaffDirectory } from "./staff-directory";
import { AuditLog } from "./audit-log";
import { SystemHealth } from "./system-health";
import type { SupportView } from "@fenlow/admin-api-client";
import { TrialCampaigns } from "./trial-campaigns";
import { BillingPrices } from "./billing-prices";
import { SupportBanner } from "./support-banner";

type Page =
  | "overview"
  | "customers"
  | "staff"
  | "audit"
  | "health"
  | "trials"
  | "pricing"
  | "requests";

export function OperationsWorkspace({ session }: { session: StaffSession }) {
  const [page, setPage] = useState<Page>("overview");
  const [support, setSupport] = useState<SupportView | null>(null);
  const api = useMemo(() => createStaffApi(session.token), [session.token]);
  const permissions = session.principal.permissions;
  const pages: { id: Page; label: string; permissions: string[] }[] = [
    {
      id: "overview",
      label: "Platform overview",
      permissions: [permission.operationsRead],
    },
    {
      id: "customers",
      label: "Customer search",
      permissions: [permission.usersRead, permission.workspacesRead],
    },
    {
      id: "staff",
      label: "Staff and permissions",
      permissions: [permission.adminsRead],
    },
    {
      id: "requests",
      label: "Request security",
      permissions: [permission.requestsRead],
    },
    { id: "audit", label: "Audit logs", permissions: [permission.auditRead] },
    {
      id: "health",
      label: "System health",
      permissions: [permission.operationsRead],
    },
    {
      id: "trials",
      label: "Trial campaigns",
      permissions: [permission.trialsRead],
    },
    {
      id: "pricing",
      label: "Starter pricing",
      permissions: [permission.billingRead, permission.billingManage],
    },
  ];
  const visible = pages.filter((item) =>
    item.permissions.some((permission) => permissions.includes(permission)),
  );
  const current =
    visible.find((item) => item.id === page)?.id ?? visible[0]?.id;

  return (
    <div className="admin-layout">
      <nav className="admin-nav" aria-label="Internal operations">
        <p className="eyebrow">Operations</p>
        {visible.map((item) => (
          <button
            key={item.id}
            aria-current={current === item.id ? "page" : undefined}
            className={current === item.id ? "selected" : "secondary"}
            onClick={() => setPage(item.id)}
          >
            {item.label}
          </button>
        ))}
      </nav>
      <main className="admin-content">
        {support && (
          <SupportBanner
            view={support}
            api={api}
            permissions={permissions}
            onEnd={() => setSupport(null)}
          />
        )}
        {!current && <p>No operations permissions assigned.</p>}
        {current === "overview" && <Overview api={api} />}
        {current === "customers" && (
          <CustomerSearch
            api={api}
            permissions={permissions}
            onSupport={setSupport}
          />
        )}
        {current === "staff" && (
          <StaffDirectory
            api={api}
            permissions={permissions}
            actor={session.principal.id}
            superAdmin={session.principal.role === "super_admin"}
          />
        )}
        {current === "requests" && (
          <RequestAudit
            token={session.token}
            identifiers={permissions.includes(permission.requestIdentifiers)}
          />
        )}
        {current === "audit" && <AuditLog api={api} />}
        {current === "health" && <SystemHealth api={api} />}
        {current === "trials" && (
          <TrialCampaigns
            token={session.token}
            manage={permissions.includes(permission.trialsManage)}
          />
        )}
        {current === "pricing" && (
          <BillingPrices
            token={session.token}
            manage={permissions.includes(permission.billingManage)}
          />
        )}
      </main>
    </div>
  );
}
