import { act, fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";

import {
  ChoiceField,
  MultiValueField,
  RadioGroupField,
  SelectField,
  TextAreaField,
  TextField,
  ToggleField,
} from "./FormField";
import { expectNoAxeViolations } from "../test/axe";

afterEach(() => {
  vi.useRealTimers();
});

describe("FormField documented states and abuse cases", () => {
  it("renders default helper text without error alerts across text, textarea, select and radio groups", async () => {
    const { container } = render(
      <>
        <TextField label="Client name" helperText="Shown on consent screens." />
        <TextAreaField label="Notes" helperText="Internal only." />
        <SelectField label="Region" helperText="Determines data residency." defaultValue="eu">
          <option value="eu">Europe</option>
        </SelectField>
        <ChoiceField label="Send invite" helperText="Emails a one-time link." />
        <RadioGroupField
          label="Access mode"
          name="access-mode"
          helperText="Select one mode."
          options={[{ value: "read", label: "Read only" }]}
          onChange={() => undefined}
        />
        <ToggleField
          label="Enforce MFA"
          checked={false}
          helperText="Applies at next sign-in."
          onChange={() => undefined}
        />
      </>,
    );

    expect(screen.getByRole("textbox", { name: "Client name" })).toHaveAttribute("aria-invalid", "false");
    expect(screen.getByRole("textbox", { name: "Client name" })).toHaveAccessibleDescription(
      "Shown on consent screens.",
    );
    expect(screen.getByRole("textbox", { name: "Notes" })).toHaveAccessibleDescription("Internal only.");
    expect(screen.getByRole("combobox", { name: "Region" })).toHaveAccessibleDescription(
      "Determines data residency.",
    );
    expect(screen.getByRole("checkbox", { name: "Send invite" })).toHaveAccessibleDescription(
      "Emails a one-time link.",
    );
    expect(screen.getByRole("group", { name: "Access mode" })).toHaveAccessibleDescription(
      "Select one mode.",
    );
    expect(screen.getByRole("switch", { name: "Enforce MFA" })).toHaveAccessibleDescription(
      "Applies at next sign-in.",
    );
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
    await expectNoAxeViolations(container);
  });

  it("enforces disabled states across all field controls including individual radio options and toggles", async () => {
    const user = userEvent.setup();
    const onRadioChange = vi.fn();
    const onToggleChange = vi.fn();

    render(
      <>
        <TextField label="Domain" disabled />
        <TextAreaField label="Bio" disabled />
        <SelectField label="Country" disabled defaultValue="us">
          <option value="us">United States</option>
        </SelectField>
        <ChoiceField label="Locked checkbox" disabled />
        <RadioGroupField
          label="Tier"
          name="tier"
          value="free"
          onChange={onRadioChange}
          options={[
            { value: "free", label: "Free" },
            { value: "enterprise", label: "Enterprise", disabled: true },
          ]}
        />
        <ToggleField label="Require hardware key" checked={false} disabled onChange={onToggleChange} />
      </>,
    );

    expect(screen.getByRole("textbox", { name: "Domain" })).toBeDisabled();
    expect(screen.getByRole("textbox", { name: "Bio" })).toBeDisabled();
    expect(screen.getByRole("combobox", { name: "Country" })).toBeDisabled();
    expect(screen.getByRole("checkbox", { name: "Locked checkbox" })).toBeDisabled();

    const disabledRadio = screen.getByRole("radio", { name: "Enterprise" });
    expect(disabledRadio).toBeDisabled();
    await user.click(disabledRadio);
    expect(onRadioChange).not.toHaveBeenCalled();

    const toggle = screen.getByRole("switch", { name: "Require hardware key" });
    expect(toggle).toBeDisabled();
    await user.click(toggle);
    expect(onToggleChange).not.toHaveBeenCalled();
    expect(screen.getByRole("status")).toBeEmptyDOMElement();
  });

  it("replaces helper text with announced errors across textarea, select, choice and radio group", () => {
    render(
      <>
        <TextAreaField
          label="Description"
          helperText="Describe the role."
          error="Description is too long."
          validating
        />
        <SelectField label="Environment" helperText="Target tier." error="Select an environment.">
          <option value="">Choose one</option>
        </SelectField>
        <ChoiceField
          type="radio"
          label="Single choice"
          helperText="Optional"
          error="Choice required."
        />
        <RadioGroupField
          label="Grant scope"
          name="grant-scope"
          helperText="Scope help"
          error="Choose a scope."
          options={[{ value: "org", label: "Organization" }]}
          onChange={() => undefined}
        />
      </>,
    );

    expect(screen.queryByText("Describe the role.")).not.toBeInTheDocument();
    expect(screen.queryByText("Target tier.")).not.toBeInTheDocument();
    expect(screen.queryByText("Optional")).not.toBeInTheDocument();
    expect(screen.queryByText("Scope help")).not.toBeInTheDocument();

    expect(screen.getByRole("textbox", { name: "Description" })).toHaveAttribute("aria-invalid", "true");
    expect(screen.getByRole("status")).toHaveTextContent("Checking…");
    expect(screen.getByRole("combobox", { name: "Environment" })).toHaveAttribute(
      "aria-invalid",
      "true",
    );
    expect(screen.getByRole("radio", { name: "Single choice" })).toHaveAttribute("aria-invalid", "true");
    expect(screen.getByRole("group", { name: "Grant scope" })).toHaveAttribute("aria-invalid", "true");
    expect(screen.getAllByRole("alert").map((el) => el.textContent)).toEqual([
      "Description is too long.",
      "Select an environment.",
      "Choice required.",
      "Choose a scope.",
    ]);
  });

  it("announces disabled status when ToggleField switches from true to false", async () => {
    const user = userEvent.setup();
    const onChange = vi.fn();
    render(<ToggleField label="Enforce MFA" checked onChange={onChange} />);

    await user.click(screen.getByRole("switch", { name: "Enforce MFA" }));
    expect(onChange).toHaveBeenCalledWith(false);
    expect(screen.getByRole("status")).toHaveTextContent("Enforce MFA disabled.");
  });

  it("rejects blank and trimmed duplicate entries in MultiValueField and expires undo after timeout", () => {
    vi.useFakeTimers();

    function ControlledMultiValue() {
      const [values, setValues] = useState(["https://one.example/callback"]);
      return (
        <MultiValueField
          label="Redirect URIs"
          values={values}
          onChange={setValues}
          helperText="Register exact callback URLs."
          undoDurationMs={1500}
        />
      );
    }

    render(<ControlledMultiValue />);
    const input = screen.getByRole("textbox", { name: "Redirect URIs" });
    const addButton = screen.getByRole("button", { name: "Add" });

    // Whitespace-only input must remain rejected.
    fireEvent.change(input, { target: { value: "   " } });
    expect(addButton).toBeDisabled();
    fireEvent.keyDown(input, { key: "Enter" });
    expect(screen.getAllByRole("listitem")).toHaveLength(1);

    // Duplicate after trimming must also be rejected.
    fireEvent.change(input, { target: { value: "  https://one.example/callback  " } });
    expect(addButton).toBeDisabled();
    fireEvent.keyDown(input, { key: "Enter" });
    expect(screen.getAllByRole("listitem")).toHaveLength(1);

    // Valid new value is trimmed on Add click.
    fireEvent.change(input, { target: { value: "  https://two.example/callback  " } });
    expect(addButton).toBeEnabled();
    fireEvent.click(addButton);
    expect(screen.getByText("https://two.example/callback")).toBeInTheDocument();
    expect(input).toHaveValue("");

    // Removing exposes Undo which expires once undoDurationMs passes.
    fireEvent.click(screen.getByRole("button", { name: "Remove https://one.example/callback" }));
    expect(screen.getByRole("button", { name: "Undo" })).toBeInTheDocument();
    act(() => {
      vi.advanceTimersByTime(1500);
    });
    expect(screen.queryByRole("button", { name: "Undo" })).not.toBeInTheDocument();
  });

  it("surfaces MultiValueField error in place of helper text", () => {
    render(
      <MultiValueField
        label="Redirect URIs"
        values={[]}
        onChange={() => undefined}
        helperText="Exact URI match required."
        error="At least one URI is required."
      />,
    );

    expect(screen.queryByText("Exact URI match required.")).not.toBeInTheDocument();
    expect(screen.getByRole("textbox", { name: "Redirect URIs" })).toHaveAttribute(
      "aria-invalid",
      "true",
    );
    expect(screen.getByRole("textbox", { name: "Redirect URIs" })).toHaveAccessibleDescription(
      "At least one URI is required.",
    );
    expect(screen.getByRole("alert")).toHaveTextContent("At least one URI is required.");
  });
});
