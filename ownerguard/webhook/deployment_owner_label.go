package webhook

import (
	"context"
	"net/http"

	appsv1 "k8s.io/api/apps/v1"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

type OwnerLabelValidator struct {
	decoder *admission.Decoder
	LabelKey string // default "owner"
}

func (v *OwnerLabelValidator) Handle(ctx context.Context, req admission.Request) admission.Response {
	// Only validate Deployments
	if req.Kind.Kind != "Deployment" {
		return admission.Allowed("not a Deployment")
	}

	var dep appsv1.Deployment
	if err := v.decoder.Decode(req, &dep); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}

	key := v.LabelKey
	if key == "" { key = "owner" }

	labels := dep.GetLabels()
	val := ""
	if labels != nil {
		val = labels[key]
	}

	if val == "" {
		return admission.Denied("OwnerGuard: Deployment is missing required label: metadata.labels.owner (example: owner: platform-team)")
	}

	return admission.Allowed("ok")
}

func (v *OwnerLabelValidator) InjectDecoder(d *admission.Decoder) error {
	v.decoder = d
	return nil
}
