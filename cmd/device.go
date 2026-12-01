package cmd

import (
	"fmt"
	"strings"

	"github.com/mathisarends/spoti/internal/spotify"
	"github.com/spf13/cobra"
)

func newDeviceCmd() *cobra.Command {
	return group("device", "List Spotify Connect devices and move playback between them", deviceListCmd(), deviceTransferCmd())
}

func deviceLine(d spotify.Device) string {
	line := fmt.Sprintf("%s  %s (%s)", d.ID, d.Name, d.Type)
	if d.VolumePercent != nil {
		line += fmt.Sprintf(" volume %d%%", *d.VolumePercent)
	}
	if d.IsActive {
		line += " [active]"
	}
	return line
}

func deviceListCmd() *cobra.Command {
	return leaf(effectRead, &cobra.Command{
		Use:     "list",
		Short:   "List online devices",
		Example: "  spoti device list",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient()
			if err != nil {
				return err
			}
			devices, err := client.Devices(cmd.Context())
			if err != nil {
				return err
			}
			return writeList(cmd, list[spotify.Device]{Items: devices, Total: ptr(len(devices))}, deviceLine)
		},
	})
}

func deviceTransferCmd() *cobra.Command {
	cmd := leaf(effectIdempotent, &cobra.Command{
		Use:   "transfer <device-id>",
		Short: "Move playback to another device",
		Long: `Move playback to another device.

Playback starts on the new device unless --no-play is set, which keeps it
playing or paused as it was.`,
		Example: "  spoti device transfer 0d1841b0976bae2a3a310dd74c0f3df354899bc8 --no-play",
		Args:    cobra.ExactArgs(1),
	})
	noPlay := cmd.Flags().Bool("no-play", false, "preserve the current playing or paused state")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		deviceID := args[0]
		if strings.TrimSpace(deviceID) == "" {
			return usageErrorf("the device ID must not be empty")
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		if err := client.TransferPlayback(cmd.Context(), deviceID, !*noPlay); err != nil {
			return err
		}
		return writeChange(cmd, deviceResult{&deviceID}, "Playback moved to "+deviceID+".")
	}
	return cmd
}
