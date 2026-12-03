import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Badge } from "../components/Badge";
import { Button } from "../components/Button";
import { ConfirmDialog } from "../components/ConfirmDialog";
import { TextField } from "../components/FormField";
import { CollectionStateBoundary } from "../components/states";
import { api, queryKeys } from "../lib/api/client";
import { asFailure, collectPages, PAGE_SIZE } from "../lib/api/queries";

type Organization = {
  id: string;
  name: string;
  domain?: string | null;
  status: "active" | "suspended";
  created_at: string;
};

export function InstanceOrganizationsPage() {
  const client = useQueryClient();
  const [createOpen, setCreateOpen] = useState(false);
  const [suspend, setSuspend] = useState<Organization | null>(null);
  const [name, setName] = useState("");
  const [domain, setDomain] = useState("");
  const [formError, setFormError] = useState<string | null>(null);

  const organizations = useQuery({
    queryKey: [...queryKeys.organizations, "instance"],
    queryFn: async () => {
      const result = await collectPages(async (token) => {
        const { data, error, response } = await api.GET("/v1/organizations", {
          params: { query: { page_size: PAGE_SIZE, ...(token ? { page_token: token } : {}) } },
        });
        if (error !== undefined) throw asFailure(error, response.status);
        return { items: data.organizations as Organization[], next: data.page_info?.next_page_token };
      });
      return result.items;
    },
  });

  const create = useMutation({
    mutationFn: async () => {
      const trimmedName = name.trim();
      if (trimmedName === "") throw new Error("Enter an organization name.");
      const { data, error, response } = await api.POST("/v1/organizations", {
        body: { name: trimmedName, ...(domain.trim() === "" ? {} : { domain: domain.trim() }) },
      });
      if (error !== undefined) throw asFailure(error, response.status);
      return data;
    },
    onSuccess: () => {
      setName(""); setDomain(""); setFormError(null); setCreateOpen(false);
      void client.invalidateQueries({ queryKey: [...queryKeys.organizations, "instance"] });
    },
    onError: (error) => setFormError(error instanceof Error ? error.message : "Organization could not be created."),
  });

  const status = useMutation({
    mutationFn: async (organization: Organization) => {
      const nextStatus = organization.status === "active" ? "suspended" : "active";
      const { data, error, response } = await api.PATCH("/v1/organizations/{org_id}", {
        params: { path: { org_id: organization.id } }, body: { status: nextStatus },
      });
      if (error !== undefined) throw asFailure(error, response.status);
      return data;
    },
    onSuccess: () => { setSuspend(null); void client.invalidateQueries({ queryKey: [...queryKeys.organizations, "instance"] }); },
  });

  const rows = organizations.data ?? [];
  const failureKind = organizations.error instanceof Error && "kind" in organizations.error
    ? (organizations.error as { kind?: "network" | "server" | "permission" }).kind : "server";

  return <>
    <div className="flex flex-wrap items-start justify-between gap-4">
      <div><h1 className="text-heading-1 font-medium text-text-primary">Organizations</h1>
        <p className="mt-1 max-w-prose text-body text-text-secondary">Every tenant in this instance. Suspending an organization blocks every user's login.</p></div>
      <Button variant="primary" onClick={() => { setFormError(null); setCreateOpen(true); }}>Create organization</Button>
    </div>
    {createOpen ? <section aria-labelledby="create-organization-heading" className="mt-6 max-w-2xl rounded border border-border bg-bg-surface p-5">
      <h2 id="create-organization-heading" className="text-heading-3 font-medium text-text-primary">Create organization</h2>
      <form className="mt-4 space-y-4" onSubmit={(event) => { event.preventDefault(); create.mutate(); }}>
        <TextField id="instance-org-name" label="Organization name" value={name} maxLength={200} onChange={(event) => setName(event.currentTarget.value)} />
        <TextField id="instance-org-domain" label="Domain (optional)" value={domain} maxLength={253} onChange={(event) => setDomain(event.currentTarget.value)} />
        {formError ? <p role="alert" className="text-small text-text-secondary">{formError}</p> : null}
        <div className="flex gap-2"><Button type="submit" variant="primary" loading={create.isPending}>Create organization</Button><Button type="button" onClick={() => setCreateOpen(false)}>Cancel</Button></div>
      </form>
    </section> : null}
    <div className="mt-6"><CollectionStateBoundary count={rows.length} loading={organizations.isPending} failed={organizations.isError} permitted={failureKind !== "permission"} errorKind={failureKind === "network" ? "network" : "server"} onRetry={() => void organizations.refetch()} what="organizations" loadingLabel="Loading organizations" skeleton={<div className="h-40 animate-pulse rounded border border-border bg-bg-surface" />}>
      <div className="overflow-x-auto rounded border border-border bg-bg-surface"><table className="w-full text-left text-body"><caption className="sr-only">Organizations</caption><thead className="border-b border-border text-small text-text-secondary"><tr><th scope="col" className="p-3">Name</th><th scope="col" className="p-3">Domain</th><th scope="col" className="p-3">Status</th><th scope="col" className="p-3">Action</th></tr></thead><tbody>{rows.map((organization) => <tr key={organization.id} className="border-b border-border last:border-0"><td className="p-3 font-medium text-text-primary">{organization.name}</td><td className="p-3 text-text-secondary">{organization.domain ?? "—"}</td><td className="p-3"><Badge tone={organization.status === "active" ? "positive" : "attention"}>{organization.status}</Badge></td><td className="p-3"><Button variant={organization.status === "active" ? "destructive" : "secondary"} onClick={() => setSuspend(organization)} disabled={status.isPending}>{organization.status === "active" ? "Suspend" : "Reactivate"}</Button></td></tr>)}</tbody></table></div>
    </CollectionStateBoundary></div>
    <ConfirmDialog
      open={suspend !== null}
      title={suspend?.status === "active" ? "Suspend this organization?" : "Reactivate this organization?"}
      consequence={<div>
        <p>{suspend?.status === "active"
          ? <>Suspension blocks every user's login in <strong>{suspend?.name}</strong> until it is reactivated.</>
          : <>Reactivation allows users in <strong>{suspend?.name}</strong> to log in again.</>}</p>
        {status.isError ? <p role="alert" className="mt-2 text-small text-text-secondary">The organization status could not be changed. Check your access and try again.</p> : null}
      </div>}
      verb={suspend?.status === "active" ? "Suspend organization" : "Reactivate organization"}
      typeToConfirm={suspend?.status === "active" ? suspend.name : undefined}
      busy={status.isPending}
      onCancel={() => setSuspend(null)}
      onConfirm={() => { if (suspend) status.mutate(suspend); }}
    />
  </>;
}
