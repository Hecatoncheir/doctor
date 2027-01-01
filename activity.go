package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"github.com/Hecatoncheir/doctor/internal/app"
	pb "github.com/Hecatoncheir/doctor/internal/desktop/v1"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"google.golang.org/protobuf/proto"
)

type activityKey struct{}
type activity struct {
	event *pb.Event
	emit  func(*pb.Event)
}

func observing(ctx context.Context) *activity {
	a, _ := ctx.Value(activityKey{}).(*activity)
	return a
}

var labelPattern = regexp.MustCompile("^[a-z@][a-z0-9._-]{0,62}(/[a-z]+)?$")

func label(id string) string {
	if labelPattern.MatchString(id) {
		return id
	}
	return ""
}

func (a *activity) send(phase pb.Event_Phase) {
	e := proto.Clone(a.event).(*pb.Event)
	e.Phase = phase
	a.emit(e)
}

// Берём только идентификаторы для навигации. Аргументы plan и apply могут содержать секреты.
func initialTarget(tool string, raw json.RawMessage) string {
	var args struct{ Target, Code, Symptom, View string }
	switch tool {
	case "doctor_check", "doctor_explain", "doctor_diagnose", "doctor_history":
		if json.Unmarshal(raw, &args) != nil {
			return ""
		}
	default:
		return ""
	}
	switch tool {
	case "doctor_check":
		return label(args.Target)
	case "doctor_explain":
		id, _, _ := strings.Cut(args.Code, "/")
		return label(id)
	case "doctor_diagnose":
		return label(args.Symptom)
	default:
		return label(args.View)
	}
}

func observeSummary(ctx context.Context, lines ...string) {
	if a := observing(ctx); a != nil && len(a.event.Summary) < 64 {
		for _, line := range lines {
			if line != "" && len(line) <= 1024 {
				a.event.Summary = append(a.event.Summary, line)
			}
		}
	}
}

func observeCatalog(ctx context.Context, app *app.App) {
	a := observing(ctx)
	if a == nil {
		return
	}
	for _, entry := range app.Entries {
		if len(a.event.Catalog) >= 256 {
			break
		}
		if app.System.Applies(entry.Manifest) {
			a.event.Catalog = append(a.event.Catalog, &pb.Reading{Id: entry.ID, Name: app.Name(entry), GroupName: app.CheckGroup(entry), Status: "MANUAL"})
		}
	}
}

// Не передаём целиком произвольный ответ инструмента.
func observe(emit func(*pb.Event)) mcp.Middleware {
	session := rand.Text()
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			call, ok := req.(*mcp.CallToolRequest)
			if !ok || call.Params == nil || method != "tools/call" {
				return next(ctx, method, req)
			}
			a := &activity{emit: emit, event: &pb.Event{Operation: rand.Text(), Session: session, Tool: label(call.Params.Name)}}
			a.event.Target = initialTarget(a.event.Tool, call.Params.Arguments)
			a.send(pb.Event_STARTED)
			result, err := next(context.WithValue(ctx, activityKey{}, a), method, req)
			out, _ := result.(*mcp.CallToolResult)
			switch {
			case ctx.Err() != nil:
				a.send(pb.Event_CANCELLED)
			case err != nil || out == nil || out.IsError || a.event.Phase == pb.Event_FAILED:
				a.send(pb.Event_FAILED)
			case a.event.Phase == pb.Event_AWAITING: // План уже опубликован под блокировкой.
			case a.event.Phase == pb.Event_CANCELLED:
				a.send(pb.Event_CANCELLED)
			default:
				a.send(pb.Event_COMPLETED)
			}
			return result, err
		}
	}
}
func observeErrors(ctx context.Context, errors []string) {
	if a := observing(ctx); a != nil && len(errors) > 0 {
		a.event.Phase = pb.Event_FAILED
	}
}

func observeCount(ctx context.Context, n int) {
	if a := observing(ctx); a != nil {
		a.event.Count = int32(n)
	}
}

func observeTarget(ctx context.Context, target string) {
	if a := observing(ctx); a != nil {
		a.event.Target = label(target)
	}
}
func progress(ctx context.Context, target, checkError string) func(app.Report) {
	a := observing(ctx)
	if a == nil {
		return nil
	}
	return newResults(func(row app.Item) {
		if a.event.Count == 0 {
			observeTarget(ctx, target)
		}
		if row.Status != app.Waiting {
			a.event.Count++
		}
		e := proto.Clone(a.event).(*pb.Event)
		e.Phase = pb.Event_PROGRESS
		e.Target = label(row.ID)
		e.Status = labelStatus(row.DisplayStatus())
		e.Reading = reading(row)
		if row.Status == "ERROR" {
			e.Reading.Message = checkError
			e.Reading.Details = nil
		}
		if proto.Size(e) > 120<<10 {
			e.Reading.Details = nil
			e.Reading.Metrics = nil
		}
		a.emit(e)
	})
}
func labelStatus(s string) string {
	switch s {
	case "WAIT", "RUN", "WARN", "CRITICAL", "FAIL", "ERROR", "PASS", "INFO", "SKIP", "UNKNOWN":
		return s
	}
	return ""
}

// Идентификатор для отображения плана независим от токена исполнения.
func (p *pending) watchPlan(ctx context.Context, v plan) {
	a := observing(ctx)
	if a == nil {
		return
	}
	a.event.Target = label(string(v.Kind)) + " " + label(v.Target)
	a.event.Risk = label(v.Risk)
	a.event.Rights = label(v.Rights)
	if v.Apply == nil {
		return
	}
	a.event.PlanId = a.event.Operation
	a.event.Phase = pb.Event_AWAITING
	p.activity = a
	a.send(pb.Event_AWAITING)
	p.timer = time.AfterFunc(time.Until(p.expires), func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.activity == a {
			p.endPlan(pb.Event_EXPIRED)
			p.token = ""
			p.apply = nil
			p.result = nil
		}
	})
}
func (p *pending) endPlan(phase pb.Event_Phase) {
	if p.activity == nil {
		return
	}
	p.timer.Stop()
	if phase != pb.Event_UNSPECIFIED {
		p.activity.send(phase)
	}
	p.activity = nil
}
func (p *pending) linkPlan(ctx context.Context, confirmed bool) {
	if p.activity == nil {
		return
	}
	if a := observing(ctx); a != nil {
		prev := p.activity.event
		a.event.PlanId = prev.PlanId
		a.event.Target = prev.Target
		a.event.Risk = prev.Risk
		a.event.Rights = prev.Rights
		if confirmed {
			a.send(pb.Event_PROGRESS)
		} else {
			a.event.Phase = pb.Event_CANCELLED
		}
	}
	p.endPlan(pb.Event_UNSPECIFIED)
}

func (p *pending) abandon() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.endPlan(pb.Event_CANCELLED)
	p.token = ""
	p.apply = nil
	p.result = nil
}
