package port

import "encoding/json"

type RuleCache interface {
	Get(decisionKey string) (json.RawMessage, bool)
	GetAll() map[string]json.RawMessage
	ReplaceAll(newItems map[string]json.RawMessage)
	IsLoaded() bool
	MarkLoaded()
}
