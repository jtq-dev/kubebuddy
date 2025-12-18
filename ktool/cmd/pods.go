package cmd

import (
	"context"
	"fmt"
	"time"

	"kubebuddy/ktool/internal/kube"

	"github.com/spf13/cobra"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var (
	namespace string
	allNS     bool
)

func init() {
	podsCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Namespace to query (ignored if --all-namespaces)")
	podsCmd.Flags().BoolVarP(&allNS, "all-namespaces", "A", false, "List pods across all namespaces")
	rootCmd.AddCommand(podsCmd)
}

var podsCmd = &cobra.Command{
	Use:   "pods",
	Short: "List pods grouped by namespace (fast, skimmable output)",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := kube.Client(kubeconfig)
		if err != nil {
			return err
		}

		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()

		ns := namespace
		if allNS {
			ns = ""
		}

		podList, err := client.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{})
		if err != nil {
			return fmt.Errorf("list pods failed: %w", err)
		}

		rows := make([]kube.PodRow, 0, len(podList.Items))
		for _, p := range podList.Items {
			rows = append(rows, kube.PodRow{
				Namespace: p.Namespace,
				Name:      p.Name,
				Ready:     readyString(p),
				Status:    string(p.Status.Phase),
				Node:      p.Spec.NodeName,
				Age:       humanAge(p.CreationTimestamp.Time),
			})
		}

		fmt.Print(kube.TableGrouped(rows))
		return nil
	},
}

func readyString(p v1.Pod) string {
	var ready int
	for _, cs := range p.Status.ContainerStatuses {
		if cs.Ready {
			ready++
		}
	}
	return fmt.Sprintf("%d/%d", ready, len(p.Status.ContainerStatuses))
}

func humanAge(t time.Time) string {
	d := time.Since(t)
	switch {
	case d.Hours() >= 48:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	case d.Hours() >= 2:
		return fmt.Sprintf("%dh", int(d.Hours()))
	case d.Minutes() >= 2:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	default:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
}
