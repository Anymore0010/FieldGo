// Package standquery generates and validates stand_query training annotations.
package standquery

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// The snapshot is copied only from
// Multilingual_Data_Process/common/data/protocol/intent_protocol.json
// (schema intent_protocol/v9). That file is the sole protocol source: no other
// protocol file is read. To update the snapshot, copy that file over
// internal/standquery/intent_protocol.json and rebuild. Users can point the
// tool at a newer file through the protocol path setting or import one.
//
//go:embed intent_protocol.json
var protocolFS embed.FS

const embeddedProtocolPath = "intent_protocol.json"

// Protocol source values.
const (
	SourceBuiltin  = "builtin"
	SourceImported = "imported"
	SourceExternal = "external"
)

// Protocol is the subset of intent_protocol.json the generator reads, plus
// the raw document kept for export.
type Protocol struct {
	Schema     string                   `json:"schema"`
	TypeCodes  map[string]int           `json:"type_codes"`
	Services   map[string]*ServiceBlock `json:"services"`
	Hash       string                   `json:"-"`
	RawJSON    []byte                   `json:"-"`
	Source     string                   `json:"-"`
	SourcePath string                   `json:"-"`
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

// ImportedProtocolPath is where an imported protocol is persisted locally.
func ImportedProtocolPath(dir string) string { return filepath.Join(dir, "protocol.json") }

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

// LoadEffectiveProtocol resolves the protocol currently in effect: an explicit
// external path wins, then a locally imported protocol.json, then the embedded
// snapshot.
func LoadEffectiveProtocol(dir, externalPath string) (*Protocol, error) {
	if strings.TrimSpace(externalPath) != "" {
		p, err := LoadProtocol(externalPath)
		if p != nil {
			p.Source = SourceExternal
			p.SourcePath = externalPath
		}
		return p, err
	}
	if dir != "" {
		imported := ImportedProtocolPath(dir)
		if info, err := os.Stat(imported); err == nil && !info.IsDir() {
			p, err := LoadProtocol(imported)
			if err != nil {
				return nil, fmt.Errorf("已导入的协议文件损坏：%w", err)
			}
			p.Source = SourceImported
			p.SourcePath = imported
			return p, nil
		}
	}
	p, err := LoadProtocol("")
	if p != nil {
		p.Source = SourceBuiltin
	}
	return p, err
}

// ImportProtocol validates data and, only if valid, atomically writes it to
// dir/protocol.json. An invalid document never overwrites the active protocol.
func ImportProtocol(dir string, data []byte) (*Protocol, error) {
	p, err := ParseProtocolBytes(data)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(dir) == "" {
		return nil, fmt.Errorf("工具数据目录不可用")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	path := ImportedProtocolPath(dir)
	tmp, err := os.CreateTemp(dir, ".protocol.*.tmp")
	if err != nil {
		return nil, err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(p.RawJSON); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return nil, err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return nil, err
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return nil, fmt.Errorf("无法保存导入的协议：%w", err)
	}
	p.Source = SourceImported
	p.SourcePath = path
	return p, nil
}

// ImportProtocolFile reads and imports a protocol file.
func ImportProtocolFile(dir, path string) (*Protocol, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("无法读取协议文件：%w", err)
	}
	return ImportProtocol(dir, data)
}

// RestoreBuiltinProtocol removes the locally imported protocol so the embedded
// snapshot takes effect again.
func RestoreBuiltinProtocol(dir string) error {
	if strings.TrimSpace(dir) == "" {
		return nil
	}
	err := os.Remove(ImportedProtocolPath(dir))
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("无法删除已导入的协议：%w", err)
	}
	return nil
}

// ExportProtocol writes the currently effective protocol as formatted JSON.
func ExportProtocol(p *Protocol, path string) error {
	if p == nil || len(p.RawJSON) == 0 {
		return fmt.Errorf("当前没有可导出的协议")
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, bytes.TrimSpace(p.RawJSON), "", "  "); err != nil {
		return fmt.Errorf("协议格式化失败：%w", err)
	}
	buf.WriteByte('\n')
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".protocol-export.*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(buf.Bytes()); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("无法导出协议：%w", err)
	}
	return nil
}

// ParseProtocolBytes parses and validates a protocol document and computes a
// canonical content hash (formatting-independent).
func ParseProtocolBytes(data []byte) (*Protocol, error) {
	trimmed := bytes.TrimSpace([]byte(strings.TrimPrefix(string(data), "\ufeff")))
	var p Protocol
	if err := json.Unmarshal(trimmed, &p); err != nil {
		return nil, fmt.Errorf("协议 JSON 解析失败：%w", err)
	}
	rawErrs := validateRawContract(trimmed)
	if len(rawErrs) == 0 {
		rawErrs = ValidateContract(&p)
	}
	if len(rawErrs) > 0 {
		limit := len(rawErrs)
		if limit > 5 {
			limit = 5
		}
		msg := strings.Join(rawErrs[:limit], "；")
		if len(rawErrs) > limit {
			msg += fmt.Sprintf("（共 %d 项）", len(rawErrs))
		}
		return nil, fmt.Errorf("协议结构校验失败：%s", msg)
	}
	hash, err := canonicalHash(trimmed)
	if err != nil {
		return nil, fmt.Errorf("协议 hash 计算失败：%w", err)
	}
	p.Hash = hash
	p.RawJSON = append([]byte(nil), trimmed...)
	return &p, nil
}

func canonicalHash(data []byte) (string, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var doc any
	if err := dec.Decode(&doc); err != nil {
		return "", err
	}
	canon, err := json.Marshal(doc)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(canon)
	return hex.EncodeToString(sum[:]), nil
}

// validateRawContract checks required fields and value shapes on the raw
// document so a missing stand_query/templates or malformed allowed_slots is
// caught before import.
func validateRawContract(data []byte) []string {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var doc any
	if err := dec.Decode(&doc); err != nil {
		return []string{"协议不是合法 JSON：" + err.Error()}
	}
	root, ok := doc.(map[string]any)
	if !ok {
		return []string{"协议必须是 JSON 对象"}
	}
	var errs []string
	schema, _ := root["schema"].(string)
	if !strings.HasPrefix(schema, "intent_protocol/") {
		errs = append(errs, "schema 必须为 intent_protocol/*")
	}
	services, ok := root["services"].(map[string]any)
	if !ok || len(services) == 0 {
		return append(errs, "services 必须是非空对象")
	}
	for service, rawBlock := range services {
		if strings.TrimSpace(service) == "" {
			errs = append(errs, "service 名称不能为空")
			continue
		}
		block, ok := rawBlock.(map[string]any)
		if !ok {
			errs = append(errs, service+" 必须是对象")
			continue
		}
		if rawSlots, present := block["allowed_slots"]; present && rawSlots != nil {
			slots, ok := rawSlots.(map[string]any)
			if !ok {
				errs = append(errs, service+".allowed_slots 必须是对象")
			} else {
				for name, rawSpec := range slots {
					if !slotNameRE.MatchString(name) {
						errs = append(errs, fmt.Sprintf("%s.allowed_slots 的槽位名 %q 非法", service, name))
						continue
					}
					spec, ok := rawSpec.(map[string]any)
					if !ok {
						errs = append(errs, fmt.Sprintf("%s.allowed_slots.%s 必须是对象", service, name))
						continue
					}
					for _, field := range []string{"indexed", "扣槽", "抽槽"} {
						if v, ok := spec[field]; !ok {
							errs = append(errs, fmt.Sprintf("%s.allowed_slots.%s 缺少 %s", service, name, field))
						} else if _, ok := v.(bool); !ok {
							errs = append(errs, fmt.Sprintf("%s.allowed_slots.%s.%s 必须是布尔值", service, name, field))
						}
					}
					if v, present := spec["zh"]; present {
						if _, ok := v.(string); !ok {
							errs = append(errs, fmt.Sprintf("%s.allowed_slots.%s.zh 必须是字符串", service, name))
						}
					}
					if v, present := spec["zh_pool"]; present && v != nil {
						arr, ok := v.([]any)
						if !ok {
							errs = append(errs, fmt.Sprintf("%s.allowed_slots.%s.zh_pool 必须是数组", service, name))
						} else {
							for _, item := range arr {
								if _, ok := item.(string); !ok {
									errs = append(errs, fmt.Sprintf("%s.allowed_slots.%s.zh_pool 必须只含字符串", service, name))
									break
								}
							}
						}
					}
				}
			}
		}
		intents, ok := block["intents"].(map[string]any)
		if !ok || len(intents) == 0 {
			errs = append(errs, service+".intents 必须是非空对象")
			continue
		}
		for intent, rawIntent := range intents {
			item, ok := rawIntent.(map[string]any)
			if !ok {
				errs = append(errs, service+"."+intent+" 必须是对象")
				continue
			}
			if v, present := item["status"]; present {
				if _, ok := v.(string); !ok {
					errs = append(errs, fmt.Sprintf("%s.%s.status 必须是字符串", service, intent))
				}
			}
			types, ok := item["types"].([]any)
			if !ok || len(types) == 0 {
				errs = append(errs, service+"."+intent+".types 必须是非空数组")
				continue
			}
			seen := map[string]bool{}
			for ti, rawType := range types {
				tb, ok := rawType.(map[string]any)
				if !ok {
					errs = append(errs, fmt.Sprintf("%s.%s.types[%d] 必须是对象", service, intent, ti))
					continue
				}
				tc, present := tb["type"]
				if !present {
					errs = append(errs, fmt.Sprintf("%s.%s.types[%d] 缺少 type", service, intent, ti))
				} else if code, ok := tc.(string); !ok {
					errs = append(errs, fmt.Sprintf("%s.%s.types[%d].type 必须是字符串", service, intent, ti))
				} else {
					if seen[code] {
						errs = append(errs, fmt.Sprintf("%s.%s 存在重复 type %q", service, intent, code))
					}
					seen[code] = true
				}
				if v, present := tb["stand_query"]; !present {
					errs = append(errs, fmt.Sprintf("%s.%s.types[%d] 缺少 stand_query", service, intent, ti))
				} else if _, ok := v.(bool); !ok {
					errs = append(errs, fmt.Sprintf("%s.%s.types[%d].stand_query 必须是布尔值", service, intent, ti))
				}
				if v, present := tb["templates"]; !present {
					errs = append(errs, fmt.Sprintf("%s.%s.types[%d] 缺少 templates", service, intent, ti))
				} else if arr, ok := v.([]any); !ok {
					errs = append(errs, fmt.Sprintf("%s.%s.types[%d].templates 必须是数组", service, intent, ti))
				} else {
					for _, item := range arr {
						if _, ok := item.(string); !ok {
							errs = append(errs, fmt.Sprintf("%s.%s.types[%d].templates 必须只含字符串", service, intent, ti))
							break
						}
					}
				}
				if v, present := tb["slot_values"]; present && v != nil {
					sv, ok := v.(map[string]any)
					if !ok {
						errs = append(errs, fmt.Sprintf("%s.%s.types[%d].slot_values 必须是对象", service, intent, ti))
					} else {
						for k, item := range sv {
							if _, ok := item.(string); !ok {
								errs = append(errs, fmt.Sprintf("%s.%s.types[%d].slot_values.%s 必须是字符串", service, intent, ti, k))
								break
							}
						}
					}
				}
				for _, field := range []string{"description", "nlu", "nlu_values"} {
					if v, present := tb[field]; present {
						if _, ok := v.(string); !ok {
							errs = append(errs, fmt.Sprintf("%s.%s.types[%d].%s 必须是字符串", service, intent, ti, field))
						}
					}
				}
				for _, field := range []string{"slots", "infinite_slot_examples"} {
					if v, present := tb[field]; present && v != nil {
						arr, ok := v.([]any)
						if !ok {
							errs = append(errs, fmt.Sprintf("%s.%s.types[%d].%s 必须是数组", service, intent, ti, field))
						} else {
							for _, item := range arr {
								if _, ok := item.(string); !ok {
									errs = append(errs, fmt.Sprintf("%s.%s.types[%d].%s 必须只含字符串", service, intent, ti, field))
									break
								}
							}
						}
					}
				}
				if v, present := tb["fc_supported"]; present && v != nil {
					if _, ok := v.(bool); !ok {
						errs = append(errs, fmt.Sprintf("%s.%s.types[%d].fc_supported 必须是布尔值或 null", service, intent, ti))
					}
				}
				if len(errs) > 30 {
					errs = append(errs, "协议错误过多，请检查 JSON 结构")
					return errs
				}
			}
		}
	}
	return errs
}

// ValidateContract is the structural check for an already-parsed Protocol.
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
				if seen[tb.Type] {
					errs = append(errs, fmt.Sprintf("%s.%s 存在重复 type %q", service, intent, tb.Type))
				}
				seen[tb.Type] = true
			}
		}
	}
	return errs
}

// SourceLabel describes where the active protocol came from.
func (p *Protocol) SourceLabel() string {
	if p == nil {
		return "未知来源"
	}
	switch p.Source {
	case SourceImported:
		return "已导入协议"
	case SourceExternal:
		return "外部协议路径"
	default:
		return "内置协议快照"
	}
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

// FixedStandQuery derives a deterministic fixed phrase from the protocol: the
// type requires stand_query and declares exactly one constant template with no
// placeholders, optional brackets or alternatives.
func (p *Protocol) FixedStandQuery(service, intent, typeCode string) (string, bool) {
	tb, ok := p.TypeBlock(service, intent, typeCode)
	if !ok || !tb.StandQuery || len(tb.Templates) != 1 {
		return "", false
	}
	tpl := strings.TrimSpace(tb.Templates[0])
	if tpl == "" {
		return "", false
	}
	if strings.ContainsAny(tpl, "<>[]()|%【】") {
		return "", false
	}
	if !hanRE.MatchString(tpl) {
		return "", false
	}
	return tpl, true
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
