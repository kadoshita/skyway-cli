package cmd

import (
	"fmt"

	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// recordingStartCmd represents the start command
var recordingStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start recording by create a recording session",
	Long: `Start recording by create a recording session.
Note: You can specify the single publication ID and content type.
This command cannot specify multiple publication IDs yet.`,
	Run: func(cmd *cobra.Command, args []string) {
		channelId, err := cmd.Flags().GetString("channel-id")
		cobra.CheckErr(err)
		pretty, err := cmd.Flags().GetBool("pretty")
		cobra.CheckErr(err)
		publicationId, err := cmd.Flags().GetString("publication-id")
		cobra.CheckErr(err)
		contentType, err := cmd.Flags().GetString("content-type")
		cobra.CheckErr(err)
		outputServiceName, err := cmd.Flags().GetString("output-service")
		cobra.CheckErr(err)

		outputServiceConfigKey := "skyway.recording.output." + outputServiceName
		if !viper.IsSet(outputServiceConfigKey) {
			cobra.CheckErr(fmt.Errorf("output service %s is not configured", outputServiceName))
		}
		outputServiceConfig, _ := viper.Get(outputServiceConfigKey).(map[string]interface{})

		in := actions.RecordingStartInput{
			ChannelId:         channelId,
			PublicationId:     publicationId,
			ContentType:       contentType,
			OutputServiceName: outputServiceName,
			OutputConfig:      outputServiceConfig,
			AppId:             viper.GetString("skyway.app_id"),
			SecretKey:         viper.GetString("skyway.secret_key"),
			URL:               viper.GetString("skyway.recording.url"),
			Pretty:            pretty,
		}
		cobra.CheckErr(actions.RecordingStart(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func init() {
	recordingCmd.AddCommand(recordingStartCmd)

	recordingStartCmd.Flags().String("channel-id", "", "Channel ID")
	recordingStartCmd.Flags().String("publication-id", "*", "Publication ID")
	recordingStartCmd.Flags().String("content-type", "", "Content type")
	recordingStartCmd.Flags().String("output-service", "", "Target service of save recording files")
}
