package cmd

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

type enumValue struct {
	value   string
	allowed []string
}

func (v *enumValue) String() string { return v.value }

func (v *enumValue) Type() string { return strings.Join(v.allowed, "|") }

func (v *enumValue) Set(value string) error {
	if !slices.Contains(v.allowed, value) {
		return fmt.Errorf("must be %s", v.Type())
	}
	v.value = value
	return nil
}

type intValue struct {
	value    *int
	min, max int
}

func (v *intValue) String() string {
	if v.value == nil {
		return ""
	}
	return strconv.Itoa(*v.value)
}

func (v *intValue) Type() string {
	if v.max == math.MaxInt32 {
		return fmt.Sprintf("%d..", v.min)
	}
	return fmt.Sprintf("%d..%d", v.min, v.max)
}

func (v *intValue) Set(value string) error {
	n, err := strconv.Atoi(value)
	// A sign would suggest a relative change, which no flag supports.
	if err != nil || strings.HasPrefix(value, "+") || n < v.min || n > v.max {
		return fmt.Errorf("must be an integer in %s", v.Type())
	}
	v.value = &n
	return nil
}

type textValue struct{ value *string }

func (v *textValue) String() string {
	if v.value == nil {
		return ""
	}
	return *v.value
}

func (v *textValue) Type() string { return "string" }

func (v *textValue) Set(value string) error {
	if strings.TrimSpace(value) == "" {
		return errors.New("must not be empty")
	}
	v.value = &value
	return nil
}

type cursorValue struct{ raw string }

func (v *cursorValue) String() string { return v.raw }

func (v *cursorValue) Type() string { return "cursor" }

func (v *cursorValue) Set(value string) error {
	if _, err := strconv.ParseUint(value, 10, 63); err != nil {
		return errors.New("must be the next value of a previous page")
	}
	v.raw = value
	return nil
}

func (v *cursorValue) offset() int {
	offset, _ := strconv.Atoi(v.raw)
	return offset
}

type deviceValue struct{ textValue }

func (v *deviceValue) id() string { return v.String() }

func (v *deviceValue) output() *string { return v.value }

func enumFlag(cmd *cobra.Command, name, defaultValue, usage string, allowed ...string) *enumValue {
	value := &enumValue{value: defaultValue, allowed: allowed}
	cmd.Flags().Var(value, name, usage)
	return value
}

func requiredEnumFlag(cmd *cobra.Command, name, usage string, allowed ...string) *enumValue {
	value := enumFlag(cmd, name, "", usage+" (required)", allowed...)
	if err := cmd.MarkFlagRequired(name); err != nil {
		panic(err)
	}
	return value
}

func optionalIntFlag(cmd *cobra.Command, name, usage string, minimum, maximum int) *intValue {
	value := &intValue{min: minimum, max: maximum}
	cmd.Flags().Var(value, name, usage)
	return value
}

func textFlag(cmd *cobra.Command, name, usage string) *textValue {
	value := &textValue{}
	cmd.Flags().Var(value, name, usage)
	return value
}

func limitFlag(cmd *cobra.Command, defaultLimit, maximum int) *intValue {
	value := &intValue{value: &defaultLimit, min: 1, max: maximum}
	cmd.Flags().Var(value, "limit", "maximum items per page")
	return value
}

func cursorFlag(cmd *cobra.Command) *cursorValue {
	value := &cursorValue{}
	cmd.Flags().Var(value, "cursor", "continue from the next value of a previous page")
	return value
}

func deviceFlag(cmd *cobra.Command) *deviceValue {
	value := &deviceValue{}
	cmd.Flags().Var(value, "device", "target device ID from device list (default: the active device)")
	return value
}

func yesFlag(cmd *cobra.Command) *bool {
	return cmd.Flags().Bool("yes", false, "confirm this destructive change")
}

func requireYes(yes bool, action string) error {
	if yes {
		return nil
	}
	return failf(codeConfirmationRequired, "refusing to %s without --yes", action)
}
