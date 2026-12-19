package standquery

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// Row status values.
const (
	StatusGenerating = "generating"
	StatusOK         = "ok"
	StatusRepaired   = "repaired"
	StatusSkipped    = "skipped"
	StatusFailed     = "failed"
)

// RowInput is one input row after column mapping. UID groups rows into one
// conversation; Text is this row's user utterance.
type RowInput struct {
	UID     string
	Text    string
	Service string
	Intent  string
	Type    string
	Lang    string
}

// Result is the generated output for one input row.
type Result struct {
	StandQuery string   `json:"stand_query"`
	Type       string   `json:"type"`
	Status     string   `json:"status"`
	Issues     []string `json:"issues,omitempty"`
	UsedCache  bool     `json:"-"`
	Calls      int      `json:"-"`
}

// Plan actions.
const (
	ActionCall  = "call"
	ActionSkip  = "skip"
	ActionFixed = "fixed"
	ActionError = "error"
)

// RowPlan is the deterministic decision for one row before any LLM call.
type RowPlan struct {
	Action  string
	Type    string // resolved type, empty when the model must choose
	Lang    string // resolved locale code for the model call
	Result  Result
	Turns   []Turn
	Context string // rendered context used for caching and preview
	Err     string
}

// BatchPlan summarizes a table.
type BatchPlan struct {
	Total     int
	CallCount int
	Skipped   int
	Rows      []RowPlan
}

// BuildPlan parses every row and decides short-circuit outcomes without
// touching the network.
func BuildPlan(p *Protocol, rows []RowInput, defaultLang string, ignoreEntity bool) BatchPlan {
	plan := BatchPlan{Total: len(rows), Rows: make([]RowPlan, len(rows))}
	contexts := BuildContexts(rows)
	for i, row := range rows {
		rp := planRow(p, row, contexts[i], defaultLang)
		plan.Rows[i] = rp
		if rp.Action == ActionCall {
			plan.CallCount++
		}
	}
	plan.Skipped = plan.Total - plan.CallCount
	return plan
}

func planRow(p *Protocol, row RowInput, ctx RowContext, defaultLang string) RowPlan {
	service := strings.TrimSpace(row.Service)
	intent := strings.TrimSpace(row.Intent)
	typeInput := strings.TrimSpace(row.Type)
	lang := strings.TrimSpace(row.Lang)
	if lang == "" {
		lang = defaultLang
	}
	normalizedLang, okLang := ResolveLang(lang, nil)
	if !okLang {
		turns := ctx.Turns
		contextText := RenderMessages(turns)
		return RowPlan{
			Action:  ActionError,
			Turns:   turns,
			Context: contextText,
			Result:  Result{Status: StatusFailed, Issues: []string{fmt.Sprintf("未知语种 %q", lang)}},
		}
	}
	lang = normalizedLang
	if ctx.Err != "" {
		return RowPlan{Action: ActionError, Result: Result{Status: StatusFailed, Issues: []string{"上下文无效：" + ctx.Err}}}
	}
	turns := ctx.Turns
	contextText := RenderMessages(turns)
	fail := func(msg string) RowPlan {
		return RowPlan{Action: ActionError, Turns: turns, Context: contextText, Result: Result{Status: StatusFailed, Issues: []string{msg}}}
	}
	if service == "" {
		return fail("service 为空")
	}
	if _, ok := p.Service(service); !ok {
		return fail(fmt.Sprintf("service %q 未在协议中声明", service))
	}
	if !p.ActiveIntent(service, intent) {
		return fail(fmt.Sprintf("intent %q 不存在、已废弃或未在协议中声明", intent))
	}
	types := p.Types(service, intent)
	if len(types) == 0 {
		return fail("intent 没有允许的 type")
	}
	if typeInput == "" {
		if len(types) == 1 {
			typeInput = types[0]
		} else {
			allNoSQ := true
			for _, t := range types {
				tb, ok := p.TypeBlock(service, intent, t)
				if !ok || tb.StandQuery {
					allNoSQ = false
					break
				}
			}
			if allNoSQ {
				chosen := types[0]
				return RowPlan{
					Action:  ActionSkip,
					Type:    chosen,
					Turns:   turns,
					Context: contextText,
					Result:  Result{StandQuery: "", Type: chosen, Status: StatusSkipped},
				}
			}
			// Let the model choose among the allowed types.
			return RowPlan{Action: ActionCall, Type: "", Lang: lang, Turns: turns, Context: contextText}
		}
	}
	tb, ok := p.TypeBlock(service, intent, typeInput)
	if !ok {
		return fail(fmt.Sprintf("type %q 不在 %s:%s 的允许集合内", typeInput, service, intent))
	}
	if !tb.StandQuery {
		return RowPlan{
			Action:  ActionSkip,
			Type:    typeInput,
			Turns:   turns,
			Context: contextText,
			Result:  Result{StandQuery: "", Type: typeInput, Status: StatusSkipped},
		}
	}
	if fixed, ok := p.FixedStandQuery(service, intent, typeInput); ok {
		return RowPlan{
			Action:  ActionFixed,
			Type:    typeInput,
			Turns:   turns,
			Context: contextText,
			Result:  Result{StandQuery: fixed, Type: typeInput, Status: StatusOK},
		}
	}
	return RowPlan{Action: ActionCall, Type: typeInput, Lang: lang, Turns: turns, Context: contextText}
}

// RunOptions configures a batch run.
type RunOptions struct {
	DefaultLang  string
	IgnoreEntity bool
	Model        string
	Client       *Client
	Cache        *Cache
	Concurrency  int
	MaxRepairs   int
	// OnRowStart is called from a worker goroutine right before a row starts
	// its model call (only rows whose plan action is ActionCall). It may run
	// concurrently for different rows.
	OnRowStart func(index int)
	// OnResult is called in the Run goroutine for each completed row, in
	// completion order. done counts completed rows from 1 to total.
	OnResult func(index int, res Result, done, total int)
}

func (o *RunOptions) normalize() {
	if o.DefaultLang == "" {
		o.DefaultLang = "de"
	}
	o.DefaultLang = NormalizeLang(o.DefaultLang)
	if o.Concurrency < 1 {
		o.Concurrency = 4
	}
	if o.Concurrency > 16 {
		o.Concurrency = 16
	}
	if o.MaxRepairs < 0 {
		o.MaxRepairs = 0
	}
	if o.MaxRepairs == 0 {
		o.MaxRepairs = 2
	}
}

// Run processes every row, calling the LLM only for rows that need it.
func Run(ctx context.Context, p *Protocol, rows []RowInput, opts RunOptions) []Result {
	opts.normalize()
	results := make([]Result, len(rows))
	plan := BuildPlan(p, rows, opts.DefaultLang, opts.IgnoreEntity)

	completed := 0
	total := len(rows)
	for i := range results {
		if plan.Rows[i].Action != ActionCall {
			results[i] = plan.Rows[i].Result
			completed++
			if opts.OnResult != nil {
				opts.OnResult(i, results[i], completed, total)
			}
		}
	}

	jobs := make(chan int)
	doneCh := make(chan int, total+1)
	var wg sync.WaitGroup
	go func() {
		defer close(jobs)
		for i, rp := range plan.Rows {
			if rp.Action != ActionCall {
				continue
			}
			select {
			case jobs <- i:
			case <-ctx.Done():
				return
			}
		}
	}()
	for range opts.Concurrency {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				if opts.OnRowStart != nil {
					opts.OnRowStart(i)
				}
				results[i] = processCall(ctx, p, rows[i], plan.Rows[i], opts)
				doneCh <- i
			}
		}()
	}
	go func() {
		wg.Wait()
		close(doneCh)
	}()
	for i := range doneCh {
		completed++
		if opts.OnResult != nil {
			opts.OnResult(i, results[i], completed, total)
		}
	}
	for i := range results {
		if results[i].Status == "" {
			results[i] = Result{Status: StatusFailed, Issues: []string{"已取消"}}
			completed++
			if opts.OnResult != nil {
				opts.OnResult(i, results[i], completed, total)
			}
		}
	}
	return results
}

func processCall(ctx context.Context, p *Protocol, row RowInput, rp RowPlan, opts RunOptions) Result {
	lang := rp.Lang
	if lang == "" {
		raw := strings.TrimSpace(row.Lang)
		if raw == "" {
			raw = opts.DefaultLang
		}
		if code, ok := ResolveLang(raw, nil); ok {
			lang = code
		} else {
			lang = NormalizeLang(raw)
		}
	}
	service := strings.TrimSpace(row.Service)
	intent := strings.TrimSpace(row.Intent)
	typeInput := rp.Type
	expectedType := typeInput

	if ctx.Err() != nil {
		return Result{Type: expectedType, Status: StatusFailed, Issues: []string{"已取消"}}
	}

	var cacheKey string
	if opts.Cache != nil && opts.Client != nil {
		cacheKey = CacheKey(rp.Context, service, intent, typeInput, lang, p.Hash, opts.Client.Config().Model, opts.IgnoreEntity)
		if cached, ok := opts.Cache.Get(cacheKey); ok {
			return Result{
				StandQuery: cached.Label.StandQuery,
				Type:       cached.Type,
				Status:     cached.Status,
				Issues:     append([]string(nil), cached.Issues...),
				UsedCache:  true,
			}
		}
	}

	msgs := BuildMessages(p, PromptRequest{
		Service:   service,
		Intent:    intent,
		TypeInput: typeInput,
		Lang:      lang,
		Turns:     rp.Turns,
	})
	var (
		lastCandidate Label
		lastContent   string
		finalIssues   []string
		calls         int
	)
	labelForCache := func(res Result) CachedResult {
		return CachedResult{
			Label:  Label{Type: res.Type, StandQuery: res.StandQuery},
			Type:   res.Type,
			Status: res.Status,
			Issues: append([]string(nil), res.Issues...),
		}
	}
	save := func(res Result) {
		if opts.Cache != nil && cacheKey != "" && opts.Client != nil {
			_ = opts.Cache.Put(cacheKey, labelForCache(res))
		}
	}
	if opts.Client == nil {
		return Result{Type: expectedType, Status: StatusFailed, Issues: []string{"未配置 LLM 客户端"}}
	}
	for attempt := 0; attempt <= opts.MaxRepairs; attempt++ {
		if ctx.Err() != nil {
			return Result{
				StandQuery: lastCandidate.StandQuery,
				Type:       resultType(expectedType, lastCandidate.Type),
				Status:     StatusFailed,
				Issues:     []string{"已取消"},
				Calls:      calls,
			}
		}
		content, err := opts.Client.Chat(ctx, msgs)
		calls++
		if err != nil {
			if ctx.Err() != nil {
				return Result{
					StandQuery: lastCandidate.StandQuery,
					Type:       resultType(expectedType, lastCandidate.Type),
					Status:     StatusFailed,
					Issues:     []string{"已取消"},
					Calls:      calls,
				}
			}
			return Result{
				StandQuery: lastCandidate.StandQuery,
				Type:       resultType(expectedType, lastCandidate.Type),
				Status:     StatusFailed,
				Issues:     []string{"LLM 调用失败：" + err.Error()},
				Calls:      calls,
			}
		}
		lastContent = content
		label, parseErr := ParseLabel(content)
		if parseErr != nil {
			finalIssues = []string{parseErr.Error()}
			if attempt < opts.MaxRepairs {
				msgs = RepairMessages(msgs, content, lastCandidate, finalIssues)
				continue
			}
			break
		}
		lastCandidate = label

		var errs []string
		validateType := label.Type
		if expectedType != "" {
			validateType = expectedType
			if label.Type != expectedType {
				errs = append(errs, fmt.Sprintf("type 必须为 %q，模型返回了 %q", expectedType, label.Type))
			}
		} else if label.Type == "" {
			allowed := p.Types(service, intent)
			if !(len(allowed) == 1 && allowed[0] == "") {
				errs = append(errs, "type 未指定且模型未返回合法的 type")
			}
		}
		issues := Validate(p, ValidationInput{
			Service:      service,
			Intent:       intent,
			Type:         validateType,
			StandQuery:   label.StandQuery,
			Turns:        rp.Turns,
			Lang:         lang,
			IgnoreEntity: opts.IgnoreEntity,
		})
		errs = append(errs, Errors(issues)...)
		finalIssues = Messages(issues)
		if len(errs) == 0 {
			status := StatusOK
			if tb, ok := p.TypeBlock(service, intent, validateType); ok && !tb.StandQuery {
				status = StatusSkipped
			} else if attempt > 0 {
				status = StatusRepaired
			}
			res := Result{
				StandQuery: label.StandQuery,
				Type:       resultType(expectedType, label.Type),
				Status:     status,
				Issues:     finalIssues,
				Calls:      calls,
			}
			save(res)
			return res
		}
		finalIssues = errs
		if attempt < opts.MaxRepairs {
			msgs = RepairMessages(msgs, content, label, errs)
			continue
		}
		break
	}

	res := Result{
		StandQuery: lastCandidate.StandQuery,
		Type:       resultType(expectedType, lastCandidate.Type),
		Status:     StatusFailed,
		Calls:      calls,
	}
	if len(finalIssues) > 0 {
		res.Issues = finalIssues
	} else if lastContent != "" {
		res.Issues = []string{"模型输出无法解析"}
	}
	save(res)
	return res
}

func resultType(expected, chosen string) string {
	if expected != "" {
		return expected
	}
	return chosen
}
