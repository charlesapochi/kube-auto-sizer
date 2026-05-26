package mutation

import (
	"encoding/json"
	"fmt"
	"log"

	admissionv1 "k8s.io/api/admission/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/serializer"
)

var (
	runtimeScheme = runtime.NewScheme()
	codecs        = serializer.NewCodecFactory(runtimeScheme)
	deserializer  = codecs.UniversalDeserializer()
)

type PatchOperation struct {
	Op    string      `json:"op"`
	Path  string      `json:"path"`
	Value interface{} `json:"value,omitempty"`
}

func ProcessAdmissionReview(body []byte) ([]byte, error) {
	var admissionReviewReq admissionv1.AdmissionReview
	if _, _, err := deserializer.Decode(body, nil, &admissionReviewReq); err != nil {
		return nil, fmt.Errorf("could not decode admission review: %w", err)
	}

	req := admissionReviewReq.Request
	var admissionResponse *admissionv1.AdmissionResponse

	if req == nil {
		return nil, fmt.Errorf("invalid admission review request: request block is empty")
	}

	var pod corev1.Pod
	if err := json.Unmarshal(req.Object.Raw, &pod); err != nil {
		log.Printf("Failed to unmarshal raw pod object: %v", err)
		admissionResponse = &admissionv1.AdmissionResponse{
			Result: &metav1.Status{Message: err.Error()},
		}
	} else {
		admissionResponse = mutatePod(&pod)
	}

	admissionReviewResp := admissionv1.AdmissionReview{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "admission.k8s.io/v1",
			Kind:       "AdmissionReview",
		},
		Response: admissionResponse,
	}
	admissionReviewResp.Response.UID = req.UID

	return json.Marshal(admissionReviewResp)
}

func mutatePod(pod *corev1.Pod) *admissionv1.AdmissionResponse {
	var patches []PatchOperation

	// Soft opt-in check using labels
	if val, ok := pod.Labels["kube-auto-sizer/enabled"]; !ok || val != "true" {
		return &admissionv1.AdmissionResponse{Allowed: true}
	}

	// Added tracking metadata to signify this workload was optimized by the platform
	patches = append(patches, PatchOperation{
		Op:    "add",
		Path:  "/metadata/labels/kube-auto-sizer~1optimized",
		Value: "true",
	})

	// Iterate through containers to enforce resource guardrails
	for i, container := range pod.Spec.Containers {
		if container.Resources.Limits == nil {
			patches = append(patches, PatchOperation{
				Op:   "add",
				Path: fmt.Sprintf("/spec/containers/%d/resources/limits", i),
				Value: map[string]string{
					"cpu":    "1000m",
					"memory": "1Gi",
				},
			})
		}
	}

	patchBytes, err := json.Marshal(patches)
	if err != nil {
		return &admissionv1.AdmissionResponse{Result: &metav1.Status{Message: err.Error()}}
	}

	patchType := admissionv1.PatchTypeJSONPatch
	return &admissionv1.AdmissionResponse{
		Allowed:   true,
		Patch:     patchBytes,
		PatchType: &patchType,
	}
}
