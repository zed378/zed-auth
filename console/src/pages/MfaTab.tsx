import { useEffect, useId, useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";

import { Badge } from "../components/Badge";
import { Button } from "../components/Button";
import { ConfirmDialog } from "../components/ConfirmDialog";
import { FormSummary, FormSystem, useExplicitForm } from "../components/FormSystem";
import { Modal } from "../components/Modal";
import { QrCode } from "../components/QrCode";
import { CollectionStateBoundary, LoadingRegion, Skeleton } from "../components/states";
import { Table } from "../components/Table";
import type { Column } from "../components/Table";
import { api } from "../lib/api/client";
import { ApiFailure, asFailure, useMyMfa, useUserMfa } from "../lib/api/queries";
import { invalidateQueries, mutationInvalidations } from "../lib/api/queryPolicy";
import type { components } from "../lib/api/schema.gen";
import { useAuth } from "../lib/auth/AuthProvider";
import { useManagerRoles } from "../app/useManagerRoles";
import { authConfig } from "../lib/auth/config";
import { signedInWithin } from "../lib/auth/oidc";

type Factor = components["schemas"]["MfaFactor"];

/**
 * The Multi-factor tab on User detail (P3-10, `docs/UI-UX/08`).
 *
 * **Two screens behind one tab**, chosen by whose page this is. For somebody
 * else it is read-only — an administrator can see what a member has and reset
 * it through `P3-04`'s audited path, and nothing else. For oneself it is full
 * management. The split is the API's, not the UI's: the self routes take the
 * user from the token, so an administrator's "manage" controls could only ever
 * have acted on the administrator. Rendering them on a member's page would be a
 * button that lies about whose account it changes.
 */
export function MfaTab({ orgId, userId }: { orgId: string | null; userId: string }) {
  const { claims } = useAuth();
  if (claims === null) return <LoadingRegion label="Loading second factors"><Skeleton className="h-40 w-full" /></LoadingRegion>;
  const self = claims.subject === userId;
  return self ? (
    <MyFactors orgId={orgId} returnPath={`/users/${userId}?tab=mfa`} />
  ) : (
    <MemberFactors key={`${orgId}:${userId}`} orgId={orgId} userId={userId} />
  );
}

// --- somebody else's ------------------------------------------------------------------------

function MemberFactors({ orgId, userId }: { orgId: string | null; userId: string }) {
  const { hasRole } = useManagerRoles();
  const queryClient = useQueryClient();
  const factors = useUserMfa(orgId, userId, true);
  const [resetting, setResetting] = useState(false);

  const reset = useMutation({
    mutationFn: async () => {
      const { data, error } = await api.POST("/v1/organizations/{org_id}/users/{user_id}/mfa-reset", {
        params: { path: { org_id: orgId as string, user_id: userId } },
      });
      if (error !== undefined) throw asFailure(error);
      return data;
    },
    onSuccess: () => {
      setResetting(false);
      void invalidateQueries(queryClient, mutationInvalidations.mfa(orgId));
    },
  });

  const rows = factors.data?.factors ?? [];
  const kind = factors.error instanceof ApiFailure ? factors.error.kind
    : factors.error instanceof TypeError ? "network" : "server";

  // A successful MFA response also contains recovery metadata. Keep its
  // empty-factor guidance inside the boundary instead of hiding that metadata.
  return (
    <CollectionStateBoundary
      loading={factors.isPending} failed={factors.isError} count={factors.data === undefined ? 0 : 1}
      permitted={!(factors.isError && kind === "permission")}
      skeleton={<Skeleton className="h-40 w-full" />} loadingLabel="Loading second factors"
      what="second factors" onRetry={() => void factors.refetch()}
      errorKind={kind === "network" ? "network" : "server"}
    >
      <p className="max-w-prose text-body text-text-secondary">
        Second factors are managed by the person they belong to. You can see what they have set up,
        and reset it if they have lost access.
      </p>

      <div className="mt-4">
        <FactorTable
          factors={rows}
          status="ready"
          errorKind="server"
          onRetry={() => void factors.refetch()}
          emptyText="This user has no second factor."
        />
      </div>

      {factors.data !== undefined ? (
        <p className="mt-3 text-small text-text-secondary">
          Unused recovery codes: {factors.data.recovery_codes_remaining}
        </p>
      ) : null}

      {hasRole("ORG_ADMIN", "ORG_OWNER", "INSTANCE_OWNER") && rows.length > 0 ? (
        <div className="mt-6 border-t border-border pt-4">
          <Button variant="danger-text" onClick={() => setResetting(true)}>
            Reset multi-factor
          </Button>
        </div>
      ) : null}

      <ConfirmDialog
        open={resetting}
        title="Reset this user's multi-factor?"
        verb="Reset"
        busy={reset.isPending}
        onCancel={() => setResetting(false)}
        onConfirm={() => reset.mutate()}
        consequence={
          <>
            <p>
              Every second factor and every recovery code this user has will be removed. Use this
              when they have lost the device they sign in with.
            </p>
            <p className="mt-2">
              If your organization requires multi-factor, they will be asked to set one up the next
              time they sign in. The reset is recorded in the audit log with your name.
            </p>
          </>
        }
      />
      {reset.isError ? (
        <p role="alert" className="mt-2 text-small text-text-primary">
          {reset.error instanceof ApiFailure ? `The reset did not go through. ${reset.error.message}`
            : reset.error instanceof TypeError ? "Could not reach the service. Check your connection and try the reset again."
            : "The reset could not be completed. Try the reset again."}
        </p>
      ) : null}
    </CollectionStateBoundary>
  );
}

// --- one's own --------------------------------------------------------------------------------

/**
 * The mandate, for somebody who does not yet meet it (P3-13).
 *
 * `P3-07` gives an organization's members fourteen days from the moment the
 * mandate is switched on, and wrote the warning for that period — which nothing
 * displayed. A person inside the grace learnt the rule existed at the sign-in
 * that would no longer let them through without enrolling. Said here, with the
 * date, while doing it is still a choice.
 *
 * Not `color-danger`: nothing is being destroyed, and nothing has gone wrong.
 */
function MandateNotice({ graceEndsAt }: { graceEndsAt: string | null }) {
  const deadline = graceEndsAt === null ? null : new Date(graceEndsAt);
  const known = deadline !== null && !Number.isNaN(deadline.getTime());
  // Read once, when the notice first renders: a deadline passing while the
  // page is open is not worth a timer, and the next load says so.
  const [now] = useState(() => Date.now());
  const passed = known && deadline.getTime() <= now;

  return (
    <div role="status" className="mb-4 rounded border border-border bg-bg-surface p-5">
      <h2 className="text-heading-3 font-medium text-text-primary">
        Your organization requires a second factor
      </h2>
      <p className="mt-1 max-w-prose text-body text-text-secondary">
        {!known
          ? "Add one now. You may be asked to set up an authenticator app the next time you sign in."
          : passed
            ? "The time to set one up has ended. You will be asked to set up an authenticator app the next time you sign in — add one now to do it here instead."
            : `Add one before ${deadline.toLocaleString()}. After that you will be asked to set up an authenticator app when you sign in, before you can continue.`}
      </p>
    </div>
  );
}

const PASSKEY_RECENCY_MS = 9 * 60 * 1000;

/** `mfa.RecoveryLowWaterMark` — when a user is told to replace their codes. */
const LOW_RECOVERY_CODES = 3;

/**
 * One's own factors, managed. Exported for personal settings (P3-12), which
 * shows the same component; `returnPath` is where re-authentication and the
 * hosted passkey page send the user back to.
 */
export function MyFactors({ orgId, returnPath }: { orgId: string | null; returnPath: string }) {
  return <ScopedMyFactors key={`${orgId}:${returnPath}`} orgId={orgId} returnPath={returnPath} />;
}

function ScopedMyFactors({ orgId, returnPath }: { orgId: string | null; returnPath: string }) {
  const { login } = useAuth();
  const queryClient = useQueryClient();
  const mfa = useMyMfa(orgId, true);

  const [enrolling, setEnrolling] = useState(false);
  const [removing, setRemoving] = useState<Factor | null>(null);
  const [regenerating, setRegenerating] = useState(false);
  const [codes, setCodes] = useState<string[] | null>(null);
  const [needsSignIn, setNeedsSignIn] = useState(false);

  const refresh = () => void invalidateQueries(queryClient, mutationInvalidations.mfa(orgId));

  /** Routes a refusal: a stale session asks for sign-in; anything else is thrown on. */
  const handle = (error: unknown) => {
    if (error instanceof ApiFailure && error.code === "REAUTHENTICATION_REQUIRED") {
      setNeedsSignIn(true);
      return;
    }
    throw error;
  };

  const remove = useMutation({
    mutationFn: async (factor: Factor) => {
      const { error } = await api.DELETE("/v1/me/mfa/factors/{factor_id}", {
        params: { path: { factor_id: factor.id } },
      });
      if (error !== undefined) throw asFailure(error);
    },
    onSuccess: () => {
      setRemoving(null);
      refresh();
    },
    onError: (error) => {
      setRemoving(null);
      try {
        handle(error);
      } catch {
        // Shown below from the mutation's own error state.
      }
    },
  });

  const regenerate = useMutation({
    mutationFn: async () => {
      const { data, error } = await api.POST("/v1/me/mfa/recovery-codes", {});
      if (error !== undefined) throw asFailure(error);
      return data.codes;
    },
    onSuccess: (fresh) => {
      setRegenerating(false);
      setCodes(fresh);
      refresh();
    },
    onError: (error) => {
      setRegenerating(false);
      try {
        handle(error);
      } catch {
        // Shown below.
      }
    },
  });

  const kind = mfa.error instanceof ApiFailure ? mfa.error.kind
    : mfa.error instanceof TypeError ? "network" : "server";
  const details: components["schemas"]["MyMfa"] = mfa.data ?? {
    factors: [], recovery_codes_remaining: 0, mfa_required: false, available_types: [],
  };
  const { factors, recovery_codes_remaining: remaining, mfa_required: required, available_types: types } =
    details;
  const lastUnderMandate = required && factors.length === 1;
  const canTotp = types.includes("totp") && !factors.some((f) => f.type === "totp");
  const canPasskey = types.includes("webauthn");

  const addPasskey = () => {
    if (!signedInWithin(PASSKEY_RECENCY_MS)) {
      setNeedsSignIn(true);
      return;
    }
    const config = authConfig();
    const params = new URLSearchParams({
      client_id: config.clientId,
      return_to: `${window.location.origin}${returnPath}`,
    });
    window.location.assign(`${config.issuer}/account/passkeys?${params.toString()}`);
  };

  const failure = remove.error ?? regenerate.error;
  const shownFailure = failure === null ? null
    : failure instanceof ApiFailure ? failure.code === "REAUTHENTICATION_REQUIRED" ? null : failure.message
    : failure instanceof TypeError ? "Could not reach the service. Check your connection and try again."
    : "The change could not be completed. Try again.";

  return (
    <CollectionStateBoundary
      loading={mfa.isPending} failed={mfa.isError} count={mfa.data === undefined ? 0 : 1}
      permitted={!(mfa.isError && kind === "permission")}
      skeleton={<Skeleton className="h-40 w-full" />} loadingLabel="Loading second factors"
      what="second factors" onRetry={() => void mfa.refetch()}
      errorKind={kind === "network" ? "network" : "server"}
    >
      {types.length === 0 ? (
        <div className="rounded border border-border bg-bg-surface p-5">
          <h2 className="text-heading-3 font-medium text-text-primary">
            Second factors are not available on this service
          </h2>
          <p className="mt-1 max-w-prose text-body text-text-secondary">
            Ask the people who run it to turn multi-factor authentication on.
          </p>
        </div>
      ) : null}

      {needsSignIn ? (
        <div role="alert" className="mb-4 rounded border border-border bg-bg-surface p-5">
          <h2 className="text-heading-3 font-medium text-text-primary">Sign in again to continue</h2>
          <p className="mt-1 max-w-prose text-body text-text-secondary">
            For your security, changing how you sign in needs a recent sign-in. You will come back
            here afterwards.
          </p>
          <p className="mt-3">
            <Button variant="primary" onClick={() => void login(returnPath, { reauthenticate: true })}>
              Sign in again
            </Button>
          </p>
        </div>
      ) : null}

      {required && factors.length === 0 && types.length > 0 ? (
        <MandateNotice graceEndsAt={mfa.data?.grace_ends_at ?? null} />
      ) : required ? (
        <p className="mb-3 max-w-prose text-body text-text-secondary">
          Your organization requires a second factor to sign in.
        </p>
      ) : null}

      <FactorTable
        factors={factors}
        status="ready"
        errorKind="server"
        onRetry={refresh}
        emptyText="No second factor yet. Add one so a stolen password is not enough to get into your account."
        action={(factor) => (
          <>
            <Button
              variant="danger-text"
              disabled={lastUnderMandate}
              aria-describedby={lastUnderMandate ? "last-factor-reason" : undefined}
              aria-label={`Remove ${describe(factor)}`}
              onClick={() => {
                remove.reset();
                regenerate.reset();
                setRemoving(factor);
              }}
            >
              Remove
            </Button>
          </>
        )}
      />
      {lastUnderMandate ? (
        <p id="last-factor-reason" className="mt-2 max-w-prose text-small text-text-secondary">
          This is your only second factor and your organization requires one, so it cannot be
          removed. Add another first.
        </p>
      ) : null}

      {factors.length > 0 && remaining === 0 ? (
        <div role="status" className="mt-4 rounded border border-border bg-bg-surface p-5">
          <h2 className="text-heading-3 font-medium text-text-primary">You have no recovery codes</h2>
          <p className="mt-1 max-w-prose text-body text-text-secondary">
            If you lose your second factor, recovery codes are the way back into your account.
            Generate a set and keep it somewhere safe.
          </p>
        </div>
      ) : null}

      {factors.length > 0 && remaining > 0 && remaining <= LOW_RECOVERY_CODES ? (
        // P3-04 F-4: warn while there are still codes to spend, not after.
        <div role="status" className="mt-4 rounded border border-border bg-bg-surface p-5">
          <h2 className="text-heading-3 font-medium text-text-primary">
            Only {remaining} recovery {remaining === 1 ? "code" : "codes"} left
          </h2>
          <p className="mt-1 max-w-prose text-body text-text-secondary">
            Replace them before you run out, while you can still sign in.
          </p>
        </div>
      ) : null}

      {factors.length > 0 && remaining > LOW_RECOVERY_CODES ? (
        <p className="mt-3 text-small text-text-secondary">Unused recovery codes: {remaining}</p>
      ) : null}

      <div className="account-primary-actions mt-6 flex flex-wrap gap-2 border-t border-border pt-4">
        {canTotp ? (
          <Button variant="primary" onClick={() => setEnrolling(true)}>
            Add authenticator app
          </Button>
        ) : null}
        {canPasskey ? <Button onClick={addPasskey}>Add passkey</Button> : null}
        {factors.length > 0 ? (
          <Button onClick={() => {
            remove.reset();
            regenerate.reset();
            setRegenerating(true);
          }}>
            {remaining === 0 ? "Generate recovery codes" : "Replace recovery codes"}
          </Button>
        ) : null}
      </div>

      {shownFailure !== null ? (
        <p role="alert" className="mt-3 max-w-prose text-small text-text-primary">
          {shownFailure}
        </p>
      ) : null}

      {enrolling ? (
        <EnrolAuthenticator
          onClose={(issued) => {
            setEnrolling(false);
            refresh();
            if (issued !== null) setCodes(issued);
          }}
          onNeedsSignIn={() => {
            setEnrolling(false);
            setNeedsSignIn(true);
          }}
        />
      ) : null}

      <ConfirmDialog
        open={removing !== null}
        title={`Remove ${removing !== null ? describe(removing) : "this factor"}?`}
        verb="Remove"
        busy={remove.isPending}
        onCancel={() => setRemoving(null)}
        onConfirm={() => removing !== null && remove.mutate(removing)}
        consequence={
          <p>
            You will no longer be able to use it to sign in. {factors.length === 1
              ? "It is your only second factor, so your sign-in will be protected by your password alone."
              : "Your other second factors keep working."}
          </p>
        }
      />

      <ConfirmDialog
        open={regenerating}
        title={remaining === 0 ? "Generate recovery codes?" : "Replace your recovery codes?"}
        verb={remaining === 0 ? "Generate" : "Replace"}
        busy={regenerate.isPending}
        onCancel={() => setRegenerating(false)}
        onConfirm={() => regenerate.mutate()}
        consequence={
          <p>
            {remaining === 0
              ? "You will get ten new single-use codes, shown once."
              : "Your current codes stop working immediately, used or not. You will get ten new ones, shown once."}
          </p>
        }
      />

      {codes !== null ? <RecoveryCodesDialog codes={codes} onDone={() => setCodes(null)} /> : null}
    </CollectionStateBoundary>
  );
}

// --- enrolling an authenticator app -----------------------------------------------------------

function EnrolAuthenticator({
  onClose,
  onNeedsSignIn,
}: {
  onClose: (issuedCodes: string[] | null) => void;
  onNeedsSignIn: () => void;
}) {
  const formId = useId();

  const begin = useMutation({
    mutationFn: async () => {
      const { data, error } = await api.POST("/v1/me/mfa/totp", { body: {} });
      if (error !== undefined) throw asFailure(error);
      return data;
    },
    onError: (error) => {
      if (error instanceof ApiFailure && error.code === "REAUTHENTICATION_REQUIRED") onNeedsSignIn();
    },
  });

  const confirm = useMutation({
    mutationFn: async ({ factorId, code }: { factorId: string; code: string }) => {
      const { data, error } = await api.POST("/v1/me/mfa/totp/{factor_id}/confirm", {
        params: { path: { factor_id: factorId } },
        body: { code: code.trim() },
      });
      if (error !== undefined) throw error;
      return data;
    },
    onSuccess: (confirmed) => onClose(confirmed.recovery_codes ?? null),
  });

  const form = useExplicitForm({
    initialValues: { code: "" },
    fields: { code: { label: "Authenticator code", validate: (value) => /^\d{6}$/.test(value.trim())
      ? undefined : "Enter the 6-digit code from your authenticator app." } },
    onSave: async ({ code }) => {
      if (begin.data === undefined) return;
      try {
        await confirm.mutateAsync({ factorId: begin.data.factor_id, code });
        form.reset();
      } catch (error) {
        const failure = asFailure(error);
        if (failure.code === "NOT_FOUND") {
          throw { error: { message: "This setup expired. Close this and start again." } };
        }
        if (failure.code === "RATE_LIMITED") {
          throw { error: { message: "Too many attempts. Wait a few minutes and try again." } };
        }
        if (failure.code === "VALIDATION_ERROR") {
          const envelope = error as { error: { details?: { field: string; issue: string }[] } };
          throw { error: {
            details: envelope.error.details?.length ? envelope.error.details : [{
              field: "code", issue: "That code didn't match. Codes change every 30 seconds — try the one showing now.",
            }],
          } };
        }
        throw { error: { message: "The code could not be confirmed. Your entry is retained. Try again." } };
      }
    },
  });

  // Begun once, when the dialog opens: the secret is created by this request
  // and shown by it, and there is nothing to show until it answers. In an
  // effect with no dependencies on state that changes, so a re-render cannot
  // start a second enrolment and replace the secret the user is scanning.
  const { mutate: start } = begin;
  useEffect(() => {
    start();
  }, [start]);

  const enrolment = begin.data;

  return (
    <Modal
      open
      title="Add an authenticator app"
      dismissible={!form.saving}
      onClose={() => onClose(null)}
      footer={
        <>
          <Button disabled={form.saving} disabledReason="Wait for the authenticator code to finish confirming." onClick={() => onClose(null)}>Cancel</Button>
          <Button
            variant="primary"
            type="submit"
            form={formId}
            loading={form.saving}
            disabled={enrolment === undefined || form.saving}
            disabledReason={enrolment === undefined ? "Wait for authenticator setup to load." : undefined}
          >
            Confirm
          </Button>
        </>
      }
    >
      {begin.isPending ? <Skeleton className="h-48 w-48" /> : null}
      {begin.isError && !(begin.error instanceof ApiFailure && begin.error.code === "REAUTHENTICATION_REQUIRED") ? (
        <p role="alert" className="text-body text-text-primary">
          {begin.error instanceof Error ? begin.error.message : "The setup could not start."}
        </p>
      ) : null}

      {enrolment !== undefined ? (
        <FormSystem id={formId} pattern="explicit" {...form.formProps}>
          <FormSummary message={form.summary} />
          <ol className="list-decimal space-y-3 pl-5 text-body text-text-primary">
            <li>
              Open your authenticator app and scan this code.
              <div className="mt-2">
                <QrCode rows={enrolment.qr.rows} label="QR code for setting up your authenticator app" />
              </div>
            </li>
            <li>
              Can't scan it? Enter this key instead:
              <p className="mt-1 break-all font-mono text-body" aria-label="Setup key">
                {groupKey(enrolment.secret)}
              </p>
            </li>
            <li>
              <label htmlFor="totp-code" className="block">
                Enter the 6-digit code the app shows
              </label>
              <input
                id="totp-code"
                inputMode="numeric"
                autoComplete="one-time-code"
                maxLength={6}
                {...form.field("code")}
                onChange={(event) => {
                  event.currentTarget.value = event.currentTarget.value.replace(/\D/g, "");
                  form.field("code").onChange(event);
                }}
                aria-invalid={Boolean(form.errors.code)}
                aria-describedby={form.errors.code ? "totp-code-problem" : undefined}
                className="mt-1 w-40 rounded border border-border bg-bg-surface px-3 py-2 font-mono text-body"
              />
              {form.errors.code ? (
                <p id="totp-code-problem" role="alert" className="mt-1 text-small text-text-primary">
                  {form.errors.code}
                </p>
              ) : null}
            </li>
          </ol>
        </FormSystem>
      ) : null}
    </Modal>
  );
}

// --- recovery codes, shown once -----------------------------------------------------------------

/**
 * The one time a person sees their recovery codes.
 *
 * Not dismissible until they say they have saved them. A dialog closed by an
 * accidental Escape is a set of codes nobody wrote down, and the next time they
 * are needed is the day a phone is lost — which is not a day to discover that.
 */
export function RecoveryCodesDialog({ codes, onDone }: { codes: string[]; onDone: () => void }) {
  const [saved, setSaved] = useState(false);
  const [copied, setCopied] = useState(false);
  const text = codes.join("\n");

  const download = () => {
    const url = URL.createObjectURL(new Blob([`${text}\n`], { type: "text/plain" }));
    const anchor = document.createElement("a");
    anchor.href = url;
    anchor.download = "recovery-codes.txt";
    anchor.click();
    URL.revokeObjectURL(url);
  };

  return (
    <Modal
      open
      dismissible={false}
      title="Save your recovery codes"
      onClose={onDone}
      footer={
        <Button variant="primary" disabled={!saved} onClick={onDone}>
          Done
        </Button>
      }
    >
      <p className="text-body text-text-primary">
        <strong>These codes will not be shown again.</strong> Each one gets you into your account
        once if you lose your second factor. Keep them somewhere safe and private.
      </p>
      <ul aria-label="Recovery codes" className="mt-3 grid grid-cols-1 gap-2 font-mono text-body tablet:grid-cols-2">
        {codes.map((c) => (
          <li key={c}>{c}</li>
        ))}
      </ul>
      <div className="mt-3 flex gap-2">
        <Button
          onClick={() => {
            void navigator.clipboard?.writeText(text).then(() => setCopied(true));
          }}
        >
          {copied ? "Copied" : "Copy"}
        </Button>
        <Button onClick={download}>Download</Button>
      </div>
      <label className="mt-4 flex min-h-7 items-center gap-2 text-body text-text-primary">
        <input type="checkbox" checked={saved} onChange={(event) => setSaved(event.target.checked)} />
        I have saved these codes
      </label>
    </Modal>
  );
}

// --- shared -------------------------------------------------------------------------------------

function FactorTable({
  factors,
  status,
  errorKind,
  onRetry,
  emptyText,
  action,
}: {
  factors: Factor[];
  status: "loading" | "error" | "ready";
  errorKind: "network" | "server" | "permission" | "validation";
  onRetry: () => void;
  emptyText: string;
  action?: (factor: Factor) => React.ReactNode;
}) {
  const columns: Column<Factor>[] = [
    {
      key: "type",
      header: "Type",
      cell: (factor) => <Badge tone="neutral">{factor.type === "totp" ? "Authenticator app" : "Passkey"}</Badge>,
    },
    { key: "name", header: "Name", cell: (factor) => factor.label ?? "—" },
    { key: "added", header: "Added", cell: (factor) => factor.created_at.slice(0, 10) },
    {
      key: "used",
      header: "Last used",
      cell: (factor) => (factor.last_used_at !== null && factor.last_used_at !== undefined ? factor.last_used_at.slice(0, 10) : "Never"),
    },
  ];
  if (action !== undefined) {
    columns.push({ key: "actions", header: "Actions", cell: action });
  }

  if (status === "ready" && factors.length === 0) {
    return (
      <div className="rounded border border-border bg-bg-surface p-5">
        <p className="max-w-prose text-body text-text-secondary">{emptyText}</p>
      </div>
    );
  }

  return (
    <Table<Factor>
      caption="Second factors"
      columns={columns}
      rows={factors}
      rowKey={(factor) => factor.id}
      status={status}
      errorKind={errorKind}
      onRetry={onRetry}
      what="second factors"
      filtered={false}
    />
  );
}

function describe(factor: Factor): string {
  const kind = factor.type === "totp" ? "authenticator app" : "passkey";
  return factor.label !== null && factor.label !== undefined ? `${kind} “${factor.label}”` : kind;
}

/** Groups a base32 key in fours, the way people copy it by eye. */
function groupKey(secret: string): string {
  return secret.replace(/(.{4})/g, "$1 ").trim();
}
