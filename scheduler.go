// Copyright 2026 Kirill Scherba. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// scheduler.go — the rhythm of the goals.
//
// A list of goals is a list nobody reads; a goal reviewed every Friday is a goal that moves. The
// module therefore keeps three tasks in the installation's schedule (scheduler-mcp, reached through
// the installation's own /api/mcp/scheduler): a plan of the day, a weekly review, a monthly cleanup.
//
// The tasks are the module's: created when it is enabled, removed when the person turns the rhythm
// off or the module goes away. The prompt of each task *is* the instruction for that session — this is
// the only place where "read the goals" belongs, because that session exists for nothing else
// (29.11.2026).
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// reviewTask is one task the module keeps in the schedule.
type reviewTask struct {
	Title  string
	Action string
	Every  string
	// At is the time of day (UTC) of the first run; hour and minute.
	Hour, Minute int
	// Weekday is the weekday of the first run for a weekly task (-1: any day).
	Weekday int
	// Day is the day of the month of the first run for a monthly task (0: unused). Weekday must be -1
	// when it is set: "the first of the month" is not "a Monday".
	Day int
}

// reviewTasks are the three rhythms. The titles are the identity: a task with this title is ours, and
// a second one is never created.
func reviewTasks() []reviewTask {
	return []reviewTask{
		{
			Title: "Цели: план дня",
			Every: "24h",
			Hour:  6, Minute: 30, Weekday: -1, // 09:30 MSK
			Action: "План дня по целям и делам установки.\n\n" +
				"1. Прочитай активные цели (memory_goal_list) и дела модуля «Цели» (deed_list, только открытые).\n" +
				"2. Собери короткое сообщение, 5-7 строк, без воды:\n" +
				"   - события календаря на сегодня, если они есть (calendar_list через mail-mcp);\n" +
				"   - открытые дела и просроченные (срок раньше сегодняшнего);\n" +
				"   - цели, у которых дедлайн в ближайшие 7 дней, с прогрессом;\n" +
				"   - до трёх целей, не двигавшихся больше 30 дней, и «и ещё N» в конце;\n" +
				"   - одно предложенное действие на сегодня.\n" +
				"3. Если сегодня суббота или воскресенье — ответь одним словом «тихо» и ничего не перечисляй.\n" +
				"4. Не выдумывай прогресс и не упрекай: только факты и одно предложение.",
		},
		{
			Title: "Цели: обзор недели",
			Every: "168h",
			Hour:  14, Minute: 0, Weekday: 5, // пятница 17:00 MSK
			Action: "Обзор целей за неделю.\n\n" +
				"1. Прочитай активные цели (memory_goal_list) и дела модуля «Цели» (deed_list, включая закрытые за неделю).\n" +
				"2. Покажи: что сдвинулось (по updated_at и по закрытым делам), что стоит, какие дедлайны близко.\n" +
				"3. Предложи 2-3 цели на закрытие или архив — с причиной в одну строку каждую.\n" +
				"4. Закончи вопросом: какие из предложенных закрываем.\n" +
				"5. Если за неделю не двигалось ничего — скажи это прямо, одной строкой, и назови самую застрявшую.\n" +
				"6. Ничего не закрывай сам: закрытие цели — решение человека.",
		},
		{
			Title: "Цели: уборка месяца",
			Every: "720h",
			Hour:  7, Minute: 0, Weekday: -1, Day: 1, // 1-е число, 10:00 MSK
			Action: "Уборка целей: цели без движения больше 60 дней.\n\n" +
				"1. Прочитай активные цели (memory_goal_list).\n" +
				"2. Отбери те, что не двигались больше 60 дней; по каждой — одна строка и одно предложение:\n" +
				"   в архив / переписать / оставить.\n" +
				"3. Ничего не удаляй и не закрывай сам — это список решений для человека.\n" +
				"4. Если таких целей нет — ответь одной строкой «уборка: нечего».",
		},
	}
}

// schedulerCall runs one tool of the installation's schedule.
func (a *app) schedulerCall(ctx context.Context, tool string, args map[string]any) (json.RawMessage, error) {
	base := strings.TrimRight(a.self, "/")
	if base == "" {
		return nil, fmt.Errorf("адрес установки неизвестен")
	}
	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": tool, "arguments": args},
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/api/mcp/scheduler", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("установка ответила %s: %s", resp.Status, trimText(data))
	}
	var out struct {
		Result *struct {
			IsError bool `json:"isError"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, err
	}
	if out.Error != nil {
		return nil, fmt.Errorf("%s", out.Error.Message)
	}
	if out.Result == nil {
		return nil, fmt.Errorf("пустой ответ расписания")
	}
	if out.Result.IsError {
		text := ""
		if len(out.Result.Content) > 0 {
			text = out.Result.Content[0].Text
		}
		return nil, fmt.Errorf("%s", text)
	}
	if len(out.Result.Content) > 0 {
		return json.RawMessage(out.Result.Content[0].Text), nil
	}
	return nil, nil
}

// scheduledTask is one task as the schedule describes it.
type scheduledTask struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Enabled bool   `json:"enabled"`
}

// listScheduledTasks answers the tasks the installation knows.
func (a *app) listScheduledTasks(ctx context.Context) ([]scheduledTask, error) {
	raw, err := a.schedulerCall(ctx, "scheduler_list", map[string]any{})
	if err != nil {
		return nil, err
	}
	var list []scheduledTask
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &list); err != nil {
			// The tool may answer with an object that holds the list.
			var box struct {
				Tasks []scheduledTask `json:"tasks"`
			}
			if err2 := json.Unmarshal(raw, &box); err2 != nil {
				return nil, fmt.Errorf("список задач не разобран: %w", err)
			}
			list = box.Tasks
		}
	}
	return list, nil
}

// ensureReviewTasks creates the tasks that are missing and removes the ones the rhythm no longer has.
func (a *app) ensureReviewTasks(ctx context.Context) (created, removed []string, err error) {
	tasks, err := a.listScheduledTasks(ctx)
	if err != nil {
		return nil, nil, err
	}
	have := map[string]scheduledTask{}
	for _, t := range tasks {
		have[t.Title] = t
	}
	want := map[string]bool{}
	if a.reviewEnabled() {
		for _, spec := range reviewTasks() {
			want[spec.Title] = true
			if _, ok := have[spec.Title]; ok {
				continue
			}
			when := nextRun(spec, time.Now().UTC())
			if _, cerr := a.schedulerCall(ctx, "scheduler_create", map[string]any{
				"title": spec.Title, "action": spec.Action, "every": spec.Every, "when": when,
			}); cerr != nil {
				return created, removed, cerr
			}
			created = append(created, spec.Title)
		}
	}
	for title, task := range have {
		if want[title] {
			continue
		}
		if !isReviewTitle(title) {
			continue
		}
		if _, cerr := a.schedulerCall(ctx, "scheduler_delete", map[string]any{"id": task.ID}); cerr != nil {
			return created, removed, cerr
		}
		removed = append(removed, title)
	}
	return created, removed, nil
}

// isReviewTitle tells the module's own tasks from everybody else's: the module never touches a task
// it did not create.
func isReviewTitle(title string) bool {
	for _, spec := range reviewTasks() {
		if spec.Title == title {
			return true
		}
	}
	return false
}

// nextRun answers the RFC3339 moment of the next run of one task.
func nextRun(spec reviewTask, now time.Time) string {
	t := time.Date(now.Year(), now.Month(), now.Day(), spec.Hour, spec.Minute, 0, 0, time.UTC)
	if spec.Day > 0 {
		// The next <Day> of a month: this month if it is still ahead, otherwise the next one.
		t = time.Date(now.Year(), now.Month(), spec.Day, spec.Hour, spec.Minute, 0, 0, time.UTC)
		if !t.After(now) {
			t = time.Date(now.Year(), now.Month()+1, spec.Day, spec.Hour, spec.Minute, 0, 0, time.UTC)
		}
		return t.Format(time.RFC3339)
	}
	if spec.Weekday >= 0 {
		for int(t.Weekday()) != spec.Weekday || !t.After(now) {
			t = t.AddDate(0, 0, 1)
		}
		return t.Format(time.RFC3339)
	}
	if !t.After(now) {
		t = t.AddDate(0, 0, 1)
	}
	return t.Format(time.RFC3339)
}
