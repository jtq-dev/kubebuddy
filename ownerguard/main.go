package main

import (
	"crypto/tls"
	"flag"
	"fmt"
	"os"

	"kubebuddy/ownerguard/webhook"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

func main() {
	var (
		certDir   string
		addr      string
		labelKey  string
	)

	flag.StringVar(&certDir, "cert-dir", "/certs", "Directory containing tls.crt and tls.key")
	flag.StringVar(&addr, "addr", ":9443", "Webhook listen address")
	flag.StringVar(&labelKey, "label-key", "owner", "Label key to enforce on Deployments")
	flag.Parse()

	cfg := ctrl.GetConfigOrDie()

	mgr, err := ctrl.NewManager(cfg, ctrl.Options{
		WebhookServer: newWebhookServer(addr, certDir),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "manager:", err)
		os.Exit(1)
	}

	// Register validating webhook endpoint
	validator := &webhook.OwnerLabelValidator{LabelKey: labelKey}
	mgr.GetWebhookServer().Register("/validate-deployments-owner", &admission.Webhook{Handler: validator})

	fmt.Println("OwnerGuard webhook running on", addr)
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		fmt.Fprintln(os.Stderr, "start:", err)
		os.Exit(1)
	}
}

func newWebhookServer(addr, certDir string) manager.WebhookServer {
	s := ctrl.NewWebhookServer(ctrl.WebhookServerOptions{
		Port:    9443,
		CertDir: certDir,
		TLSOpts: []func(*tls.Config){},
	})
	_ = addr // kept for clarity; controller-runtime uses Port
	return s
}
