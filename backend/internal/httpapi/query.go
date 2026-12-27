package httpapi

import (
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/HiuTV/PersonalTask/backend/internal/task"
)

func parseList(raw string) (task.Query, error) {
	q := task.Query{Page: 1, Limit: 20, Sort: "-created_at"}
	values, err := url.ParseQuery(raw)
	if err != nil {
		return q, task.Invalid
	}
	for key, items := range values {
		if len(items) != 1 || !utf8.ValidString(items[0]) {
			return q, task.Invalid
		}
		v := strings.TrimSpace(items[0])
		if v == "" {
			return q, task.Invalid
		}
		switch key {
		case "trash":
			if v != "true" && v != "false" {
				return q, task.Invalid
			}
			q.Trash = v == "true"
		case "status":
			q.Status = v
		case "priority":
			q.Priority = v
		case "tag":
			q.Tag = v
		case "q":
			q.Search = v
		case "sort":
			q.Sort = v
		case "page":
			q.Page, err = strconv.Atoi(v)
		case "limit":
			q.Limit, err = strconv.Atoi(v)
		default:
			return q, task.Invalid
		}
		if err != nil {
			return q, task.Invalid
		}
	}
	return q, nil
}
