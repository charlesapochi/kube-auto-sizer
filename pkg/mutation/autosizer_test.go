package mutation

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestMutatePod_WithLabel(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Labels: map[string]string{
				"kube-auto-sizer/enabled": "true",
			},
		},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{
				{
					Name:  "ml-worker",
					Image: "python:3.11-slim",
				},
			},
		},
	}

	resp := mutatePod(pod)

	if !resp.Allowed {
		t.Errorf("Expected pod to be allowed, but was blocked")
	}

	if resp.Patch == nil {
		t.Errorf("Expected patch payload to be generated, got nil")
	}
}

func TestMutatePod_WithoutLabel(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Labels: map[string]string{},
		},
	}

	resp := mutatePod(pod)

	if !resp.Allowed {
		t.Errorf("Expected unlabelled pod to be passed through cleanly")
	}

	if resp.Patch != nil {
		t.Errorf("Expected no patch payload for unlabelled workloads, got %s", string(resp.Patch))
	}
}
