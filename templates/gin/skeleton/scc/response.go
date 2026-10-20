package scc

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// The response shapes of this target.
//
// The list envelope's key names are HTTP lexicon, and the scenarios the two
// backend targets share read them across both: `data` carries the rows and
// `meta.total` / `meta.per_page` carry the envelope facts. The spelling lives
// here — the target's own runtime — and nowhere in the compiler.

// Meta is the list envelope's metadata block.
type Meta struct {
	Total       int64 `json:"total"`
	PerPage     int64 `json:"per_page"`
	CurrentPage int64 `json:"current_page"`
	LastPage    int64 `json:"last_page"`
}

// Envelope is a paginated collection response.
type Envelope struct {
	Data any  `json:"data"`
	Meta Meta `json:"meta"`
}

// NewEnvelope builds the collection response from the declared caps. A page
// beyond the end still answers with an empty page rather than an error — the
// envelope is a window over the rows, not a claim that the window is
// non-empty.
func NewEnvelope(rows any, total, perPage, page int64) Envelope {
	lastPage := int64(0)
	if perPage > 0 {
		lastPage = (total + perPage - 1) / perPage
	}
	if lastPage == 0 {
		lastPage = 1
	}
	if page < 1 {
		page = 1
	}
	return Envelope{Data: rows, Meta: Meta{Total: total, PerPage: perPage, CurrentPage: page, LastPage: lastPage}}
}

// ErrorBody is the structured failure surface: a stable code plus a message.
type ErrorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Errors  map[string]string `json:"errors,omitempty"`
}

// Fail answers with one structured error.
func Fail(c *gin.Context, status int, code, message string) {
	c.JSON(status, ErrorBody{Code: code, Message: message})
}

// ValidationFailed answers 422 with the per-field verdicts the validator
// produced. The field names are the declared logical names — the same
// vocabulary the request used, so a client can bind the error back to its
// input without a physical column ever reaching the wire.
func ValidationFailed(c *gin.Context, errs map[string]string) {
	c.JSON(http.StatusUnprocessableEntity, ErrorBody{
		Code:    "validation_failed",
		Message: "The given data was invalid.",
		Errors:  errs,
	})
}

// ValidationConflict answers 422 for a well-formed request that collides with
// a stored row. It keeps the validation code and shape; the difference is the
// message, which names the invariant the generic verdict cannot name.
func ValidationConflict(c *gin.Context, field, message string) {
	c.JSON(http.StatusUnprocessableEntity, ErrorBody{
		Code:    "validation_failed",
		Message: message,
		Errors:  map[string]string{field: message},
	})
}

// TextCell renders one stored value as its CSV text (S5-B). A NULL cell is an
// empty field — never the text "null" — because a spreadsheet cell and an
// absent value are the same thing in a flat file.
func TextCell(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case *string:
		if v == nil {
			return ""
		}
		return *v
	case *int64:
		if v == nil {
			return ""
		}
		return strconv.FormatInt(*v, 10)
	case *bool:
		if v == nil {
			return ""
		}
		return strconv.FormatBool(*v)
	default:
		text, ok := Text(value)
		if !ok {
			return ""
		}
		return text
	}
}

// PageSize reads the list request's page size, clamped to the declared caps.
// An absent or unparsable value falls back to the default — a request that
// says nothing gets the declared window, not the framework's.
func PageSize(c *gin.Context, key string, def, max int64) int64 {
	raw := c.Query(key)
	if raw == "" {
		return def
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n < 1 {
		return def
	}
	if n > max {
		return max
	}
	return n
}

// PageNumber reads the list request's page number. Page 1 is the first page;
// anything below it is clamped up rather than rejected.
func PageNumber(c *gin.Context, key string) int64 {
	raw := c.Query(key)
	if raw == "" {
		return 1
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n < 1 {
		return 1
	}
	return n
}
