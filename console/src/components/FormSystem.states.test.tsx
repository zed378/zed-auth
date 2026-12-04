import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { Button } from "./Button";
import { TextField, ToggleField } from "./FormField";
import {
  FormReview,
  FormSummary,
  FormSystem,
  formValidators,
  useExplicitForm,
} from "./FormSystem";

function Harness({
  onSave,
}: {
  onSave: (values: { name: string; key: string }) => Promise<void>;
}) {
  const form = useExplicitForm({
    initialValues: { name: "", key: "" },
    fields: {
      name: { label: "Name", validate: formValidators.required },
      key: { label: "Key", validate: formValidators.roleKey },
    },
    onSave,
  });

  return (
    <FormSystem {...form.formProps} aria-label="Test form" pattern="explicit">
      <TextField label="Name" {...form.field("name")} />
      <TextField label="Key" {...form.field("key")} />
      <FormSummary message={form.summary} />
      <Button type="button" onClick={() => form.validate(["name"])}>
        Validate name
      </Button>
      <Button type="button" onClick={() => form.reset()}>
        Reset form
      </Button>
      <Button type="submit" loading={form.saving}>
        Save
      </Button>
    </FormSystem>
  );
}

describe("FormSystem rules, validators and async lifecycle guards", () => {
  it("permits ToggleField inside an immediate FormSystem and prevents native form submission", () => {
    const onChange = vi.fn();
    render(
      <FormSystem pattern="immediate" aria-label="Immediate form">
        <ToggleField label="Enforce MFA" checked={false} onChange={onChange} />
      </FormSystem>,
    );

    const form = screen.getByRole("form", { name: "Immediate form" });
    const event = new Event("submit", { bubbles: true, cancelable: true });
    form.dispatchEvent(event);
    expect(event.defaultPrevented).toBe(true);
  });

  it("rejects nested FormSystem components in development", () => {
    const consoleError = vi.spyOn(console, "error").mockImplementation(() => undefined);
    try {
      expect(() =>
        render(
          <FormSystem pattern="immediate">
            <FormSystem pattern="explicit" onSubmit={() => undefined}>
              Nested
            </FormSystem>
          </FormSystem>,
        ),
      ).toThrow("Forms cannot be nested.");
    } finally {
      consoleError.mockRestore();
    }
  });

  it("validates required, roleKey and permissionKey formats including boundary and abuse inputs", () => {
    expect(formValidators.required("  ")).toBe("Enter a value.");
    expect(formValidators.required("ok")).toBeUndefined();

    expect(formValidators.roleKey("role_1-admin")).toBeUndefined();
    expect(formValidators.roleKey("a".repeat(63))).toBeUndefined();
    for (const badRole of ["", "RoleAdmin", "role admin", "-lead", "_lead", "a".repeat(64)]) {
      expect(formValidators.roleKey(badRole)).toBe("Enter a valid role key.");
    }

    expect(formValidators.permissionKey("project:read")).toBeUndefined();
    expect(formValidators.permissionKey("org.user_mfa:enroll_totp")).toBeUndefined();
    for (const badPermission of [
      "",
      "project",
      "project:",
      ":read",
      "Project:read",
      "project..user:read",
      "project:read:write",
      `${"a".repeat(120)}:read_more`,
    ]) {
      expect(formValidators.permissionKey(badPermission)).toBe("Enter a valid permission key.");
    }
  });

  it("discards late resolution and late rejection after form.reset() while saving", async () => {
    let resolveSave!: () => void;
    let rejectSave!: (error: unknown) => void;

    const onSave = vi
      .fn()
      .mockImplementationOnce(
        () =>
          new Promise<void>((resolve) => {
            resolveSave = resolve;
          }),
      )
      .mockImplementationOnce(
        () =>
          new Promise<void>((_, reject) => {
            rejectSave = reject;
          }),
      );

    render(<Harness onSave={onSave} />);
    const user = userEvent.setup();

    // First save: reset while pending, then resolve -> must not show "Changes saved."
    await user.type(screen.getByLabelText("Name"), "Acme");
    await user.type(screen.getByLabelText("Key"), "acme_admin");
    await user.click(screen.getByRole("button", { name: "Save" }));
    expect(screen.getByLabelText("Name")).toBeDisabled();

    await user.click(screen.getByRole("button", { name: "Reset form" }));
    await act(async () => {
      resolveSave();
    });
    expect(screen.getByLabelText("Name")).toHaveValue("");
    expect(screen.getByRole("status")).toBeEmptyDOMElement();

    // Second save: reset while pending, then reject -> must not apply stale server error.
    await user.type(screen.getByLabelText("Name"), "Beta");
    await user.type(screen.getByLabelText("Key"), "beta_admin");
    await user.click(screen.getByRole("button", { name: "Save" }));
    await user.click(screen.getByRole("button", { name: "Reset form" }));
    await act(async () => {
      rejectSave({ error: { details: [{ field: "key", issue: "Reserved" }] } });
    });
    expect(screen.getByLabelText("Key")).toHaveAttribute("aria-invalid", "false");
    expect(screen.getByRole("status")).toBeEmptyDOMElement();
  });

  it("blocks duplicate submissions while saving and surfaces message-only server failures", async () => {
    let resolveSave!: () => void;
    const onSave = vi
      .fn()
      .mockImplementationOnce(
        () =>
          new Promise<void>((resolve) => {
            resolveSave = resolve;
          }),
      )
      .mockRejectedValueOnce({ error: { message: "Organization quota reached." } });

    render(<Harness onSave={onSave} />);
    const user = userEvent.setup();

    await user.type(screen.getByLabelText("Name"), "Acme");
    await user.type(screen.getByLabelText("Key"), "acme_admin");
    fireEvent.submit(screen.getByRole("form", { name: "Test form" }));
    fireEvent.submit(screen.getByRole("form", { name: "Test form" }));
    expect(onSave).toHaveBeenCalledTimes(1);

    await act(async () => {
      resolveSave();
    });
    await waitFor(() => expect(screen.getByLabelText("Name")).toBeEnabled());

    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(screen.getByRole("status")).toHaveTextContent("Organization quota reached."),
    );
    expect(screen.getByLabelText("Name")).toHaveValue("Acme");
  });

  it("validates only requested subset with form.validate(selected) and falls back in FormReview", async () => {
    const user = userEvent.setup();
    render(
      <>
        <Harness onSave={vi.fn().mockResolvedValue(undefined)} />
        <FormReview
          entries={[
            { label: "Name", value: "Acme" },
            { label: "Description", value: "" },
          ]}
        />
      </>,
    );

    await user.click(screen.getByRole("button", { name: "Validate name" }));
    expect(screen.getByLabelText("Name")).toHaveAttribute("aria-invalid", "true");
    expect(screen.getByLabelText("Key")).toHaveAttribute("aria-invalid", "false");
    expect(screen.getByText("Not provided")).toBeInTheDocument();
  });
});
