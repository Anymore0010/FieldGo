// Package standquery generates and validates stand_query training annotations.
package standquery

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// The snapshot is copied from
// Multilingual_Data_Process/common/data/protocol/intent_protocol.json
// (schema intent_protocol/v9). To update it, copy that file over
// internal/standquery/intent_protocol.json and rebuild. Users can point the
// tool at a newer file through the protocol path setting.
//
//go:embed intent_protocol.json
var protocolFS embed.FS

const embeddedProtocolPath = "intent_protocol.json"

// WeatherPages maps the fixed weather page intents to their exact stand_query.
var WeatherPages = map[string]string{
	"open_weather":    "打开天气",
	"close_weather":   "关闭天气",
	"refresh_weather": "刷新天气",
}

// Protocol is the subset of intent_protocol.json the generator reads.
type Protocol struct {
	Schema    string                   `json:"schema"`
	TypeCodes map[string]int           `json:"type_codes"`
	Services  map[string]*ServiceBlock `json:"services"`
	Hash      string                   `json:"-"`
}

// ServiceBlock is one service in the protocol.
type ServiceBlock struct {
	Summary      string                `json:"summary"`
	AllowedSlots map[string]SlotSpec   `json:"allowed_slots"`
	Intents      map[string]*IntentDef `json:"intents"`
}

// SlotSpec describes one extractable slot family.
type SlotSpec struct {
	Zh      string   `json:"zh"`
	Indexed bool     `json:"indexed"`
	Kou     bool     `json:"扣槽"`
	Chou    bool     `json:"抽槽"`
	ZhPool  []string `json:"zh_pool"`
}

// IntentDef is one intent and its type variants.
type IntentDef struct {
	Status   string      `json:"status"`
	Zh       string      `json:"zh"`
	Category string      `json:"category"`
	Types    []TypeBlock `json:"types"`
}

// TypeBlock is one type variant of an intent.
type TypeBlock struct {
	Type                 string            `json:"type"`
	StandQuery           bool              `json:"stand_query"`
	Description          string            `json:"description"`
	Templates            []string          `json:"templates"`
	Slots                []string          `json:"slots"`
	SlotValues           map[string]string `json:"slot_values"`
	NLU                  string            `json:"nlu"`
	NLUValues            string            `json:"nlu_values"`
	InfiniteSlotExamples []string          `json:"infinite_slot_examples"`
	FCSupported          *bool             `json:"fc_supported"`
}

// LoadProtocol reads the embedded snapshot, or path when it is non-empty.
func LoadProtocol(path string) (*Protocol, error) {
	var (
		data []byte
		err  error
	)
	if strings.TrimSpace(path) == "" {
		data, err = protocolFS.ReadFile(embeddedProtocolPath)
	} else {
		data, err = os.ReadFile(path)
	}
	if err != nil {
		return nil, fmt.Errorf("无法读取协议文件：%w", err)
	}
	return ParseProtocolBytes(data)
}

// ParseProtocolBytes parses and validates a protocol document.
func ParseProtocolBytes(data []byte) (*Protocol, error) {
	trimmed := []byte(strings.TrimPrefix(string(data), "\ufeff"))
	var p Protocol
	if err := json.Unmarshal(trimmed, &p); err != nil {
		return nil, fmt.Errorf("协议 JSON 解析失败：%w", err)
	}
	if errs := ValidateContract(&p); len(errs) > 0 {
		limit := len(errs)
		if limit > 5 {
			limit = 5
		}
		msg := strings.Join(errs[:limit], "；")
		if len(errs) > limit {
			msg += fmt.Sprintf("（共 %d 项）", len(errs))
		}
		return nil, fmt.Errorf("协议结构校验失败：%s", msg)
	}
	sum := sha256.Sum256(trimmed)
	p.Hash = hex.EncodeToString(sum[:])
	return &p, nil
}

// ValidateContract mirrors annotation_core.protocol.validate_contract enough
// to catch a truncated or corrupted protocol before a batch starts.
func ValidateContract(p *Protocol) []string {
	if p == nil {
		return []string{"协议不能为空"}
	}
	var errs []string
	if !strings.HasPrefix(p.Schema, "intent_protocol/") {
		errs = append(errs, "缺少 intent_protocol schema")
	}
	if len(p.Services) == 0 {
		return append(errs, "services 必须是非空对象")
	}
	for service, block := range p.Services {
		if strings.TrimSpace(service) == "" {
			errs = append(errs, "service 名称不能为空")
			continue
		}
		if block == nil {
			errs = append(errs, service+" 必须是对象")
			continue
		}
		if len(block.Intents) == 0 {
			errs = append(errs, service+".intents 必须是非空对象")
			continue
		}
		for intent, item := range block.Intents {
			if item == nil {
				errs = append(errs, service+"."+intent+" 必须是对象")
				continue
			}
			if len(item.Types) == 0 {
				errs = append(errs, service+"."+intent+".types 必须是非空数组")
				continue
			}
			seen := map[string]bool{}
			for _, tb := range item.Types {
				if tb.Type == "" {
					// chat/s0 intentionally use an empty type code, which is valid.
					if service != "chat" && service != "s0" {
						errs = append(errs, fmt.Sprintf("%s.%s.types 项缺少 type", service, intent))
						continue
					}
				}
				if seen[tb.Type] {
					errs = append(errs, fmt.Sprintf("%s.%s 存在重复 type %q", service, intent, tb.Type))
				}
				seen[tb.Type] = true
			}
			if len(errs) > 30 {
				errs = append(errs, "协议错误过多，请检查 JSON 结构")
				return errs
			}
		}
	}
	return errs
}

// Service returns a service block.
func (p *Protocol) Service(name string) (*ServiceBlock, bool) {
	b, ok := p.Services[name]
	return b, ok && b != nil
}

// Intent returns an intent definition and whether it is active.
func (p *Protocol) Intent(service, intent string) (*IntentDef, *TypeBlock, bool) {
	block, ok := p.Service(service)
	if !ok {
		return nil, nil, false
	}
	def, ok := block.Intents[intent]
	if !ok || def == nil || def.Status == "deprecated" || def.Status == "proposed" {
		return nil, nil, false
	}
	return def, nil, true
}

// ActiveIntent reports whether the intent exists and is active.
func (p *Protocol) ActiveIntent(service, intent string) bool {
	_, _, ok := p.Intent(service, intent)
	return ok
}

// Types returns the declared type codes of an active intent.
func (p *Protocol) Types(service, intent string) []string {
	def, _, ok := p.Intent(service, intent)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(def.Types))
	for _, tb := range def.Types {
		out = append(out, tb.Type)
	}
	return out
}

// TypeBlock returns one type variant.
func (p *Protocol) TypeBlock(service, intent, typeCode string) (*TypeBlock, bool) {
	def, _, ok := p.Intent(service, intent)
	if !ok {
		return nil, false
	}
	for i := range def.Types {
		if def.Types[i].Type == typeCode {
			return &def.Types[i], true
		}
	}
	return nil, false
}

// Slot returns the allowed slot spec for a service.
func (p *Protocol) Slot(service, family string) (SlotSpec, bool) {
	block, ok := p.Service(service)
	if !ok || block.AllowedSlots == nil {
		return SlotSpec{}, false
	}
	spec, ok := block.AllowedSlots[family]
	return spec, ok
}

// AllowedSlots returns a service's allowed slot map.
func (p *Protocol) AllowedSlots(service string) map[string]SlotSpec {
	block, ok := p.Service(service)
	if !ok {
		return nil
	}
	return block.AllowedSlots
}

// ResolveType picks the single type of an intent, or "" when the intent has
// several and the model must choose.
func (p *Protocol) ResolveType(service, intent string) (string, int, bool) {
	types := p.Types(service, intent)
	if len(types) == 0 {
		return "", 0, false
	}
	if len(types) == 1 {
		return types[0], 1, true
	}
	return "", len(types), true
}

// ActiveIntentCount reports the number of active intents for a service.
func (p *Protocol) ActiveIntentCount(service string) int {
	block, ok := p.Service(service)
	if !ok {
		return 0
	}
	n := 0
	for _, def := range block.Intents {
		if def != nil && def.Status != "deprecated" && def.Status != "proposed" {
			n++
		}
	}
	return n
}

var slotNameRE = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)

// SlotFamily strips a trailing numeric index from a slot key.
func SlotFamily(name string) string {
	i := len(name)
	for i > 0 && name[i-1] >= '0' && name[i-1] <= '9' {
		i--
	}
	return name[:i]
}

// SlotIndex returns the numeric suffix of a slot key, or "" when unindexed.
func SlotIndex(name string) string {
	return name[len(SlotFamily(name)):]
}
