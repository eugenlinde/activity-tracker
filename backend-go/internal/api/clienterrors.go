package api

import (
	"net/http"
	"regexp"
	"strconv"

	"activitytracker/internal/web"
)

type BrowserReporter interface {
	ReportBrowser(name string, frames []string, route string)
}

var (
	errorNamePattern  = regexp.MustCompile(`^[A-Za-z]{1,60}$`)
	errorFramePattern = regexp.MustCompile(`^[A-Za-z0-9._/-]{1,180}:[0-9]{1,7}:[0-9]{1,7}$`)
	errorRoutePattern = regexp.MustCompile(`^[A-Za-z/:_*-]{1,100}$`)
)

func checkPattern(v web.Violations, field string, value *string, pattern *regexp.Regexp, source string) {
	if value != nil && !pattern.MatchString(*value) {
		v.Add(field, `must match "`+source+`"`)
	}
}

func (s *Server) clientError(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Name   web.String   `json:"name"`
		Frames []web.String `json:"frames"`
		Route  web.String   `json:"route"`
	}
	if err := web.DecodeJSON(r, &req); err != nil {
		return err
	}
	v := web.Violations{}
	if req.Name.V == nil {
		v.Add("name", web.MsgNotNull)
	}
	checkPattern(v, "name", req.Name.V, errorNamePattern, "[A-Za-z]{1,60}")
	if req.Frames == nil {
		v.Add("frames", web.MsgNotNull)
	} else if len(req.Frames) < 1 || len(req.Frames) > 20 {
		v.Add("frames", web.SizeMessage(1, 20))
	}
	for i, frame := range req.Frames {
		field := "frames[" + strconv.Itoa(i) + "]"
		if frame.V == nil {
			v.Add(field, web.MsgNotNull)
			continue
		}
		web.CheckSize(v, field, frame.V, 0, 200)
		checkPattern(v, field, frame.V, errorFramePattern, "[A-Za-z0-9._/-]{1,180}:[0-9]{1,7}:[0-9]{1,7}")
	}
	if req.Route.V == nil {
		v.Add("route", web.MsgNotNull)
	}
	checkPattern(v, "route", req.Route.V, errorRoutePattern, "[A-Za-z/:_*-]{1,100}")
	if err := v.Err(); err != nil {
		return err
	}
	if s.Browser != nil {
		frames := make([]string, len(req.Frames))
		for i, f := range req.Frames {
			frames[i] = *f.V
		}
		s.Browser.ReportBrowser(*req.Name.V, frames, *req.Route.V)
	}
	web.NoContent(w)
	return nil
}
