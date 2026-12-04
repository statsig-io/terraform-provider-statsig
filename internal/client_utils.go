package statsig

import (
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func runWithDiagnostics(handleRequest func(diags diag.Diagnostics) (*APIResponse, error)) diag.Diagnostics {
	var diags diag.Diagnostics
	res, err := handleRequest(diags)
	if err != nil {
		diags.Append(InternalAPIErrorDiagnostic(err))
		return diags
	}

	if res.StatusCode == http.StatusNotFound {
		diags.Append(notFoundDiagnostic{APIErrorDiagnostic(res)})
		return diags
	}

	// The Console API reports 4xx as {message, status} and never populates
	// "errors", so the status has to be checked as well or the failure is
	// swallowed and the zero-value response is written back into state.
	if res.StatusCode >= 400 || res.Errors != nil {
		diags.Append(APIErrorDiagnostic(res))
		return diags
	}

	return diags
}

// notFoundDiagnostic is the error for a 404. It stays an error for create and
// update, but Read and Delete check for it with isNotFound: a resource deleted
// in the Statsig Console is gone, not broken.
type notFoundDiagnostic struct {
	diag.Diagnostic
}

func isNotFound(diags diag.Diagnostics) bool {
	for _, d := range diags {
		if _, ok := d.(notFoundDiagnostic); ok {
			return true
		}
	}
	return false
}
