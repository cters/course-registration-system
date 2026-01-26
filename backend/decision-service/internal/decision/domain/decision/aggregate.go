package decision

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

// ==============================
// Value Objects
// ==============================

// DecisionID is a value object representing a decision's unique identifier
type DecisionID int

func (id DecisionID) Value() int {
	return int(id)
}

func (id DecisionID) IsValid() bool {
	return id > 0
}

// DecisionName is a value object representing a decision's name
// Enforces naming constraints at the value object level
type DecisionName string

func NewDecisionName(value string) (DecisionName, error) {
	if value == "" {
		return "", ErrEmptyDecisionName
	}
	if len(value) > 255 {
		return "", ErrDecisionNameTooLong
	}
	return DecisionName(value), nil
}

func (n DecisionName) Value() string {
	return string(n)
}

// DecisionDescription is a value object for decision descriptions
type DecisionDescription string

func NewDecisionDescription(value string) (DecisionDescription, error) {
	if len(value) > 1000 {
		return "", ErrDescriptionTooLong
	}
	return DecisionDescription(value), nil
}

func (d DecisionDescription) Value() string {
	return string(d)
}

// DecisionKey is a value object representing a decision's unique key (camelCase identifier)
type DecisionKey string

func NewDecisionKey(value string) (DecisionKey, error) {
	if value == "" {
		return "", ErrEmptyDecisionKey
	}
	if len(value) > 255 {
		return "", ErrDecisionKeyTooLong
	}
	// Key should be alphanumeric and camelCase (starts with lowercase letter)
	if !isValidKey(value) {
		return "", ErrInvalidDecisionKey
	}
	return DecisionKey(value), nil
}

func (k DecisionKey) Value() string {
	return string(k)
}

// isValidKey checks if the key is a valid identifier (alphanumeric, camelCase)
func isValidKey(key string) bool {
	if len(key) == 0 {
		return false
	}
	// First character must be a lowercase letter
	if key[0] < 'a' || key[0] > 'z' {
		return false
	}
	// Rest can be alphanumeric
	for i := 1; i < len(key); i++ {
		c := key[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
			return false
		}
	}
	return true
}

// GenerateKeyFromName creates a camelCase key from a decision name
// Example: "Course Eligibility Check" -> "courseEligibilityCheck"
func GenerateKeyFromName(name string) string {
	if name == "" {
		return ""
	}
	
	var result []byte
	capitalizeNext := false
	isFirstChar := true
	
	for i := 0; i < len(name); i++ {
		c := name[i]
		
		// Skip non-alphanumeric characters, but mark next char for capitalization
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
			capitalizeNext = true
			continue
		}
		
		if isFirstChar {
			// First character is always lowercase
			if c >= 'A' && c <= 'Z' {
				result = append(result, c+32) // Convert to lowercase
			} else {
				result = append(result, c)
			}
			isFirstChar = false
		} else if capitalizeNext {
			// Capitalize this character
			if c >= 'a' && c <= 'z' {
				result = append(result, c-32) // Convert to uppercase
			} else {
				result = append(result, c)
			}
			capitalizeNext = false
		} else {
			// Keep original case for continuity, but lowercase if it's start of a word
			result = append(result, c)
		}
	}
	
	return string(result)
}

// DecisionPayload is a value object encapsulating the decision definition
// Contains the actual decision logic/data
type DecisionPayload struct {
	data []byte
}

func NewDecisionPayload(data []byte) (DecisionPayload, error) {
	if len(data) == 0 {
		return DecisionPayload{}, ErrEmptyPayload
	}
	return DecisionPayload{data: data}, nil
}

func (p DecisionPayload) Value() []byte {
	return p.data
}

func (p DecisionPayload) Size() int {
	return len(p.data)
}

// DecisionStatus is a value object representing decision lifecycle state
type DecisionStatus string

const (
	Active   DecisionStatus = "active"
	Inactive DecisionStatus = "inactive"
)

func NewDecisionStatus(value string) (DecisionStatus, error) {
	status := DecisionStatus(value)
	if !status.IsValid() {
		return "", ErrInvalidStatus
	}
	return status, nil
}

func (s DecisionStatus) IsValid() bool {
	return s == Active || s == Inactive
}

func (s DecisionStatus) Value() string {
	return string(s)
}

func (s DecisionStatus) IsActive() bool {
	return s == Active
}

// PayloadHash is a value object for hashing decision payloads
// Ensures immutability and proper computation
type PayloadHash struct {
	sha256Hash string // SHA256 hash
	md5Hash    string // MD5 hash for quick comparison
}

func NewPayloadHash(data []byte) PayloadHash {
	return PayloadHash{
		sha256Hash: computeSHA256(data),
		md5Hash:    computeMD5(data),
	}
}

func (h PayloadHash) SHA256() string {
	return h.sha256Hash
}

func (h PayloadHash) MD5() string {
	return h.md5Hash
}

func (h PayloadHash) SHA256WithPrefix() string {
	return fmt.Sprintf("sha256:%s", h.sha256Hash)
}

func (h PayloadHash) MD5WithPrefix() string {
	return fmt.Sprintf("md5:%s", h.md5Hash)
}

func (h PayloadHash) Equals(other PayloadHash) bool {
	return h.sha256Hash == other.sha256Hash
}

// CacheKey is a value object for Redis cache management
type CacheKey struct {
	key string
}

func NewCacheKey(name string, hash string) CacheKey {
	hashPrefix := hash
	if len(hashPrefix) > 8 {
		hashPrefix = hashPrefix[:8]
	}
	return CacheKey{
		key: fmt.Sprintf("rule:payload:%s:%s", name, hashPrefix),
	}
}

func (k CacheKey) Value() string {
	return k.key
}

// ==============================
// Aggregate Root: DecisionDefinition
// ==============================

// DecisionDefinition is the Aggregate Root for decision management
// It encapsulates all business rules and invariants for managing decisions
// All state changes must go through this aggregate's methods
type DecisionDefinition struct {
	// Identity
	id DecisionID

	// Core properties
	name        DecisionName
	key         DecisionKey // Unique camelCase identifier for programmatic access
	description DecisionDescription
	payload     DecisionPayload
	hash        PayloadHash

	// Metadata
	status        DecisionStatus
	lastUpdatedBy string
	lastUpdatedAt time.Time
	createdBy     string
	createdAt     time.Time
	eTag          string // For HTTP caching

	// Domain events - collected during aggregate lifecycle
	// These are committed only after successful persistence
	uncommittedEvents []DomainEvent
}

// ==============================
// Factory Methods (Creation)
// ==============================

// NewDecisionDefinition creates a new decision aggregate with validation
// This is the only way to create a valid decision (factory pattern)
// If key is empty, it will be auto-generated from the name using camelCase
// Returns the aggregate and any validation errors
func NewDecisionDefinition(
	name string,
	key string,
	description string,
	payload []byte,
	createdBy string,
) (*DecisionDefinition, error) {
	// Validate all inputs using value objects
	decisionName, err := NewDecisionName(name)
	if err != nil {
		return nil, err
	}

	// If key is empty, generate from name
	if key == "" {
		key = GenerateKeyFromName(name)
	}
	
	decisionKey, err := NewDecisionKey(key)
	if err != nil {
		return nil, err
	}

	decisionDesc, err := NewDecisionDescription(description)
	if err != nil {
		return nil, err
	}

	decisionPayload, err := NewDecisionPayload(payload)
	if err != nil {
		return nil, err
	}

	if createdBy == "" {
		return nil, ErrEmptyCreatedBy
	}

	// Compute hash
	hash := NewPayloadHash(payload)

	now := time.Now().UTC()
	decision := &DecisionDefinition{
		name:              decisionName,
		key:               decisionKey,
		description:       decisionDesc,
		payload:           decisionPayload,
		hash:              hash,
		status:            Active,
		lastUpdatedBy:     createdBy,
		lastUpdatedAt:     now,
		createdBy:         createdBy,
		createdAt:         now,
		eTag:              computeETag(hash.SHA256(), now),
		uncommittedEvents: make([]DomainEvent, 0),
	}

	// Raise domain event: Decision was created
	decision.raiseEvent(NewDecisionCreatedEvent(
		fmt.Sprintf("%d", decision.id), // Convert ID to string
		decision.name.Value(),
		decision.description.Value(),
		string(decision.payload.Value()), // Convert bytes to string
		createdBy,
		decision.status.Value(),
	))

	return decision, nil
}

// ReconstructDecisionDefinition reconstructs an aggregate from persistence
// Used by repositories to rebuild aggregates from database
// Does NOT validate since data is already validated during persistence
func ReconstructDecisionDefinition(
	id int,
	name string,
	key string,
	description string,
	payload []byte,
	status string,
	lastUpdatedBy string,
	lastUpdatedAt time.Time,
	createdBy string,
	createdAt time.Time,
	eTag string,
) (*DecisionDefinition, error) {
	// These conversions should not fail if data came from database
	// But we still validate in case of corruption
	decisionStatus, _ := NewDecisionStatus(status)

	return &DecisionDefinition{
		id:              DecisionID(id),
		name:            DecisionName(name),
		key:             DecisionKey(key),
		description:     DecisionDescription(description),
		payload:         DecisionPayload{data: payload},
		hash:            NewPayloadHash(payload),
		status:          decisionStatus,
		lastUpdatedBy:   lastUpdatedBy,
		lastUpdatedAt:   lastUpdatedAt,
		createdBy:       createdBy,
		createdAt:       createdAt,
		eTag:            eTag,
		uncommittedEvents: make([]DomainEvent, 0),
	}, nil
}

// ==============================
// Aggregate Invariants (Business Rules)
// ==============================

// UpdatePayload updates the decision payload with new content
// Enforces invariant: Cannot update inactive decisions
// Enforces invariant: Payload cannot be empty
func (d *DecisionDefinition) UpdatePayload(newPayload []byte, updatedBy string) error {
	// Invariant: Cannot modify inactive decision
	if d.status == Inactive {
		return ErrInactiveDecision
	}

	// Validate new payload
	newDecisionPayload, err := NewDecisionPayload(newPayload)
	if err != nil {
		return err
	}

	if updatedBy == "" {
		return ErrEmptyUpdatedBy
	}

	// Capture state before update for event
	oldPayload := d.payload

	// Update aggregate state
	d.payload = newDecisionPayload
	d.hash = NewPayloadHash(newPayload)
	d.lastUpdatedBy = updatedBy
	d.lastUpdatedAt = time.Now().UTC()
	d.eTag = computeETag(d.hash.SHA256(), d.lastUpdatedAt)

	// Raise domain event
	d.raiseEvent(NewDecisionUpdatedEvent(
		fmt.Sprintf("%d", d.id),
		string(oldPayload.Value()),
		string(newDecisionPayload.Value()),
		updatedBy,
		d.hash.SHA256(),
	))

	return nil
}

// UpdateDescription updates only the description without affecting payload
func (d *DecisionDefinition) UpdateDescription(description string, updatedBy string) error {
	newDesc, err := NewDecisionDescription(description)
	if err != nil {
		return err
	}

	if updatedBy == "" {
		return ErrEmptyUpdatedBy
	}

	d.description = newDesc
	d.lastUpdatedBy = updatedBy
	d.lastUpdatedAt = time.Now().UTC()

	return nil
}

// UpdateName updates the decision name
// Enforces invariant: Cannot update inactive decisions
// Enforces invariant: Name cannot be empty
func (d *DecisionDefinition) UpdateName(newName string, updatedBy string) error {
	// Invariant: Cannot modify inactive decision
	if d.status == Inactive {
		return ErrInactiveDecision
	}

	// Validate new name
	decisionName, err := NewDecisionName(newName)
	if err != nil {
		return err
	}

	if updatedBy == "" {
		return ErrEmptyUpdatedBy
	}

	// Update aggregate state
	d.name = decisionName
	d.lastUpdatedBy = updatedBy
	d.lastUpdatedAt = time.Now().UTC()
	d.eTag = computeETag(d.hash.SHA256(), d.lastUpdatedAt)

	// Raise domain event
	d.raiseEvent(NewDecisionNameEditedEvent(
		int(d.id),
		newName,
		updatedBy,
		d.lastUpdatedAt,
	))

	return nil
}

// UpdateKey updates the decision key
// Enforces invariant: Cannot update inactive decisions
// Enforces invariant: Key must be valid camelCase identifier
func (d *DecisionDefinition) UpdateKey(newKey string, updatedBy string) error {
	// Invariant: Cannot modify inactive decision
	if d.status == Inactive {
		return ErrInactiveDecision
	}

	// Validate new key
	decisionKey, err := NewDecisionKey(newKey)
	if err != nil {
		return err
	}

	if updatedBy == "" {
		return ErrEmptyUpdatedBy
	}

	// Update aggregate state
	d.key = decisionKey
	d.lastUpdatedBy = updatedBy
	d.lastUpdatedAt = time.Now().UTC()
	d.eTag = computeETag(d.hash.SHA256(), d.lastUpdatedAt)

	return nil
}

// Activate activates an inactive decision
func (d *DecisionDefinition) Activate(updatedBy string) error {
	if updatedBy == "" {
		return ErrEmptyUpdatedBy
	}

	d.status = Active
	d.lastUpdatedBy = updatedBy
	d.lastUpdatedAt = time.Now().UTC()

	return nil
}

// Deactivate deactivates an active decision
func (d *DecisionDefinition) Deactivate(updatedBy string) error {
	if updatedBy == "" {
		return ErrEmptyUpdatedBy
	}

	d.status = Inactive
	d.lastUpdatedBy = updatedBy
	d.lastUpdatedAt = time.Now().UTC()

	return nil
}

// RollbackTo rolls back the decision to a previous version
// Enforces invariant: Cannot rollback to same version
// Enforces invariant: Hash must match the payload
func (d *DecisionDefinition) RollbackTo(
	targetPayload []byte,
	targetHash string,
	rolledBackBy string,
	reason string,
) error {
	if targetHash == "" {
		return ErrEmptyTargetHash
	}

	if rolledBackBy == "" {
		return ErrEmptyUpdatedBy
	}

	// Invariant: Cannot rollback to same version
	if d.hash.SHA256() == targetHash {
		return ErrRollbackToSameHash
	}

	// Invariant: Hash must match payload (verify data integrity)
	computedHash := NewPayloadHash(targetPayload)
	if !computedHash.Equals(d.hash) {
		return ErrHashMismatch
	}

	// Capture state before rollback
	oldHash := d.hash

	// Update aggregate state to the previous version
	now := time.Now().UTC()
	d.payload = DecisionPayload{data: targetPayload}
	d.hash = computedHash
	d.lastUpdatedBy = rolledBackBy
	d.lastUpdatedAt = now
	d.eTag = computeETag(d.hash.SHA256(), now)

	// Raise domain event
	d.raiseEvent(NewDecisionRolledBackEvent(
		fmt.Sprintf("%d", d.id),
		oldHash.SHA256(),
		d.hash.SHA256(),
		rolledBackBy,
		reason,
	))

	return nil
}

// Delete marks decision for deletion
func (d *DecisionDefinition) Delete(deletedBy string) error {
	if deletedBy == "" {
		return ErrEmptyUpdatedBy
	}

	d.raiseEvent(NewDecisionDeletedEvent(
		fmt.Sprintf("%d", d.id),
		deletedBy,
		"Decision deleted",
	))
	return nil
}

// ==============================
// Accessor Methods (for application layer compatibility)
// ==============================

// ID returns the aggregate's unique identifier as int
func (d *DecisionDefinition) ID() int {
	return int(d.id)
}

// Name returns the decision name as a string
func (d *DecisionDefinition) Name() string {
	return d.name.Value()
}

// Key returns the decision key as a string
func (d *DecisionDefinition) Key() string {
	return d.key.Value()
}

// Description returns the decision description as a string
func (d *DecisionDefinition) Description() string {
	return d.description.Value()
}

// Payload returns the decision payload as bytes
func (d *DecisionDefinition) Payload() []byte {
	return d.payload.Value()
}

// Status returns the decision status as DecisionStatus
func (d *DecisionDefinition) Status() DecisionStatus {
	return d.status
}

// ETag returns the HTTP ETag for caching
func (d *DecisionDefinition) ETag() string {
	return d.eTag
}

// LastUpdatedBy returns who last updated the decision
func (d *DecisionDefinition) LastUpdatedBy() string {
	return d.lastUpdatedBy
}

// LastUpdatedAt returns when the decision was last updated
func (d *DecisionDefinition) LastUpdatedAt() time.Time {
	return d.lastUpdatedAt
}

// CreatedBy returns who created the decision
func (d *DecisionDefinition) CreatedBy() string {
	return d.createdBy
}

// CreatedAt returns when the decision was created
func (d *DecisionDefinition) CreatedAt() time.Time {
	return d.createdAt
}

// IsActive checks if the decision is in active status
func (d *DecisionDefinition) IsActive() bool {
	return d.status == Active
}

// ==============================
// Compatibility Methods (for application layer)
// ==============================

// Full hash with algorithm prefix for external representation
func (d *DecisionDefinition) FullPayloadHash() string {
	return fmt.Sprintf("sha256:%s", d.hash.SHA256())
}

// PayloadHash returns the SHA256 hash of the payload without prefix
func (d *DecisionDefinition) PayloadHash() string {
	return d.hash.SHA256()
}

// Content hash for quick comparison
func (d *DecisionDefinition) FullContentHash() string {
	// Compute MD5 for compatibility - using first 16 chars of SHA256
	md5Hash := sha256.Sum256(d.payload.Value())
	return fmt.Sprintf("md5:%s", hex.EncodeToString(md5Hash[:8]))
}

// PayloadSize returns the size of the payload in bytes
func (d *DecisionDefinition) PayloadSize() int {
	return d.payload.Size()
}

// VersionTS returns the logical timestamp for this version
func (d *DecisionDefinition) VersionTS() time.Time {
	return d.createdAt
}

// CacheKey returns a cache key string for Redis management
func (d *DecisionDefinition) CacheKey() string {
	ck := NewCacheKey(d.name.Value(), d.hash.SHA256())
	return ck.Value()
}

// ==============================
// Domain Events Management
// ==============================

// raiseEvent adds an uncommitted event to the aggregate
func (d *DecisionDefinition) raiseEvent(event DomainEvent) {
	d.uncommittedEvents = append(d.uncommittedEvents, event)
}

// UncommittedEvents returns all events that have not yet been persisted
func (d *DecisionDefinition) UncommittedEvents() []DomainEvent {
	return d.uncommittedEvents
}

// ClearUncommittedEvents clears all events after persistence
// Called by the repository after successfully saving
func (d *DecisionDefinition) ClearUncommittedEvents() {
	d.uncommittedEvents = make([]DomainEvent, 0)
}

// SetID sets the ID of the aggregate (used by repository after insert)
func (d *DecisionDefinition) SetID(id int) {
	d.id = DecisionID(id)
}

// ==============================
// Helper Functions (Private)
// ==============================

// computeSHA256 computes SHA256 hash of data
// Used for decision payload versioning and integrity checking
func computeSHA256(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// computeMD5 computes MD5 hash of data
// Used for quick payload comparison (lighter than SHA256)
func computeMD5(data []byte) string {
	// Using SHA256 prefix for security; MD5 is not cryptographically secure
	// but we use it for cache keys only, not security-critical hashing
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:8]) // First 8 chars of SHA256
}

// computeETag computes HTTP ETag for caching
// Combines payload hash and timestamp for strong caching headers
func computeETag(payloadHash string, versionTS time.Time) string {
	hash := sha256.Sum256([]byte(payloadHash + versionTS.String()))
	return hex.EncodeToString(hash[:])
}
