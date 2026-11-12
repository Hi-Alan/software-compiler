package main

// Single validation gate for BIR + PS. All read, apply, diagnostics,
// completeness and compile-state endpoints call validateDir or validateStaged.
// INTEGRATION: internal/bmedit/metavalidate.ValidateDir(dir) should replace
// validateDir; its Result{Diagnostics,Errors,Warnings,Compilable} shape is the
// shape of validationResult below.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/presentation"
)

type validationResult struct {
	Diagnostics []diagnostic.Diagnostic `json:"diagnostics"`
	Errors      int                     `json:"errors"`
	Warnings    int                     `json:"warnings"`
	Compilable  bool                    `json:"compilable"`
	business    *bir.Document
}

func (r validationResult) compileState() string {
	if r.Compilable {
		return "compilable"
	}
	return "draft"
}

func (r validationResult) message() string {
	if len(r.Diagnostics) == 0 {
		return ""
	}
	var out []string
	for _, d := range r.Diagnostics {
		if d.Severity == diagnostic.SeverityError {
			out = append(out, d.Code+" at "+d.Location+": "+d.Message)
		}
	}
	if len(out) == 0 {
		return ""
	}
	return strings.Join(out, "; ")
}

func validateDir(dir string) validationResult {
	result := validationResult{}
	if _, err := os.Stat(filepath.Join(dir, birFilename)); err != nil {
		result.Diagnostics = append(result.Diagnostics, newDiagnostic("BME-001", "Business IR is missing: "+err.Error(), birFilename))
	}
	doc, birDiags, birErr := bir.LoadFromDirWithDiagnostics(dir)
	result.Diagnostics = append(result.Diagnostics, birDiags...)
	if birErr != nil {
		result.Diagnostics = append(result.Diagnostics, newDiagnostic("BME-002", birErr.Error(), birFilename))
	} else {
		result.business = doc
	}
	// Presentation Spec diagnostics are part of the same gate; Check does not
	// see PS, so a PS-only edit can never reach the compiler as a silent pass.
	spec, found, psDiags, psErr := presentation.LoadFromDir(dir)
	result.Diagnostics = append(result.Diagnostics, psDiags...)
	if psErr != nil {
		result.Diagnostics = append(result.Diagnostics, newDiagnostic("BME-003", psErr.Error(), psFilename))
	} else if found && spec != nil {
		// Cross-check the PS app binding against the BIR application name.
		if doc != nil && doc.App.Name != "" && spec.App != "" && spec.App != doc.App.Name {
			result.Diagnostics = append(result.Diagnostics, newDiagnostic("BME-004",
				fmt.Sprintf("presentation app %q does not match BIR app %q", spec.App, doc.App.Name), psFilename+".app"))
		}
		if doc != nil {
			_, interactDiags := presentation.ExpandInteractions(spec, doc)
			result.Diagnostics = append(result.Diagnostics, interactDiags...)
		}
		_, layoutDiags := presentation.ExpandLayouts(spec)
		result.Diagnostics = append(result.Diagnostics, layoutDiags...)
	}
	// compile.Check runs Normalize, Relation and Pattern Expand. Its error and
	// diagnostics join the same collection rather than a second validator.
	check, checkErr := compile.Check(dir)
	if check != nil {
		result.Diagnostics = append(result.Diagnostics, check.Diagnostics...)
	}
	if checkErr != nil && len(diagnostic.FromError(checkErr)) == 0 {
		result.Diagnostics = append(result.Diagnostics, newDiagnostic("BME-005", checkErr.Error(), birFilename))
	}
	result.finish()
	return result
}

func validateStaged(dir string) validationResult { return validateDir(dir) }

func newDiagnostic(code, message, location string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{
		Code: code, Severity: diagnostic.SeverityError, Message: message, Location: location,
	}
}

func (r *validationResult) finish() {
	for _, d := range r.Diagnostics {
		switch d.Severity {
		case diagnostic.SeverityError:
			r.Errors++
		case diagnostic.SeverityWarning:
			r.Warnings++
		}
	}
	r.Compilable = r.Errors == 0 && r.business != nil
}

type validationFunc func(string) validationResult

// defaultValidation is the integration point for metavalidate.ValidateDir.
var defaultValidation validationFunc = validateDir

func (s *server) validationForDir(dir string) validationResult {
	return defaultValidation(dir)
}
