import { useEffect, useState } from "react";
import type { DefaultApi, StaffList } from "@fenlow/admin-api-client";
import { ProofForm } from "../../shared/proof-form";

import { staffPermissions, staffRoles } from "../../shared/permissions";

export function StaffDirectory({
  api,
  permissions,
  actor,
  superAdmin,
}: {
  api: DefaultApi;
  permissions: string[];
  actor: string;
  superAdmin: boolean;
}) {
  const [data, setData] = useState<StaffList | null>(null);
  const [message, setMessage] = useState("");
  const [action, setAction] = useState("");
  const [target, setTarget] = useState("");

  async function refresh() {
    setData(await api.listStaff());
  }

  useEffect(() => {
    let active = true;
    api
      .listStaff()
      .then((result) => {
        if (active) setData(result);
      })
      .catch(() => {
        if (active) setMessage("Staff directory unavailable.");
      });
    return () => {
      active = false;
    };
  }, [api]);

  async function perform(work: () => Promise<void>) {
    try {
      await work();
      setAction("");
      setMessage("Action completed.");
      await refresh();
    } catch {
      setMessage(
        "Action failed. Check permissions, confirmation and fresh MFA code.",
      );
      throw new Error("Staff action failed");
    }
  }

  const manage =
    superAdmin && permissions.includes(staffPermissions.adminsManage);

  return (
    <section>
      <p className="eyebrow">Security</p>
      <h1>Staff and permissions</h1>
      {message && <p role="status">{message}</p>}
      {!data && <p>Loading staff directory…</p>}
      <div className="result-list">
        {data?.members.map((member) => (
          <article key={member.id}>
            <strong>{member.email}</strong>
            <span>
              {member.role} {member.revoked ? "· Revoked" : ""}
            </span>
            {manage && !member.revoked && member.id !== actor && (
              <div className="header-actions">
                <button
                  className="secondary"
                  onClick={() => {
                    setTarget(member.id);
                    setAction("revoke");
                  }}
                >
                  Revoke
                </button>
                {member.role !== "super_admin" && (
                  <button
                    className="secondary"
                    onClick={() => {
                      setTarget(member.id);
                      setAction("permissions");
                    }}
                  >
                    Set permissions
                  </button>
                )}
              </div>
            )}
          </article>
        ))}
      </div>
      {manage && (
        <button onClick={() => setAction("invite")}>Invite staff</button>
      )}
      {data && action && (
        <section className="panel">
          <h2>
            {action === "invite"
              ? "Invite staff"
              : action === "revoke"
                ? "Revoke staff"
                : "Set permissions"}
          </h2>
          <ProofForm
            onConfirm={(proof, form) =>
              perform(async () => {
                const selected = form.getAll("permission").map(String);
                if (action === "invite") {
                  await api.inviteStaff({
                    staffInviteRequest: {
                      email: String(form.get("email")),
                      role: String(form.get("role")),
                      permissions: selected,
                      proof,
                    },
                  });
                } else if (action === "revoke") {
                  await api.revokeStaff({ id: target, staffProof: proof });
                } else {
                  await api.setStaffPermissions({
                    id: target,
                    staffPermissionsRequest: { permissions: selected, proof },
                  });
                }
              })
            }
          >
            {action === "invite" && (
              <>
                <label>
                  Verified user email
                  <input type="email" name="email" required />
                </label>
                <label>
                  Role
                  <select name="role">
                    {staffRoles.map((role) => (
                      <option key={role}>{role}</option>
                    ))}
                  </select>
                </label>
              </>
            )}
            {action !== "revoke" && (
              <fieldset>
                <legend>Explicit permissions</legend>
                {data.permissions.map((permission) => (
                  <label className="check" key={permission}>
                    <input
                      type="checkbox"
                      name="permission"
                      value={permission}
                    />
                    {permission}
                  </label>
                ))}
              </fieldset>
            )}
            {action === "permissions" && (
              <p>Saving replaces all assigned permissions.</p>
            )}
          </ProofForm>
          <button className="secondary" onClick={() => setAction("")}>
            Cancel
          </button>
        </section>
      )}
    </section>
  );
}
