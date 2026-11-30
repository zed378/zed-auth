import { useState } from "react";
import { useQuery } from "@tanstack/react-query";

import { Badge } from "../components/Badge";
import { Button } from "../components/Button";
import { FormSummary, FormSystem, useExplicitForm } from "../components/FormSystem";
import { ErrorState, LoadingRegion, Skeleton } from "../components/states";
import { api } from "../lib/api/client";
import { ApiFailure, asFailure, useOrgId } from "../lib/api/queries";
import { useAuth } from "../lib/auth/AuthProvider";
import { MyFactors } from "./MfaTab";
import { SessionsTab } from "./SessionsTab";

/**
 * Personal account settings (P3-12, `docs/UI-UX/08`).
 *
 * The self-service surface — and the **one** console screen built for a phone,
 * because an end user, unlike an administrator, reasonably opens it on one
 * (`docs/UI-UX/16`). It renders outside the console's narrow-screen guard for
 * that reason, and every section is a single column that works at 360px.
 *
 * Everything here goes through `/v1/me*`, where the user comes from the token.
 * A member with no administrative role manages their own account here; the
 * organization's user routes would refuse them.
 */
export function AccountPage() {
  const orgId = useOrgId();
  const { claims } = useAuth();

  const me = useQuery({
    queryKey: ["me", orgId, claims?.subject],
    enabled: orgId !== null && claims !== null,
    queryFn: async () => {
      const { data, error, response } = await api.GET("/v1/me");
      if (error !== undefined) throw asFailure(error, response.status);
      return data;
    },
  });
  const errorKind = me.error instanceof ApiFailure ? me.error.kind
    : me.error instanceof TypeError ? "network" : "server";
  const accessDenied = me.isError && errorKind === "permission";

  return (
    <div className="mx-auto flex max-w-2xl flex-col gap-8">
      <h1 className="text-heading-1 font-medium text-text-primary">Your account</h1>

      <section aria-labelledby="profile-heading">
        <h2 id="profile-heading" className="text-heading-2 font-medium text-text-primary">
          Profile
        </h2>
        {accessDenied ? <ErrorState kind="permission" /> : (
          <>
            {me.isPending ? (
              <LoadingRegion label="Loading your profile">
                <div className="mt-3 grid grid-cols-1 gap-3">
                  {["Email", "Name", "Organization"].map((label) => (
                    <div key={label}>
                      <Skeleton className="h-4 w-24" />
                      <Skeleton className="mt-1 h-5 w-full" />
                    </div>
                  ))}
                </div>
              </LoadingRegion>
            ) : null}
            {me.isError ? (
              <ErrorState kind={errorKind} onRetry={() => void me.refetch()}
                detail={me.data !== undefined ? "Showing last-known profile details. Try again to refresh your profile." : undefined} />
            ) : null}
            {me.data !== undefined ? (
              <dl className="mt-3 grid grid-cols-1 gap-3">
                <Row label="Email" value={me.data.email} />
                <Row label="Name" value={me.data.display_name ?? "—"} />
                <Row label="Organization" value={me.data.organization.name} />
              </dl>
            ) : null}
          </>
        )}
      </section>

      <section aria-labelledby="password-heading">
        <h2 id="password-heading" className="text-heading-2 font-medium text-text-primary">
          Password
        </h2>
        {!accessDenied && me.data !== undefined ? <PasswordForm key={`${orgId}:${claims?.subject}:${me.data.id}`} policy={me.data.password_policy} /> : null}
      </section>

      <section aria-labelledby="mfa-heading">
        <h2 id="mfa-heading" className="text-heading-2 font-medium text-text-primary">
          Multi-factor authentication
        </h2>
        <div className="mt-3">
          <MyFactors orgId={orgId} returnPath="/account" />
        </div>
      </section>

      <section aria-labelledby="sessions-heading">
        <h2 id="sessions-heading" className="text-heading-2 font-medium text-text-primary">
          Where you are signed in
        </h2>
        <div className="mt-3">
          {claims !== null ? <SessionsTab orgId={orgId} userId={claims.subject} /> : null}
        </div>
      </section>

      <section aria-labelledby="linked-heading">
        <h2 id="linked-heading" className="text-heading-2 font-medium text-text-primary">
          Linked sign-ins
        </h2>
        {/*
          docs/UI-UX/21's governance rule: never imply a capability that is not
          shipped. Social sign-in arrives in Phase 4; until then this says so
          plainly, with no button that looks like it would do something.
        */}
        <div className="mt-3 flex flex-wrap items-center gap-2 rounded border border-border bg-bg-surface p-4">
          <Badge tone="muted">Not available</Badge>
          <p className="text-body text-text-secondary">
            Signing in with another account, such as Google or Microsoft, is not available on this
            service yet.
          </p>
        </div>
      </section>
    </div>
  );
}

type Policy = {
  min_length: number;
  require_uppercase: boolean;
  max_age_days: number;
  breach_checked: boolean;
};

/**
 * Change password, with the rules shown **before** anything is typed
 * (`P1-02`, card step 2), not only after a refusal.
 */
function PasswordForm({ policy }: { policy: Policy }) {
  const [done, setDone] = useState(false);
  // Passwords stay in this mounted form only; never persist them as drafts.
  const form = useExplicitForm({
    initialValues: { current_password: "", new_password: "", confirm_password: "" },
    fields: {
      current_password: { label: "Current password", validate: (value) => value ? undefined : "Enter your current password." },
      new_password: { label: "New password", validate: (value) => value ? undefined : "Enter a new password." },
      confirm_password: { label: "Confirm new password", validate: (value, values) => !value
        ? "Confirm your new password."
        : value !== values.new_password ? "The two new passwords do not match." : undefined },
    },
    onSave: async (values) => {
      setDone(false);
      const { error, response } = await api.POST("/v1/me/password", {
        body: { current_password: values.current_password, new_password: values.new_password },
      });
      if (error !== undefined) {
        const envelope = error as {
          error?: { code?: string; message?: string; details?: { field: string; issue: string }[] };
        };
        throw { error: {
          ...envelope.error,
          code: envelope.error?.code ?? (response.status === 429 ? "RATE_LIMITED" : "SERVER_ERROR"),
          message: `${envelope.error?.message ?? "The password could not be changed."} Review your entries and try again.`,
        } };
      }
      setDone(true);
      form.reset();
    },
  });

  const requirements = [
    `At least ${policy.min_length} characters`,
    ...(policy.require_uppercase ? ["At least one uppercase letter"] : []),
    ...(policy.breach_checked ? ["Not a password that has appeared in a known data breach"] : []),
    "Different from your current password",
  ];

  return (
    <FormSystem
      pattern="explicit"
      {...form.formProps}
      onSubmit={(event) => { setDone(false); void form.formProps.onSubmit(event); }}
      className="mt-3 flex flex-col gap-4"
    >
      <FormSummary message={done ? "Your password is changed. You were signed out everywhere else." : form.summary} />
      <div id="password-requirements">
        <p className="text-body text-text-primary">Your new password needs:</p>
        <ul className="mt-1 list-disc pl-5 text-body text-text-secondary">
          {requirements.map((rule) => (
            <li key={rule}>{rule}</li>
          ))}
        </ul>
        {policy.max_age_days > 0 ? (
          <p className="mt-1 text-small text-text-secondary">
            Passwords in your organization expire after {policy.max_age_days} days.
          </p>
        ) : null}
      </div>

      <Field
        id="current-password"
        label="Current password"
        autoComplete="current-password"
        {...form.field("current_password")}
      />
      <Field
        id="new-password"
        label="New password"
        autoComplete="new-password"
        {...form.field("new_password")}
        describedBy="password-requirements"
      />
      <Field
        id="confirm-password"
        label="Confirm new password"
        autoComplete="new-password"
        {...form.field("confirm_password")}
      />

      <div>
        <Button
          type="submit"
          variant="primary"
          loading={form.saving}
          disabled={form.saving}
        >
          Change password
        </Button>
      </div>
    </FormSystem>
  );
}

function Field({
  id,
  label,
  autoComplete,
  value,
  onChange,
  onBlur,
  name,
  disabled,
  error,
  describedBy,
}: {
  id: string;
  label: string;
  autoComplete: string;
  value: string;
  onChange: React.ChangeEventHandler<HTMLInputElement>;
  onBlur: () => void;
  name: string;
  disabled: boolean;
  error?: string;
  describedBy?: string;
}) {
  const errorId = `${id}-errors`;
  const invalid = Boolean(error);
  const described = [describedBy, invalid ? errorId : undefined].filter(Boolean).join(" ") || undefined;

  return (
    <div className="flex flex-col gap-1">
      <label htmlFor={id} className="text-body font-medium text-text-primary">
        {label}
      </label>
      <input
        id={id}
        type="password"
        autoComplete={autoComplete}
        value={value}
        name={name}
        disabled={disabled}
        onChange={onChange}
        onBlur={onBlur}
        aria-invalid={invalid}
        aria-describedby={described}
        className="w-full rounded border border-border bg-bg-surface px-3 py-3 text-body text-text-primary"
      />
      {invalid ? (
        <p id={errorId} role="alert" className="text-small text-text-primary">{error}</p>
      ) : null}
    </div>
  );
}

function Row({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <dt className="text-small text-text-secondary">{label}</dt>
      <dd className="mt-1 break-words text-body text-text-primary">{value}</dd>
    </div>
  );
}
