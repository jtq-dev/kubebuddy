package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	kubeconfig string

	// Semantic version injected via -ldflags
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

var rootCmd = &cobra.Command{
	Use:   "ktool",
	Short: "KubeBuddy ktool — a friendly Kubernetes CLI for fast insights",
	Long: `ktool is a single-binary CLI that reads your local kubeconfig (out-of-cluster)
and helps you quickly inspect what’s running in your Kubernetes cluster.`,
}

func Execute() {
	rootCmd.PersistentFlags().StringVar(&kubeconfig, "kubeconfig", "", "Path to kubeconfig (default: ~/.kube/config)")
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}

func buildInfo() string {
	return fmt.Sprintf("ktool %s (commit=%s date=%s)", version, commit, date)
}
