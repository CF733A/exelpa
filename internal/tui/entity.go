package tui

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/list"
)

// тип поля
type fieldKind int

const (
	fieldText fieldKind = iota
	fieldBool
	fieldPicker
)

// функция создания новой записи прямо из picker-поля (например, новой группы компаний)
type quickCreateFunc func(ctx context.Context, name string) (id int, label string, err error)

// поле формы
type field struct {
	key      string
	label    string
	required bool
	kind     fieldKind
	picker   func(ctx context.Context) ([]pickerOption, error)

	// необязательная возможность создать новую запись прямо из списка выбора
	createLabel string // например "+ Create new group"; пусто — создание недоступно
	create      quickCreateFunc
}

// строка списка
type record struct {
	id     int
	title  string
	desc   string
	detail string
	values map[string]string
}

func (r record) Title() string       { return r.title }
func (r record) Description() string { return r.desc }
func (r record) FilterValue() string { return r.title }

// вкладка сущности
type entityTab struct {
	name   string
	fields []field
	lst    list.Model
	loaded bool

	fetch  func(ctx context.Context) ([]record, error)
	create func(ctx context.Context, values map[string]string) (int, error)
	update func(ctx context.Context, id int, values map[string]string) error
	remove func(ctx context.Context, id int) error
}

func newEntityTab(name string, fields []field) *entityTab {
	delegate := list.NewDefaultDelegate()
	l := list.New(nil, delegate, 0, 0)
	l.Title = name
	l.SetShowHelp(false)
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	return &entityTab{name: name, fields: fields, lst: l}
}

func (t *entityTab) reload(ctx context.Context) error {
	records, err := t.fetch(ctx)
	if err != nil {
		return err
	}
	items := make([]list.Item, len(records))
	for i, r := range records {
		items[i] = r
	}
	t.lst.SetItems(items)
	t.loaded = true
	return nil
}

func (t *entityTab) selected() (record, bool) {
	item := t.lst.SelectedItem()
	if item == nil {
		return record{}, false
	}
	return item.(record), true
}

func (t *entityTab) setSize(width, height int) {
	t.lst.SetSize(width, height)
}

// создание формы
func (t *entityTab) newForm(editing *record) *formModel {
	f := &formModel{title: t.name + ": create"}
	if editing != nil {
		f.title = fmt.Sprintf("%s: edit #%d", t.name, editing.id)
		f.editingID = editing.id
	}
	f.fields = make([]formField, len(t.fields))
	for i, def := range t.fields {
		ff := formField{def: def}
		switch def.kind {
		case fieldBool:
			if editing != nil {
				ff.boolVal = editing.values[def.key] == "true"
			}
		case fieldPicker:
			if editing != nil {
				if id, err := strconv.Atoi(editing.values[def.key]); err == nil {
					ff.pickerID = id
				}
				ff.pickerLabel = editing.values[def.key+"_label"]
			}
		default:
			ff.input = newTextInput()
			if editing != nil {
				ff.input.SetValue(editing.values[def.key])
			}
		}
		f.fields[i] = ff
	}
	if f.fields[0].def.kind == fieldText {
		f.fields[0].input.Focus()
	}
	return f
}

func renderDetail(r record, ok bool) string {
	if !ok {
		return "No record selected."
	}
	return r.detail
}

func parseIntField(values map[string]string, key string) (int, error) {
	v := strings.TrimSpace(values[key])
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("%s must be a number", key)
	}
	return n, nil
}
