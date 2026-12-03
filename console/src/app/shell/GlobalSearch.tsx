import { useEffect, useId, useMemo, useRef, useState, type KeyboardEvent } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "react-router-dom";
import { useAuth } from "../../lib/auth/AuthProvider";
import { api } from "../../lib/api/client";
import { ApiFailure, asFailure, PAGE_SIZE } from "../../lib/api/queries";
import { useOrgContext } from "../../lib/org/OrgProvider";
import { Modal } from "../../components/Modal";
import { ErrorState } from "../../components/states";
import {
  buildSearchResults,
  fetchBoundedPages,
  hasOrgAdminRole,
  isResourceIdQuery,
  type GlobalSearchResult,
} from "./searchResults";

const DEBOUNCE_MS = 250;
const LOADING_DELAY_MS = 200;

/** Keyboard-reachable, permission-scoped console directory lookup (PF-14). */
export function GlobalSearch() {
  const { claims, hasRole, status } = useAuth();
  const { orgId, switched } = useOrgContext();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const input = useRef<HTMLInputElement>(null);
  const [open, setOpen] = useState(false);
  const [rawQuery, setRawQuery] = useState("");
  const [query, setQuery] = useState("");
  const [composing, setComposing] = useState(false);
  const [active, setActive] = useState(0);
  const [slowQuery, setSlowQuery] = useState<string | null>(null);

  const activeSubject = claims?.subject ?? null;
  const canSearch = status === "authenticated" && hasRole("ORG_ADMIN", "ORG_OWNER", "INSTANCE_OWNER");

  // Track the latest inputs so out-of-order responses or org switches cannot
  // commit stale data even when a transport ignores AbortSignal.
  const activeQueryRef = useRef(query);
  const activeOrgRef = useRef(orgId);
  const activeSubjectRef = useRef(activeSubject);
  useEffect(() => {
    activeQueryRef.current = query;
    activeOrgRef.current = orgId;
    activeSubjectRef.current = activeSubject;
  }, [query, orgId, activeSubject]);

  useEffect(() => {
    const trimmed = rawQuery.trim();
    if (composing || trimmed.length < 2) return;
    const timer = window.setTimeout(() => setQuery(trimmed), DEBOUNCE_MS);
    return () => window.clearTimeout(timer);
  }, [rawQuery, composing]);

  useEffect(() => {
    return () => {
      if (orgId !== null && query.length >= 2) {
        void queryClient.cancelQueries({ queryKey: ["global-search", "users", orgId, query] });
        void queryClient.cancelQueries({ queryKey: ["global-search", "project-id", orgId, query] });
      }
    };
  }, [queryClient, orgId, query]);

  useEffect(() => {
    function onShortcut(event: globalThis.KeyboardEvent) {
      if (canSearch && (event.ctrlKey || event.metaKey) && !event.altKey && !event.shiftKey && event.key.toLowerCase() === "k" && !event.isComposing) {
        event.preventDefault();
        setActive(0);
        setOpen(true);
        input.current?.focus();
      }
    }
    window.addEventListener("keydown", onShortcut);
    return () => window.removeEventListener("keydown", onShortcut);
  }, [canSearch]);

  useEffect(() => {
    if (open) input.current?.focus();
  }, [open]);

  // Scope comes from the server (`GET /v1/me/organizations` requires only a
  // valid token and returns the caller's administered organizations and roles).
  const organizations = useQuery({
    queryKey: ["global-search", "organizations", activeSubject],
    enabled: open && canSearch && activeSubject !== null,
    staleTime: 15_000,
    queryFn: async ({ signal }) => {
      const requestSubject = activeSubject;
      return fetchBoundedPages(
        async (token) => {
          const { data, error, response } = await api.GET("/v1/me/organizations", {
            params: { query: { page_size: PAGE_SIZE, ...(token === undefined ? {} : { page_token: token }) } },
            signal,
          });
          if (error !== undefined) throw asFailure(error, response.status);
          return { items: data.organizations, next: data.page_info?.next_page_token };
        },
        signal,
        () => activeSubjectRef.current === requestSubject,
      );
    },
  });

  const orgItems = useMemo(() => organizations.data?.items ?? [], [organizations.data]);
  const orgsComplete = organizations.data?.complete ?? true;
  const activeOrg = useMemo(() => orgItems.find((organization) => organization.id === orgId), [orgItems, orgId]);
  const canReadActiveOrg = canSearch && orgId !== null && (
    !switched
    || (claims?.roles?.includes("INSTANCE_OWNER") ?? false)
    || (organizations.isSuccess && hasOrgAdminRole(activeOrg?.roles ?? []))
  );

  const projects = useQuery({
    // Project lists have no server-side search parameter. Fetch only the
    // bounded pages and filter locally rather than walking every page.
    queryKey: ["global-search", "projects", orgId],
    enabled: open && canReadActiveOrg && orgId !== null && query.length >= 2,
    staleTime: 15_000,
    queryFn: async ({ signal }) => {
      const requestOrgId = orgId;
      return fetchBoundedPages(
        async (token) => {
          const { data, error, response } = await api.GET("/v1/organizations/{org_id}/projects", {
            params: {
              path: { org_id: requestOrgId as string },
              query: { page_size: PAGE_SIZE, ...(token === undefined ? {} : { page_token: token }) },
            },
            signal,
          });
          if (error !== undefined) throw asFailure(error, response.status);
          return { items: data.projects, next: data.page_info?.next_page_token };
        },
        signal,
        () => activeOrgRef.current === requestOrgId,
      );
    },
  });

  const projectById = useQuery({
    queryKey: ["global-search", "project-id", orgId, query],
    enabled: open && canReadActiveOrg && orgId !== null && isResourceIdQuery(query),
    staleTime: 15_000,
    queryFn: async ({ signal }) => {
      const requestOrgId = orgId;
      const requestQuery = query;
      const { data, error, response } = await api.GET("/v1/organizations/{org_id}/projects/{project_id}", {
        params: { path: { org_id: requestOrgId as string, project_id: requestQuery } },
        signal,
      });
      if (signal.aborted || activeOrgRef.current !== requestOrgId || activeQueryRef.current !== requestQuery) {
        throw new DOMException("Aborted", "AbortError");
      }
      if (error === undefined) return data;
      // Both absent and inaccessible resources look absent in search.
      if (response.status === 403 || response.status === 404) return null;
      throw asFailure(error, response.status);
    },
  });

  const users = useQuery({
    queryKey: ["global-search", "users", orgId, query],
    enabled: open && canReadActiveOrg && orgId !== null && query.length >= 2,
    staleTime: 15_000,
    queryFn: async ({ signal }) => {
      const requestOrgId = orgId;
      const requestQuery = query;
      const collected = await fetchBoundedPages(
        async (token) => {
          const { data, error, response } = await api.GET("/v1/organizations/{org_id}/users", {
            params: {
              path: { org_id: requestOrgId as string },
              query: {
                page_size: PAGE_SIZE,
                search: requestQuery,
                ...(token === undefined ? {} : { page_token: token }),
              },
            },
            signal,
          });
          if (error !== undefined) throw asFailure(error, response.status);
          return { items: data.users, next: data.page_info?.next_page_token };
        },
        signal,
        () => activeOrgRef.current === requestOrgId && activeQueryRef.current === requestQuery,
      );
      const found = [...collected.items];

      // The list endpoint searches names and email on the server. For an
      // identifier-shaped query, an exact detail read adds ID lookup while the
      // API's normal authorization remains the disclosure boundary.
      if (isResourceIdQuery(requestQuery)) {
        const { data, error, response } = await api.GET("/v1/organizations/{org_id}/users/{user_id}", {
          params: { path: { org_id: requestOrgId as string, user_id: requestQuery } },
          signal,
        });
        if (signal.aborted || activeOrgRef.current !== requestOrgId || activeQueryRef.current !== requestQuery) {
          throw new DOMException("Aborted", "AbortError");
        }
        if (error === undefined && !found.some((candidate) => candidate.id === data.id)) found.push(data);
        // 403 and 404 intentionally collapse to absence; distinguishing them
        // would turn the search box into an account-enumeration oracle.
        if (error !== undefined && response.status !== 403 && response.status !== 404) throw asFailure(error, response.status);
      }
      return { items: found, complete: collected.complete };
    },
  });

  const projectItems = useMemo(() => {
    const base = canReadActiveOrg ? (projects.data?.items ?? []) : [];
    if (!canReadActiveOrg || projectById.data === undefined || projectById.data === null) return base;
    return base.some((project) => project.id === projectById.data?.id) ? base : [...base, projectById.data];
  }, [canReadActiveOrg, projects.data, projectById.data]);

  const userItems = useMemo(
    () => (canReadActiveOrg ? (users.data?.items ?? []) : []),
    [canReadActiveOrg, users.data],
  );

  const results = useMemo(() => buildSearchResults({
    query,
    activeOrgId: canReadActiveOrg && orgId !== null ? orgId : "",
    organizations: orgItems,
    organizationsComplete: orgsComplete,
    projects: projectItems,
    users: userItems,
  }), [query, canReadActiveOrg, orgId, orgItems, orgsComplete, projectItems, userItems]);

  const trimmedRaw = rawQuery.trim();
  const fetching = organizations.isFetching
    || (canReadActiveOrg && (projects.isFetching || projectById.isFetching || users.isFetching));
  const debouncing = !composing && trimmedRaw.length >= 2 && trimmedRaw !== query;
  const loading = debouncing || fetching;
  const failure = organizations.error
    ?? (canReadActiveOrg ? (projects.error ?? projectById.error ?? users.error) : null);
  const errorKind = failure instanceof ApiFailure ? failure.kind
    : failure instanceof TypeError ? "network" : "server";
  const showLoading = !failure && fetching && !debouncing && query.length >= 2 && slowQuery === query;

  const partialScopes: string[] = [];
  if (organizations.isSuccess && !orgsComplete) {
    partialScopes.push(`${orgItems.length} organizations`);
  }
  if (canReadActiveOrg && projects.isSuccess && !projects.data.complete) {
    partialScopes.push(`${projects.data.items.length} projects`);
  }
  if (canReadActiveOrg && users.isSuccess && !users.data.complete) {
    partialScopes.push(`${users.data.items.length} matching users`);
  }

  function retryFailedSearch() {
    for (const directory of [organizations, projects, projectById, users]) {
      if (directory.isError && !directory.isFetching) void directory.refetch();
    }
  }

  useEffect(() => {
    if (!fetching || debouncing || query.length < 2) return;
    const timer = window.setTimeout(() => setSlowQuery(query), LOADING_DELAY_MS);
    return () => {
      window.clearTimeout(timer);
      setSlowQuery(null);
    };
  }, [fetching, debouncing, query]);

  // Only results for the text now in the box may be shown or chosen.
  const current = !loading && !failure && query.length >= 2 && trimmedRaw === query && organizations.isSuccess;
  const selectable = current ? results : [];
  const selectedIndex = selectable.length === 0 ? 0 : active % selectable.length;

  function close() {
    setOpen(false);
    setRawQuery("");
    setQuery("");
    setComposing(false);
    setSlowQuery(null);
  }

  function openSearch() {
    setActive(0);
    setOpen(true);
  }

  function choose(result: GlobalSearchResult) {
    if (result.kind === "Organization") {
      queryClient.clear();
    }
    navigate(result.to);
    close();
  }

  function onInputKeyDown(event: KeyboardEvent<HTMLInputElement>) {
    if (event.nativeEvent.isComposing) return;
    if (event.key === "ArrowDown" && selectable.length > 0) {
      event.preventDefault();
      setActive((index) => (index + 1) % selectable.length);
    } else if (event.key === "ArrowUp" && selectable.length > 0) {
      event.preventDefault();
      setActive((index) => (index + selectable.length - 1) % selectable.length);
    } else if (event.key === "Home" && selectable.length > 0) {
      event.preventDefault();
      setActive(0);
    } else if (event.key === "End" && selectable.length > 0) {
      event.preventDefault();
      setActive(selectable.length - 1);
    } else if (event.key === "Enter" && selectable[selectedIndex]) {
      event.preventDefault();
      choose(selectable[selectedIndex]);
    }
  }

  if (!canSearch) return null;

  return <>
    <button type="button" onClick={openSearch} aria-keyshortcuts="Control+k Meta+k"
      className="min-h-11 cursor-pointer rounded border border-border bg-bg-surface px-3 text-small text-text-primary hover:bg-bg-base">
      Search <span aria-hidden="true" className="ml-2 text-text-secondary">Ctrl / ⌘ K</span>
    </button>
    <Modal open={open} title="Search the console" onClose={close}>
      <label htmlFor="global-search-input" className="sr-only">Search organizations, projects, and users</label>
      <input ref={input} id="global-search-input" type="search" value={rawQuery}
        onChange={(event) => {
          const next = event.target.value;
          setActive(0);
          setRawQuery(next);
          if (next.trim().length < 2) setQuery("");
        }}
        onCompositionStart={() => setComposing(true)}
        onCompositionEnd={() => setComposing(false)}
        onKeyDown={onInputKeyDown} role="combobox" aria-expanded={open}
        aria-controls="global-search-results" aria-activedescendant={selectable[selectedIndex] ? `global-search-option-${selectedIndex}` : undefined}
        aria-autocomplete="list" placeholder="Name, email, or ID" autoComplete="off"
        className="w-full rounded-md border border-border bg-bg-surface px-3 py-2 text-body text-text-primary focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent" />
      <p role="status" aria-live="polite" aria-atomic="true" className="sr-only">
        {current && results.length > 0 ? `${results.length} matching ${results.length === 1 ? "resource" : "resources"}.` : ""}
      </p>
      {failure ? <div className="mt-3"><ErrorState kind={errorKind} onRetry={retryFailedSearch}
        detail="Search could not finish. Your search text has been kept." /></div> : null}
      {current && partialScopes.length > 0 ? (
        <p className="mt-3 rounded border border-warning bg-bg-base p-2 text-small text-text-primary">
          Partial results: searched only the first {partialScopes.join(" and ")} fetched from the server.
        </p>
      ) : null}
      {trimmedRaw.length < 2 ? <p className="py-4 text-small text-text-secondary">Type at least two characters to search.</p> : null}
      {showLoading ? <p role="status" aria-live="polite" className="py-4 text-small text-text-secondary">Searching…</p> : null}
      {current && results.length === 0 ? <p role="status" className="py-4 text-small text-text-secondary">No matching resources.</p> : null}
      <div id="global-search-results" role="listbox" aria-label="Search results" className="mt-3 max-h-96 overflow-y-auto">
        {selectable.length > 0 ? <GroupedResults results={selectable} active={selectedIndex} onChoose={choose} onActiveChange={setActive} /> : null}
      </div>
    </Modal>
  </>;
}

function GroupedResults({ results, active, onChoose, onActiveChange }: {
  results: GlobalSearchResult[];
  active: number;
  onChoose: (result: GlobalSearchResult) => void;
  onActiveChange: (index: number) => void;
}) {
  const baseId = useId();
  const groups = ["Organization", "Project", "User"] as const;
  let index = 0;
  return <>
    {groups.map((kind) => {
      const items = results.filter((result) => result.kind === kind);
      if (items.length === 0) return null;
      const heading = kind === "Organization" ? "Organizations" : `${kind}s`;
      return <div key={kind} id={`${baseId}-${kind}`} role="group" aria-label={`${kind} results`} className="mb-3">
        <div role="presentation" className="mb-1 text-small font-medium text-text-secondary">{heading}</div>
        <div role="none" className="grid gap-1">
          {items.map((result) => {
            const itemIndex = index++;
            return <button key={`${kind}:${result.id}`} type="button" tabIndex={-1} role="option"
              id={`global-search-option-${itemIndex}`} aria-selected={active === itemIndex}
              onMouseMove={() => onActiveChange(itemIndex)}
              onClick={() => onChoose(result)}
              className={`flex w-full cursor-pointer items-center justify-between gap-3 rounded px-3 py-2 text-left ${active === itemIndex ? "bg-accent/10" : "hover:bg-bg-base"}`}>
              <span className="min-w-0">
                <span className="block truncate text-body text-text-primary">{result.title}</span>
                <span className="block truncate text-small text-text-secondary">{result.detail}</span>
              </span>
              <span className="shrink-0 rounded border border-border px-2 py-0.5 text-small text-text-secondary">{result.kind}</span>
            </button>;
          })}
        </div>
      </div>;
    })}
  </>;
}
