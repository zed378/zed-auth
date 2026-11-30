import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useExplicitForm, FormSystem, FormSummary } from "./FormSystem";
import { TextField } from "./FormField";
import { describe, expect, it, vi } from "vitest";

function ResetDuringSave({ onSave }: { onSave: (values: { name: string }) => Promise<void> }) {
  const form = useExplicitForm({
    initialValues: { name: "" },
    fields: { name: { label: "Name", validate: (value) => value.trim() ? undefined : "Enter a value." } },
    onSave,
  });
  return <>
    <FormSystem {...form.formProps} aria-label="Lifecycle form" pattern="explicit" onSubmit={(event) => void form.formProps.onSubmit(event)}>
      <TextField label="Name" {...form.field("name")} />
      <FormSummary message={form.summary} />
      <button type="submit" disabled={form.saving}>Save</button>
    </FormSystem>
    <button type="button" onClick={form.reset}>Reset draft</button>
  </>;
}

describe("FormSystem async lifecycle", () => {
  it("does not apply a late rejection to a draft reset while saving", async () => {
    let rejectSave!: (failure: unknown) => void;
    const onSave = vi.fn(() => new Promise<void>((_resolve, reject) => { rejectSave = reject; }));
    render(<ResetDuringSave onSave={onSave} />);
    const user = userEvent.setup();
    await user.type(screen.getByLabelText("Name"), "Old draft");
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => expect(onSave).toHaveBeenCalledWith({ name: "Old draft" }));

    await user.click(screen.getByRole("button", { name: "Reset draft" }));
    rejectSave({ error: { details: [{ field: "name", issue: "The old value is no longer valid." }] } });

    await waitFor(() => expect(screen.getByRole("button", { name: "Save" })).toBeEnabled());
    expect(screen.getByLabelText("Name")).toHaveValue("");
    expect(screen.getByLabelText("Name")).toHaveAttribute("aria-invalid", "false");
    expect(screen.getByRole("status")).toBeEmptyDOMElement();
  });
});
