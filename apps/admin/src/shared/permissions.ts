export const staffPermissions = {
  billingRead: "billing.read",
  billingManage: "billing.manage",
  trialsRead: "trials.read",
  trialsManage: "trials.manage",
  usersRead: "users.read",
  workspacesRead: "workspaces.read",
  operationsRead: "operations.read",
  adminsRead: "admins.read",
  adminsManage: "admins.manage",
  auditRead: "audit.read",
  requestsRead: "security.requests.read",
  requestIdentifiers: "security.requests.identifiers",
  supportAccess: "support.access_customer_view",
  supportRead: "support.read",
  supportRespond: "support.respond",
} as const;

export const staffRoles = [
  "admin",
  "super_admin",
  "support_agent",
  "operations_agent",
  "billing_administrator",
  "auditor",
] as const;
