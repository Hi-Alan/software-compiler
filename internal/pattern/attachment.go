package pattern

import (
	"fmt"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/naming"
	"github.com/Alan/SoftwareCompiler/internal/routepath"
)

// AttachmentPattern projects file/attachment management capabilities onto a host entity.
// It requires crud and provides upload, download, preview, and storage backend abstraction.
type AttachmentPattern struct{}

func (AttachmentPattern) Name() string { return "attachment" }

func (AttachmentPattern) Requires() []string { return []string{"crud"} }

type attachmentConfig struct {
	StorageBackend       string          `json:"storage_backend"`
	MaxFileSizeBytes     *int64          `json:"max_file_size_bytes"`
	FileTypes            []string        `json:"file_types"`
	ThumbnailGeneration  thumbnailConfig `json:"thumbnail_generation"`
	VirusScan            virusScanConfig `json:"virus_scan"`
	AccessInheritance    bool            `json:"access_inheritance"`
	ParentEntityRelation string          `json:"parent_entity_relation"`
}

type thumbnailConfig struct {
	Enabled bool `json:"enabled"`
}

type virusScanConfig struct {
	Enabled bool `json:"enabled"`
}

const (
	defaultMaxFileSize = 10 * 1024 * 1024 // 10MB
)

var defaultFileTypes = []string{"image/jpeg", "image/png", "application/pdf"}

var allowedStorageBackends = map[string]bool{
	"local": true,
	"s3":    true,
	"oss":   true,
}

func (AttachmentPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	var cfg attachmentConfig
	if err := decodeParams("attachment", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}

	e := ctx.Entity.Name
	path := naming.ResourcePath(e)

	// --- Validate: host entity has fields (PAT-ATT-001) ---
	if len(ctx.Entity.Fields) == 0 {
		return capir.EntityCapabilities{}, patternDiagnostic("attachment", e, "PAT-ATT-001",
			"attachment requires host entity to have at least one field")
	}

	// --- Validate: storage_backend (PAT-ATT-002) ---
	storageBackend := cfg.StorageBackend
	if storageBackend == "" {
		storageBackend = "local"
	}
	if !allowedStorageBackends[storageBackend] {
		return capir.EntityCapabilities{}, patternDiagnostic("attachment", e, "PAT-ATT-002",
			fmt.Sprintf("attachment storage_backend %q is not one of local|s3|oss", cfg.StorageBackend))
	}

	// --- Validate: max_file_size_bytes >= 1KB (PAT-ATT-003) ---
	maxFileSize := int64(defaultMaxFileSize)
	if cfg.MaxFileSizeBytes != nil {
		maxFileSize = *cfg.MaxFileSizeBytes
		if maxFileSize < 1024 {
			return capir.EntityCapabilities{}, patternDiagnostic("attachment", e, "PAT-ATT-003",
				fmt.Sprintf("attachment max_file_size_bytes %d must be >= 1KB (1024 bytes)", maxFileSize))
		}
	}

	// --- Default file_types ---
	fileTypes := cfg.FileTypes
	if len(fileTypes) == 0 {
		fileTypes = defaultFileTypes
	}

	// --- Endpoint construction ---
	// The merge algebra requires every endpoint's Resource to equal its
	// host entity (validateMergedCapabilities, PAT-INV-001); the sub-resource
	// shape lives in the path, exactly like the lifecycle transition route.
	// The previous "attachments"/"attachment"/"attachment_preview" resource
	// names made every attachment declaration fail the merge — a dead path
	// no fixture had ever compiled (surfaced by the S3a-5 capabilities
	// probe).
	attachmentsPath := "/" + path + "/attachments"
	uploadRoute := routepath.Collection(attachmentsPath)
	downloadRoute := routepath.Member(attachmentsPath, routepath.RecordSlot, "")
	previewRoute := routepath.Member(attachmentsPath, routepath.RecordSlot, "/preview")

	endpoints := []capir.EndpointCap{
		{
			Resource:  e,
			Style:     "rest_resource",
			Path:      uploadRoute.PortableSpelling(),
			Route:     uploadRoute,
			Parameter: "id",
			Actions:   []string{"create"}, // upload
		},
		{
			Resource:  e,
			Style:     "rest_resource",
			Path:      downloadRoute.PortableSpelling(),
			Route:     downloadRoute,
			Parameter: "id",
			Actions:   []string{"get"}, // download
		},
		{
			Resource:  e,
			Style:     "rest_resource",
			Path:      previewRoute.PortableSpelling(),
			Route:     previewRoute,
			Parameter: "id",
			Actions:   []string{"get"}, // preview
		},
	}

	// --- Query intents ---
	queryIntents := []string{"file_supported"}
	if cfg.ThumbnailGeneration.Enabled {
		queryIntents = append(queryIntents, "thumbnail_generation_enabled")
	}
	if cfg.VirusScan.Enabled {
		queryIntents = append(queryIntents, "virus_scan_enabled")
	}

	// --- Storage-side configuration (S3a-5 closing batch) ---
	// The validated configuration (defaults applied) now reaches the
	// capability IR. Before this carrier the params were validated and then
	// dropped: the IR could not express what had been declared, and the v2
	// pipeline had no way to report the file behavior as declared but
	// unexecuted. Nothing consumes the section for rendering yet — the v2
	// lowering reports it (KERN-017) and lists pattern:attachment as pending.
	attachmentCaps := &capir.AttachmentCapabilities{
		StorageBackend:      storageBackend,
		MaxFileSizeBytes:    maxFileSize,
		FileTypes:           fileTypes,
		AccessInheritance:   cfg.AccessInheritance,
		ThumbnailGeneration: cfg.ThumbnailGeneration.Enabled,
		VirusScan:           cfg.VirusScan.Enabled,
	}

	caps := capir.EntityCapabilities{
		Entity:       e,
		Patterns:     []string{"attachment"},
		Endpoints:    endpoints,
		QueryIntents: queryIntents,
		Attachment:   attachmentCaps,
	}
	var warn error
	if cfg.AccessInheritance && cfg.ParentEntityRelation == "" {
		warn = patternWarning("attachment", e, "PAT-ATTC-WARN-001",
			"access inheritance is enabled but no parent_entity_relation is configured; attachments use their own CRUD access rules")
	}
	return caps, warn
}

// validateFileTypes validates that MIME type allowlist entries contain '/'.
func validateFileTypes(fileTypes []string) error {
	for _, ft := range fileTypes {
		if !strings.Contains(ft, "/") {
			return fmt.Errorf("invalid MIME type %q: must contain '/'", ft)
		}
	}
	return nil
}
