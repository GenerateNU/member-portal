package middleware

import (
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/GenerateNU/member-portal/api/internal/capability"
)

const BearerAuth = "bearer"

const capabilityRequirementsKey = "capability"

var secured = []map[string][]string{{BearerAuth: {}}}

func WithAuth(op huma.Operation) huma.Operation {
	op.Security = secured
	op.Errors = appendUnique(op.Errors, http.StatusUnauthorized)
	return op
}

func WithCapability(op huma.Operation, r capability.Requirement) huma.Operation {
	return WithAnyCapability(op, r)
}

func WithAnyCapability(op huma.Operation, reqs ...capability.Requirement) huma.Operation {
	for _, r := range reqs {
		if p := r.Permission(); !capability.InList(p.Capability, p.Modifier) {
			panic(fmt.Sprintf("WithCapability: %q/%q is not in the catalog", p.Capability, p.Modifier))
		}
	}
	op = WithAuth(op)
	if op.Metadata == nil {
		op.Metadata = map[string]any{}
	}
	op.Metadata[capabilityRequirementsKey] = reqs
	op.Description = strings.TrimSpace(op.Description + "\n\nRequires " + DescribeRequirements(reqs) + ".")
	op.Errors = appendUnique(op.Errors, http.StatusForbidden)
	return op
}

func requiresAuth(op *huma.Operation) bool {
	for _, req := range op.Security {
		if _, ok := req[BearerAuth]; ok {
			return true
		}
	}
	return false
}

func capabilityRequirements(op *huma.Operation) ([]capability.Requirement, bool) {
	reqs, ok := op.Metadata[capabilityRequirementsKey].([]capability.Requirement)
	return reqs, ok
}

func DescribeRequirements(reqs []capability.Requirement) string {
	parts := make([]string, len(reqs))
	for i, r := range reqs {
		parts[i] = r.Permission().String()
	}
	return strings.Join(parts, " or ")
}

// MissingCapability describes the 403 for a caller who holds none of reqs. It lists them as separate details, so that the
// portal can show them as a list. purpose completes "you need one of these capabilities", and can be empty.
func MissingCapability(purpose string, reqs ...capability.Requirement) (message string, details []error) {
	message = "you need one of these capabilities"
	if len(reqs) == 1 {
		message = "you need this capability"
	}
	if purpose != "" {
		message += " " + purpose
	}
	for _, r := range reqs {
		details = append(details, &huma.ErrorDetail{Message: r.Permission().Label()})
	}
	return message, details
}

func appendUnique(codes []int, code int) []int {
	if slices.Contains(codes, code) {
		return codes
	}
	return append(codes, code)
}
