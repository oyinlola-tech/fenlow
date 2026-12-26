import { useState, type FormEvent } from "react";
import type {
  CustomerSearch as SearchResults,
  DefaultApi,
  SupportView,
} from "@fenlow/admin-api-client";
import { ProofForm } from "../../shared/proof-form";
import { staffPermissions } from "../../shared/permissions";

export function CustomerSearch({
  api,
  permissions,
  onSupport,
}: {
  api: DefaultApi;
  permissions: string[];
  onSupport: (view: SupportView) => void;
}) {
  const [results, setResults] = useState<SearchResults | null>(null);
  const [target, setTarget] = useState("");
  const [message, setMessage] = useState("");

  async function search(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const term = String(new FormData(event.currentTarget).get("q"));
    setMessage("");
    try {
      setResults(await api.searchCustomers({ q: term }));
    } catch {
      setMessage("Search failed.");
    }
  }

  return (
    <section>
      <p className="eyebrow">Customer support</p>
      <h1>Customer search</h1>
      <form className="search-form" onSubmit={search}>
        <input
          name="q"
          placeholder="Name, email or workspace ID"
          minLength={2}
          maxLength={120}
          required
        />
        <button>Search</button>
      </form>
      {message && <p role="alert">{message}</p>}
      {results && (
        <div className="result-list">
          {results.users.map((user) => (
            <article key={user.id}>
              <strong>{user.name}</strong>
              <span>{user.email}</span>
            </article>
          ))}
          {results.workspaces.map((workspace) => (
            <article key={workspace.id}>
              <strong>{workspace.name}</strong>
              <span>{workspace.id}</span>
              {permissions.includes(staffPermissions.supportAccess) && (
                <button
                  className="secondary"
                  onClick={() => setTarget(workspace.id)}
                >
                  Request support view
                </button>
              )}
            </article>
          ))}
          {!results.users.length && !results.workspaces.length && (
            <p>No results.</p>
          )}
        </div>
      )}
      {target && (
        <section className="panel">
          <h2>Authorize support access</h2>
          <p>
            Workspace {target}. Access expires after 15 minutes and is audited.
          </p>
          <ProofForm
            onConfirm={async (proof) => {
              try {
                const view = await api.startSupport({
                  staffSupportRequest: { workspaceId: target, proof },
                });
                onSupport(view);
                setTarget("");
                setMessage("");
              } catch {
                setMessage(
                  "Support access denied. Check your MFA code and permissions.",
                );
                throw new Error("Support access denied");
              }
            }}
          />
          <button className="secondary" onClick={() => setTarget("")}>
            Cancel
          </button>
        </section>
      )}
    </section>
  );
}
