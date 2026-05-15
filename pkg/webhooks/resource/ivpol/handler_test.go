package ivpol

import (
	"context"
	"testing"
	"time"

	"github.com/go-logr/logr"
	"github.com/kyverno/kyverno/pkg/config"
	"github.com/kyverno/kyverno/pkg/webhooks/handlers"
	"github.com/stretchr/testify/assert"
	admissionv1 "k8s.io/api/admission/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

func TestNewHandler(t *testing.T) {
	handlerNew := New(nil, nil, nil, false, nil)

	assert.Equal(t, &handler{
		nil,
		nil,
		nil,
		false,
		nil,
	}, handlerNew)
}

func TestMutate(t *testing.T) {
	ctx := context.Background()
	ctx = context.WithValue(ctx, "policies", "test-notary")
	handler := NewFakeHandler()
	kyvernoNamespace := config.KyvernoNamespace()
	logger := logr.Discard()
	request := handlers.AdmissionRequest{
		AdmissionRequest: admissionv1.AdmissionRequest{
			UID:       types.UID("test-uid"),
			Name:      "test-request",
			Namespace: kyvernoNamespace,
			Kind: metav1.GroupVersionKind{
				Group:   "",
				Version: "v1",
				Kind:    "ConfigMap",
			},
			Resource: metav1.GroupVersionResource{
				Group:    "",
				Version:  "v1",
				Resource: "configmaps",
			},
			Operation: admissionv1.Update,
		},
	}

	response := handler.Mutate(ctx, logger, request, "", time.Now())
	assert.Equal(t, request.UID, response.UID)
	assert.True(t, response.Allowed)
	assert.Nil(t, response.Warnings)
}

