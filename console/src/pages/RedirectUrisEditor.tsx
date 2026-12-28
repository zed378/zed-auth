import { useId, useRef, useState } from "react";

import { Button } from "../components/Button";
import { Modal } from "../components/Modal";
import { FormSummary, FormSystem } from "../components/FormSystem";
import { TextField } from "../components/FormField";
import { api } from "../lib/api/client";
import { invalidateQueries, mutationInvalidations } from "../lib/api/queryPolicy";
import { useMutation, useQueryClient } from "@tanstack/react-query";

type RedirectKind = "redirect_uris" | "post_logout_redirect_uris";
type UriRow = { id: string; value: string };
type RedirectApplication = {
  id: string;
  name: string;
  type: string;
  redirect_uris: string[];
  post_logout_redirect_uris?: string[];
};
type UriError = { field: string; issue: string };

const labels: Record<RedirectKind, { legend: string; item: string; draft: string; add: string }> = {
  redirect_uris: { legend: "Redirect URIs", item: "Redirect URI", draft: "New redirect URI", add: "Add redirect URI" },
  post_logout_redirect_uris: { legend: "Post-logout redirect URIs", item: "Post-logout redirect URI", draft: "New post-logout redirect URI", add: "Add post-logout redirect URI" },
};
const kinds: RedirectKind[] = ["redirect_uris", "post_logout_redirect_uris"];

function issueForUri(value: string, applicationType: string): string | undefined {
  if (!value) return undefined;
  if (value.trim() !== value) return "Remove leading or trailing whitespace.";
  if (value.includes("*")) return "Wildcards are not allowed. Register each URI in full.";
  let parsed: URL;
  try { parsed = new URL(value); } catch { return "Enter a valid absolute URI."; }
  if (value.includes("#")) return "Fragments are not allowed in redirect URIs.";
  const scheme = parsed.protocol.slice(0, -1).toLowerCase();
  if (scheme === "https") {
    if (!parsed.hostname) return "Enter a URI with a host.";
  } else if (scheme === "http") {
    if (!parsed.hostname) return "Enter a URI with a host.";
    const host = uriHost(value);
    if (!isLoopback(host)) return "Use HTTPS, or HTTP only for localhost or a loopback address.";
  } else if (applicationType === "native") {
    if (!scheme.includes(".")) return "Use a reverse-DNS custom scheme for native applications.";
  } else {
    return "Use HTTPS; custom URI schemes are only supported for native applications.";
  }
  const host = uriHost(value);
  if (scheme === "http" || scheme === "https") {
    if (isLinkLocal(host)) return "Link-local addresses cannot receive redirect URIs.";
  }
  return undefined;
}

function uriHost(value: string): string {
  const separator = value.indexOf("://");
  if (separator < 0) return "";
  const authority = value.slice(separator + 3).split(/[/?#]/, 1)[0] ?? "";
  const hostPort = authority.slice(authority.lastIndexOf("@") + 1);
  if (hostPort.startsWith("[")) return hostPort.slice(1, hostPort.indexOf("]"));
  return hostPort.split(":")[0] ?? "";
}

function isLoopback(host: string): boolean {
  const value = host.toLowerCase();
  if (value === "localhost" || value === "::1" || value === "0:0:0:0:0:0:0:1") return true;
  const octets = value.split(".");
  return octets.length === 4 && octets[0] === "127"
    && octets.every((part) => /^\d{1,3}$/.test(part) && Number(part) <= 255);
}

function isLinkLocal(host: string): boolean {
  const value = host.toLowerCase();
  if (/^169\.254\.\d{1,3}\.\d{1,3}$/.test(value)) return true;
  // Only an IPv6 literal has a colon; without this test a name such as
  // fe90.example reads as hexadecimal.
  return value.includes(":") && /^(fe[89ab]|ff[0-9a-f]2:)/.test(value);
}

function serverDetails(failure: unknown): { details: UriError[]; message?: string } {
  if (typeof failure !== "object" || failure === null || !("error" in failure)) return { details: [] };
  const error = (failure as { error?: unknown }).error;
  if (typeof error !== "object" || error === null) return { details: [] };
  const record = error as { details?: unknown; message?: unknown };
  const details = Array.isArray(record.details) ? record.details.filter((item): item is UriError =>
    typeof item === "object" && item !== null && "field" in item && typeof item.field === "string"
      && "issue" in item && typeof item.issue === "string") : [];
  return { details, message: typeof record.message === "string" ? record.message : undefined };
}

// The API reports every registration rule under the field "application" and
// quotes the offending URI, so the quotation is what identifies the row.
function rejectedRow(issue: string, rows: Record<RedirectKind, UriRow[]>): UriRow | undefined {
  const kind: RedirectKind = issue.startsWith("post-logout ") ? "post_logout_redirect_uris" : "redirect_uris";
  return rows[kind].find((row) => issue.includes(JSON.stringify(row.value)));
}

export function RedirectUrisEditor({ application, orgId, projectId, onClose }: {
  application: RedirectApplication;
  orgId: string;
  projectId: string;
  onClose: () => void;
}) {
  const formId = useId();
  const sequence = useRef(0);
  const queryClient = useQueryClient();
  const [rows, setRows] = useState<Record<RedirectKind, UriRow[]>>(() => ({
    redirect_uris: application.redirect_uris.map((value, index) => ({ id: `redirect_uris-${index}`, value })),
    post_logout_redirect_uris: (application.post_logout_redirect_uris ?? []).map((value, index) => ({ id: `post_logout_redirect_uris-${index}`, value })),
  }));
  const [drafts, setDrafts] = useState<Record<RedirectKind, string>>({ redirect_uris: "", post_logout_redirect_uris: "" });
  const [draftErrors, setDraftErrors] = useState<Partial<Record<RedirectKind, string>>>({});
  const [serverErrors, setServerErrors] = useState<Record<string, string>>({});
  const [removed, setRemoved] = useState<Partial<Record<RedirectKind, { row: UriRow; index: number }>>>({});
  const [summary, setSummary] = useState("");
  const save = useMutation({
    mutationFn: async (body: { redirect_uris: string[]; post_logout_redirect_uris: string[] }) => {
      const { error } = await api.PATCH(
        "/v1/organizations/{org_id}/projects/{project_id}/applications/{application_id}",
        { params: { path: { org_id: orgId, project_id: projectId, application_id: application.id } }, body },
      );
      if (error !== undefined) throw error;
    },
    onSuccess: () => {
      void invalidateQueries(queryClient, mutationInvalidations.applications(orgId, projectId)).catch(() => undefined);
      onClose();
    },
  });

  function updateRow(kind: RedirectKind, id: string, value: string) {
    setRows((current) => ({ ...current, [kind]: current[kind].map((row) => row.id === id ? { ...row, value } : row) }));
    setServerErrors((current) => { const next = { ...current }; delete next[id]; return next; });
    setSummary("");
  }
  function addRow(kind: RedirectKind) {
    const value = drafts[kind];
    const issue = issueForUri(value, application.type);
    if (issue) { setDraftErrors((current) => ({ ...current, [kind]: issue })); return; }
    if (!value) return;
    setRows((current) => ({ ...current, [kind]: [...current[kind], { id: `added-${sequence.current++}`, value }] }));
    setDrafts((current) => ({ ...current, [kind]: "" }));
    setDraftErrors((current) => ({ ...current, [kind]: undefined }));
    setSummary("");
  }
  function removeRow(kind: RedirectKind, index: number) {
    const row = rows[kind][index];
    setRows((current) => ({ ...current, [kind]: current[kind].filter((_, rowIndex) => rowIndex !== index) }));
    setRemoved((current) => ({ ...current, [kind]: { row, index } }));
    setServerErrors((current) => { const next = { ...current }; delete next[row.id]; return next; });
    setSummary("");
  }
  function undoRemoval(kind: RedirectKind) {
    const removedRow = removed[kind];
    if (!removedRow) return;
    setRows((current) => {
      const next = [...current[kind]];
      next.splice(Math.min(removedRow.index, next.length), 0, removedRow.row);
      return { ...current, [kind]: next };
    });
    setRemoved((current) => ({ ...current, [kind]: undefined }));
  }

  async function submit() {
    const localErrors: Record<string, string> = {};
    let hasInvalidDraft = false;
    for (const kind of kinds) {
      for (const row of rows[kind]) {
        const issue = row.value ? issueForUri(row.value, application.type) : "Enter a URI or remove this row.";
        if (issue) localErrors[row.id] = issue;
      }
      if (drafts[kind]) {
        hasInvalidDraft = true;
        setDraftErrors((current) => ({ ...current, [kind]: issueForUri(drafts[kind], application.type) ?? "Add this URI or clear it before saving." }));
      }
    }
    setServerErrors(localErrors);
    if (Object.keys(localErrors).length || hasInvalidDraft) {
      setSummary(Object.keys(localErrors).length ? "Correct the highlighted URIs before saving." : "Add or clear each new URI before saving.");
      return;
    }
    setSummary("");
    try {
      await save.mutateAsync({
        redirect_uris: rows.redirect_uris.map((row) => row.value),
        post_logout_redirect_uris: rows.post_logout_redirect_uris.map((row) => row.value),
      });
    } catch (failure) {
      const error = serverDetails(failure);
      const rowErrors: Record<string, string> = {};
      const unmapped: string[] = [];
      for (const detail of error.details) {
        const row = rejectedRow(detail.issue, rows);
        if (row) rowErrors[row.id] = detail.issue;
        else unmapped.push(detail.issue);
      }
      setServerErrors(rowErrors);
      setSummary(unmapped.join(" ")
        || (Object.keys(rowErrors).length ? "Correct the highlighted URIs before saving." : error.message)
        || "Changes could not be saved. Your entries are retained.");
    }
  }

  const renderList = (kind: RedirectKind) => {
    const copy = labels[kind];
    return <fieldset key={kind} className="space-y-3">
      <legend className="text-small font-medium text-text-primary">{copy.legend}</legend>
      <p className="text-small text-text-secondary">Use exact URIs. HTTPS is required except for loopback HTTP; native applications may use a reverse-DNS custom scheme. No fragments or wildcards are accepted.</p>
      <div className="grid gap-3">
        {rows[kind].map((row, index) => {
          const label = `${copy.item} ${index + 1}`;
          const issue = issueForUri(row.value, application.type) ?? serverErrors[row.id];
          return <div key={row.id} className="flex flex-wrap items-end gap-2">
            <div className="min-w-64 flex-1">
              <TextField label={label} value={row.value} disabled={save.isPending}
                error={issue} onChange={(event) => updateRow(kind, row.id, event.currentTarget.value)} />
            </div>
            <button type="button" aria-label={`Remove ${label}`} disabled={save.isPending}
              onClick={() => removeRow(kind, index)}
              className="min-h-11 px-2 text-small text-text-secondary underline focus-visible:outline focus-visible:outline-2 focus-visible:outline-accent disabled:cursor-not-allowed disabled:opacity-60">Remove</button>
          </div>;
        })}
        <div className="flex flex-wrap items-end gap-2">
          <div className="min-w-64 flex-1">
            <TextField label={copy.draft} value={drafts[kind]} disabled={save.isPending}
              error={draftErrors[kind]} onChange={(event) => {
                const value = event.currentTarget.value;
                setDrafts((current) => ({ ...current, [kind]: value }));
                setDraftErrors((current) => ({ ...current, [kind]: undefined }));
              }} />
          </div>
          <Button type="button" onClick={() => addRow(kind)} disabled={save.isPending || !drafts[kind]} disabledReason={save.isPending ? "Wait for redirect URIs to finish saving." : "Enter a URI to add."}>
            {copy.add}
          </Button>
        </div>
        {removed[kind] ? <p role="status" className="text-small text-text-secondary">
          Removed {removed[kind]!.row.value}. <button type="button" disabled={save.isPending} onClick={() => undoRemoval(kind)}
            className="font-medium underline focus-visible:outline focus-visible:outline-2 focus-visible:outline-accent disabled:cursor-not-allowed disabled:opacity-60">Undo removal</button>
        </p> : null}
      </div>
    </fieldset>;
  };

  return <Modal open title={`Redirect URIs — ${application.name}`} onClose={onClose} dismissible={!save.isPending}
    footer={<>
      <Button onClick={onClose} disabled={save.isPending} disabledReason="Wait for redirect URIs to finish saving.">Cancel</Button>
      <Button variant="primary" loading={save.isPending} type="submit" form={formId}>Save redirect URIs</Button>
    </>}>
    <FormSystem id={formId} pattern="explicit" className="space-y-4" onSubmit={(event) => { event.preventDefault(); void submit(); }}>
      <p>Changes take effect when saved. Removing a URI can stop sign-in or sign-out for applications using it.</p>
      {kinds.map(renderList)}
      <FormSummary message={summary} />
    </FormSystem>
  </Modal>;
}
