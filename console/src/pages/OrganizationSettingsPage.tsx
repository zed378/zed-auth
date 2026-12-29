import { useEffect, useRef, useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Link } from "react-router-dom";

import { Badge } from "../components/Badge";
import { Button } from "../components/Button";
import { TextField } from "../components/FormField";
import { FormSummary, FormSystem } from "../components/FormSystem";
import { CopyButton, InlineSuccess } from "../components/Supporting";
import { ErrorState, LoadingRegion, Skeleton } from "../components/states";
import { api, queryKeys } from "../lib/api/client";
import { invalidateQueries, mutationInvalidations } from "../lib/api/queryPolicy";
import { useOrganization, useOrgId } from "../lib/api/queries";
import { useManagerRoles } from "../app/useManagerRoles";

interface Draft {
  name: string;
  domain: string;
}

const MAX_NAME_LENGTH = 200;
const MAX_DOMAIN_LENGTH = 253;

const settingsFields = [
  { name: "name", label: "Organization name" },
  { name: "domain", label: "Domain" },
] as const;

type SettingsFieldName = (typeof settingsFields)[number]["name"];

/**
 * Organization Settings (PF-27, `docs/UI-UX/08-PAGE-SPECIFICATIONS.md`).
 *
 * Only capabilities backed by `openapi/openapi.yaml` are editable here:
 * `name` and `domain` via `GET`/`PATCH /v1/organizations/{org_id}`. Logo
 * upload, accent-colour branding, and domain ownership verification have no API
 * endpoint or schema fields yet and are presented as explicitly unavailable
 * rather than pretending to save.
 */
export function OrganizationSettingsPage() {
  const orgId = useOrgId();
  return <OrganizationSettingsScope key={orgId ?? "none"} orgId={orgId} />;
}

function OrganizationSettingsScope({ orgId }: { orgId: string | null }) {
  const { hasRole, organizations } = useManagerRoles();
  const mayEdit = hasRole("ORG_OWNER", "INSTANCE_OWNER");
  const organization = useOrganization(mayEdit ? orgId : null);
  const queryClient = useQueryClient();

  const accessDenied = organization.isError && kindOf(organization.error) === "permission";

  const [draft, setDraft] = useState<Draft | null>(null);
  const [problems, setProblems] = useState<Partial<Record<SettingsFieldName, string>>>({});
  const [summary, setSummary] = useState<string | null>(null);
  const [saved, setSaved] = useState(false);

  const formRef = useRef<HTMLFormElement>(null);
  const focusField = useRef<SettingsFieldName | null>(null);
  const saving = useRef(false);
  const rejected = useRef<{ values: Draft; fields: Partial<Record<SettingsFieldName, string>> } | null>(null);

  const storedName = organization.data?.name ?? "";
  const storedDomain = organization.data?.domain ?? "";
  const current: Draft = draft ?? { name: storedName, domain: storedDomain };

  const save = useMutation({
    mutationFn: async (values: Draft) => {
      const nextName = values.name.trim();
      const nextDomain = values.domain.trim();
      const { data, error, response } = await api.PATCH("/v1/organizations/{org_id}", {
        params: { path: { org_id: orgId as string } },
        body: {
          name: nextName,
          domain: nextDomain === "" ? null : nextDomain,
        },
      });
      if (error !== undefined) throw { envelope: error, status: response.status };
      return data;
    },
    onSuccess: (updated) => {
      rejected.current = null;
      queryClient.setQueryData([...queryKeys.organizations, orgId], updated);
      void invalidateQueries(queryClient, [
        ...mutationInvalidations.organization(orgId),
        [...queryKeys.administered],
      ]).catch(() => undefined);
      setDraft(null);
      setProblems({});
      setSummary(null);
      setSaved(true);
    },
    onError: (failure: unknown, submitted) => {
      const mapped = mapSaveFailure(failure);
      rejected.current = { values: submitted, fields: { ...mapped.fields } };
      report(mapped.fields, mapped.message);
    },
    onSettled: () => {
      saving.current = false;
    },
  });

  useEffect(() => {
    if (save.isPending || focusField.current === null) return;
    const element = formRef.current?.elements.namedItem(focusField.current);
    if (element instanceof HTMLElement) element.focus();
    focusField.current = null;
  }, [problems, save.isPending]);

  if (orgId !== null && !organizations.isPending && !mayEdit) {
    return (
      <>
        <h1 className="text-heading-1 font-medium text-text-primary">Organization settings</h1>
        <div className="mt-6 max-w-2xl">
          <ErrorState kind="permission" />
        </div>
      </>
    );
  }

  if (orgId === null) {
    return (
      <>
        <h1 className="text-heading-1 font-medium text-text-primary">Organization settings</h1>
        <div className="mt-6 max-w-2xl rounded border border-border bg-bg-surface p-5">
          <h2 className="text-heading-3 font-medium text-text-primary">No organization selected</h2>
          <p className="mt-1 max-w-prose text-body text-text-secondary">
            Select an organization context before viewing or editing organization settings.
          </p>
        </div>
      </>
    );
  }

  if (organization.isPending && organization.data === undefined) {
    return (
      <>
        <h1 className="text-heading-1 font-medium text-text-primary">Organization settings</h1>
        <LoadingRegion label="Loading organization settings">
          <div className="mt-6 max-w-2xl">
            <Skeleton className="h-64 w-full" />
          </div>
        </LoadingRegion>
      </>
    );
  }

  // Permission denial always hides any prior cached state and offers no retry.
  if (organization.isError && (!organization.data || accessDenied)) {
    return (
      <>
        <h1 className="text-heading-1 font-medium text-text-primary">Organization settings</h1>
        <div className="mt-6 max-w-2xl">
          <ErrorState
            kind={kindOf(organization.error)}
            onRetry={() => void organization.refetch()}
          />
        </div>
      </>
    );
  }

  const org = organization.data!;
  const changed =
    draft !== null &&
    (current.name.trim() !== storedName || current.domain.trim() !== storedDomain);

  function updateField(field: SettingsFieldName, value: string) {
    const next = { ...current, [field]: value };
    setDraft(next);
    setSaved(false);
    if (rejected.current && next[field] !== rejected.current.values[field]) {
      delete rejected.current.fields[field];
    }
  }

  function report(
    next: Partial<Record<SettingsFieldName, string>>,
    fallback: string | null = null,
  ): boolean {
    setProblems(next);
    const invalid = settingsFields.filter((field) => Boolean(next[field.name]));
    setSummary(
      invalid.length > 0
        ? `Check ${invalid.length} ${invalid.length === 1 ? "field" : "fields"}: ${invalid.map((field) => field.label).join(", ")}.${fallback ? ` ${fallback}` : ""}`
        : fallback,
    );
    focusField.current = invalid[0]?.name ?? null;
    return invalid.length === 0;
  }

  function readFormDraft(): Draft {
    const data = formRef.current ? new FormData(formRef.current) : null;
    const read = (name: SettingsFieldName, fallback: string) => {
      const raw = data?.get(name);
      return typeof raw === "string" ? raw : fallback;
    };
    return {
      name: read("name", current.name),
      domain: read("domain", current.domain),
    };
  }

  function handleBlur(field: SettingsFieldName) {
    const next = readFormDraft();
    setDraft(next);
    if (problems[field] && rejected.current?.fields[field]) {
      if (next[field] === rejected.current.values[field]) return;
      delete rejected.current.fields[field];
    }
    const issue = validateSettings(next)[field];
    setProblems((previous) => {
      const updated = { ...previous };
      if (issue) updated[field] = issue;
      else delete updated[field];
      return updated;
    });
  }

  function handleSubmit() {
    if (saving.current) return;
    const next = readFormDraft();
    setDraft(next);
    setSaved(false);
    rejected.current = null;
    if (!report(validateSettings(next))) return;
    saving.current = true;
    save.mutate(next);
  }

  return (
    <>
      <h1 className="text-heading-1 font-medium text-text-primary">Organization settings</h1>
      <p className="mt-2 max-w-prose text-body text-text-secondary">
        Manage {org.name}&apos;s profile and tenant-resolution domain. Password, session, and MFA
        rules live under{" "}
        <Link to="/policies" className="text-accent underline">
          Policies
        </Link>
        .
      </p>

      {organization.isError ? (
        <div className="mt-4 max-w-2xl">
          <ErrorState
            kind={kindOf(organization.error) === "network" ? "network" : "server"}
            detail="Showing last-known organization details. Try again to refresh these settings."
            onRetry={() => void organization.refetch()}
          />
        </div>
      ) : null}

      <section aria-labelledby="org-details-heading" className="mt-6 max-w-2xl rounded border border-border bg-bg-surface p-5">
        <h2 id="org-details-heading" className="text-heading-3 font-medium text-text-primary">
          Organization details
        </h2>
        <dl className="mt-3 grid grid-cols-1 gap-4 tablet:grid-cols-2">
          <div>
            <dt className="text-small text-text-secondary">Organization ID</dt>
            <dd className="mt-1 flex flex-wrap items-center gap-3">
              <code className="break-all font-mono text-small text-text-primary">{org.id}</code>
              <CopyButton value={org.id} label="Copy ID" />
            </dd>
          </div>
          <div>
            <dt className="text-small text-text-secondary">Status</dt>
            <dd className="mt-1">
              <Badge tone={org.status === "active" ? "positive" : "attention"}>
                {org.status === "active" ? "Active" : "Suspended"}
              </Badge>
            </dd>
          </div>
        </dl>
      </section>

      <FormSystem
        ref={formRef}
        pattern="explicit"
        className="mt-5 max-w-2xl"
        onSubmit={(event) => {
          event.preventDefault();
          handleSubmit();
        }}
      >
        <fieldset disabled={save.isPending} className="rounded border border-border bg-bg-surface p-5">
          <legend className="px-2 text-heading-3 font-medium text-text-primary">
            Profile and domain
          </legend>

          <div className="space-y-4">
            <TextField
              id="org-name"
              name="name"
              label="Organization name"
              value={current.name}
              maxLength={MAX_NAME_LENGTH}
              error={problems.name}
              helperText="Display name shown across the console and hosted sign-in."
              onChange={(event) => updateField("name", event.currentTarget.value)}
              onBlur={() => handleBlur("name")}
            />

            <TextField
              id="org-domain"
              name="domain"
              label="Domain"
              value={current.domain}
              maxLength={MAX_DOMAIN_LENGTH}
              placeholder="acme.example"
              error={problems.domain}
              helperText="Optional domain for tenant resolution, stored lowercased. Clear this field and save to release the domain."
              onChange={(event) => updateField("domain", event.currentTarget.value)}
              onBlur={() => handleBlur("domain")}
            />
          </div>

          <div className="mt-4 border-t border-border pt-4">
            <div className="flex flex-wrap items-center gap-2">
              <span className="text-small font-medium text-text-primary">Domain status</span>
              {storedDomain === "" ? (
                <Badge tone="neutral">Not configured</Badge>
              ) : (
                <Badge tone="muted">Verification not available</Badge>
              )}
            </div>
            <p className="mt-1 max-w-prose text-small text-text-secondary">
              {storedDomain === ""
                ? "No domain is configured for this organization. Add a domain above and save to register one."
                : "Domain ownership verification is not available on this service yet. The saved domain is used for tenant resolution without DNS verification."}
            </p>
          </div>
        </fieldset>

        {summary !== null ? (
          <div className="mt-4">
            <FormSummary message={summary} />
          </div>
        ) : null}

        {saved ? (
          <div className="mt-4">
            <InlineSuccess>Settings saved.</InlineSuccess>
          </div>
        ) : null}

        <div className="mt-5 flex items-center gap-3">
          <Button
            type="submit"
            variant="primary"
            loading={save.isPending}
            disabled={!changed}
            disabledReason={!changed ? "Change the organization name or domain before saving." : undefined}
          >
            Save settings
          </Button>
          {changed ? (
            <Button
              type="button"
              variant="secondary"
              disabled={save.isPending}
              disabledReason="Wait for the settings update to finish."
              onClick={() => {
                rejected.current = null;
                setDraft(null);
                setProblems({});
                setSummary(null);
                setSaved(false);
              }}
            >
              Discard changes
            </Button>
          ) : null}
        </div>
      </FormSystem>

      <section
        aria-labelledby="org-branding-heading"
        className="mt-6 max-w-2xl rounded border border-border bg-bg-surface p-5"
      >
        <div className="flex flex-wrap items-center gap-2">
          <h2 id="org-branding-heading" className="text-heading-3 font-medium text-text-primary">
            Branding (logo and accent colour)
          </h2>
          <Badge tone="muted">Not available</Badge>
        </div>
        <p className="mt-2 max-w-prose text-body text-text-secondary">
          Organization logo upload and custom accent colour storage are not supported by the
          Management API yet. Default console branding remains active, and danger and warning
          tokens cannot be overridden.
        </p>
      </section>
    </>
  );
}

function validateSettings(values: Draft): Partial<Record<SettingsFieldName, string>> {
  const problems: Partial<Record<SettingsFieldName, string>> = {};
  const name = values.name.trim();
  const domain = values.domain.trim();

  if (name === "") {
    problems.name = "Enter an organization name.";
  } else if (name.length > MAX_NAME_LENGTH) {
    problems.name = `Use ${MAX_NAME_LENGTH} characters or fewer.`;
  }

  if (domain.length > MAX_DOMAIN_LENGTH) {
    problems.domain = `Use ${MAX_DOMAIN_LENGTH} characters or fewer.`;
  } else if (/\s/.test(domain)) {
    problems.domain = "Domain cannot contain spaces.";
  }

  return problems;
}

function kindOf(error: unknown): "network" | "server" | "permission" | "validation" {
  if (error instanceof TypeError) return "network";
  const failure = error as { kind?: "network" | "server" | "permission" | "validation" } | null;
  return failure?.kind ?? "server";
}

function mapSaveFailure(failure: unknown): {
  fields: Partial<Record<SettingsFieldName, string>>;
  message: string | null;
} {
  const fields: Partial<Record<SettingsFieldName, string>> = {};
  if (failure instanceof TypeError) {
    return {
      fields,
      message: "Could not reach the service. Your entries are retained. Check your connection and try again.",
    };
  }

  const fallback = "Those settings could not be saved. Your entries are retained. Try again.";
  const wrapped = failure as {
    status?: number;
    envelope?: {
      error?: {
        code?: string;
        message?: string;
        details?: Array<{ field?: string; issue?: string }>;
      };
    };
  } | null;

  const envelopeError = wrapped?.envelope?.error;
  if (wrapped?.status === 403 || envelopeError?.code === "PERMISSION_DENIED") {
    return {
      fields,
      message: "You do not have permission to update organization settings. Organization owner access is required.",
    };
  }

  const unmapped: string[] = [];
  if (Array.isArray(envelopeError?.details)) {
    for (const detail of envelopeError.details) {
      if (typeof detail?.issue !== "string") continue;
      if (detail.field === "name" || detail.field === "domain") {
        fields[detail.field] = [fields[detail.field], detail.issue].filter(Boolean).join(" ");
      } else {
        unmapped.push(detail.issue);
      }
    }
  }

  const message =
    unmapped.join(" ") ||
    (Object.keys(fields).length > 0
      ? null
      : typeof envelopeError?.message === "string"
        ? envelopeError.message
        : fallback);

  return { fields, message };
}
