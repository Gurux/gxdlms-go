package dlms

import (
	"bytes"
	"cmp"

	"time"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/objects"
	"github.com/Gurux/gxdlms-go/types"
)

const dateMask = enums.DateTimeSkipsYear | enums.DateTimeSkipsMonth | enums.DateTimeSkipsDay
const clockMask = enums.DateTimeSkipsHour | enums.DateTimeSkipsMinute | enums.DateTimeSkipsSecond

// scheduleFields fills omitted fields with the comparison instant. Scheduled
// wall times are compared without converting the encoded deviation.
func scheduleFields(d types.GXDateTime, now time.Time) ([6]int, [6]int) {
	v := d.Value
	actual := [6]int{now.Year(), int(now.Month()), now.Day(), now.Hour(), now.Minute(), now.Second()}
	want := [6]int{v.Year(), int(v.Month()), v.Day(), v.Hour(), v.Minute(), v.Second()}
	for i, mask := range [...]enums.DateTimeSkips{enums.DateTimeSkipsYear, enums.DateTimeSkipsMonth, enums.DateTimeSkipsDay, enums.DateTimeSkipsHour, enums.DateTimeSkipsMinute, enums.DateTimeSkipsSecond} {
		if d.Skip&mask != 0 {
			want[i] = actual[i]
		}
	}
	if d.Extra&(enums.DateTimeExtraInfoLastDay|enums.DateTimeExtraInfoLastDay2) != 0 {
		want[2] = time.Date(want[0], time.Month(want[1])+1, 0, 0, 0, 0, 0, time.UTC).Day()
		if d.Extra&enums.DateTimeExtraInfoLastDay2 != 0 {
			want[2]--
		}
	}
	return want, actual
}

func compareScheduled(d types.GXDateTime, now time.Time) int {
	want, actual := scheduleFields(d, now)
	for i, x := range want {
		if x != actual[i] {
			return cmp.Compare(x, actual[i])
		}
		if i == 2 && d.Skip&enums.DateTimeSkipsDayOfWeek == 0 && d.DayOfWeek >= 1 && d.DayOfWeek <= 7 {
			if n := cmp.Compare(d.DayOfWeek, (int(now.Weekday())+6)%7+1); n != 0 {
				return n
			}
		}
	}
	return 0
}

// Advance by calendar fields, avoiding a per-second scan for sparse schedules.
func nextScheduled(d types.GXDateTime, now time.Time) time.Time {
	// Recurring dates repeat within one Gregorian calendar cycle.
	limit := now.AddDate(400, 0, 0)
	if d.Skip&enums.DateTimeSkipsYear == 0 {
		limit = time.Date(d.Value.Year()+1, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	for t := now.Truncate(time.Second).Add(time.Second); t.Before(limit); {
		w, a := scheduleFields(d, t)
		switch {
		case w[0] < a[0]:
			return time.Time{}
		case w[0] > a[0]:
			t = time.Date(w[0], 1, 1, 0, 0, 0, 0, time.UTC)
		case w[1] != a[1]:
			t = time.Date(a[0], t.Month()+1, 1, 0, 0, 0, 0, time.UTC)
		case w[2] != a[2] || (d.Skip&enums.DateTimeSkipsDayOfWeek == 0 && d.DayOfWeek >= 1 && d.DayOfWeek <= 7 && d.DayOfWeek != (int(t.Weekday())+6)%7+1):
			t = time.Date(a[0], t.Month(), a[2]+1, 0, 0, 0, 0, time.UTC)
		case w[3] != a[3]:
			t = t.Truncate(time.Hour).Add(time.Hour)
		case w[4] != a[4]:
			t = t.Truncate(time.Minute).Add(time.Minute)
		case w[5] != a[5]:
			t = t.Add(time.Second * time.Duration((w[5]-a[5]+60)%60))
		default:
			return t
		}
	}
	return time.Time{}
}

func inWindow(w types.GXKeyValuePair[types.GXDateTime, types.GXDateTime], now time.Time) bool {
	return compareScheduled(w.Key, now) <= 0 && compareScheduled(w.Value, now) >= 0
}

func (g *GXDLMSServer) scheduledCall(target objects.IGXDLMSBase, index uint8, param any, action bool) bool {
	if target == nil {
		return false
	}
	e := &ValueEventArgs{Target: target, Index: index, Server: g, Settings: g.Settings, Action: action}
	args := []*ValueEventArgs{e}
	var err error
	if action {
		e.Parameters = param
		g.NotifyPreAction(args)
		if !e.Handled && e.Error == 0 {
			_, err = target.Invoke(g.Settings, e)
			g.NotifyPostAction(args)
		}
	} else {
		e.Value = param
		g.NotifyWrite(args)
		if !e.Handled && e.Error == 0 {
			err = target.SetValue(g.Settings, e)
			g.NotifyPostWrite(args)
		}
	}
	return err == nil && e.Error == 0
}

func (g *GXDLMSServer) scheduledScript(table *objects.GXDLMSScriptTable, id uint16, now time.Time) {
	if table == nil {
		return
	}
	for _, script := range table.Scripts {
		if script.Id != id {
			continue
		}
		for _, a := range script.Actions {
			if push, ok := a.Target.(*objects.GXDLMSPushSetup); ok && len(push.CommunicationWindow) > 0 {
				active := false
				for _, w := range push.CommunicationWindow {
					if compareScheduled(w.Key, now) <= 0 && compareScheduled(w.Value, now) > 0 {
						active = true
						break
					}
				}
				if !active {
					continue
				}
			}
			if a.Index <= 0 || !g.scheduledCall(a.Target, uint8(a.Index), a.Parameter, a.Type == enums.ScriptActionTypeExecute) {
				return
			}
		}
	}
}

func (g *GXDLMSServer) calendarDay(c *objects.GXDLMSActivityCalendar, now time.Time) (uint8, bool) {
	for _, obj := range g.Objects {
		if special, ok := obj.(*objects.GXDLMSSpecialDaysTable); ok {
			for _, day := range special.Entries {
				d := day.Date.GXDateTime
				d.Skip |= clockMask
				if compareScheduled(d, now) == 0 {
					return day.DayId, true
				}
			}
		}
	}
	var season *objects.GXDLMSSeasonProfile
	for i := range c.SeasonProfileActive {
		s := &c.SeasonProfileActive[i]
		d := s.Start
		if d.Skip&(dateMask|clockMask) == dateMask|clockMask {
			continue
		}
		d.Skip |= clockMask | enums.DateTimeSkipsDayOfWeek
		if compareScheduled(d, now) <= 0 {
			season = s
		}
	}
	if season == nil && len(c.SeasonProfileActive) > 0 {
		season = &c.SeasonProfileActive[len(c.SeasonProfileActive)-1]
	}
	for _, w := range c.WeekProfileTableActive {
		if season != nil && bytes.Equal(w.Name, season.WeekName) {
			return [...]uint8{w.Sunday, w.Monday, w.Tuesday, w.Wednesday, w.Thursday, w.Friday, w.Saturday}[now.Weekday()], true
		}
	}
	return 0, false
}

func (g *GXDLMSServer) scriptTable(ln string) *objects.GXDLMSScriptTable {
	if ln == "" {
		return nil
	}
	table, _ := g.Objects.FindByLN(enums.ObjectTypeScriptTable, ln).(*objects.GXDLMSScriptTable)
	return table
}

// Run executes COSEM tasks due in the supplied UTC second synchronously.
// It returns the delay from now to the next known task, or (0, false)
// when no next task is known.
// Individual failed tasks do not prevent later objects running.
// Serialize calls with HandleRequest and other access to this server.
func (g *GXDLMSServer) Run(now time.Time) (time.Duration, bool) {
	now = now.UTC()
	epoch := now.Unix()
	var next time.Time
	consider := func(at time.Time) {
		if !at.IsZero() && (next.IsZero() || at.Before(next)) {
			next = at
		}
	}
	for _, obj := range g.Objects {
		if p, ok := obj.(*objects.GXDLMSProfileGeneric); ok && p.CapturePeriod != 0 {
			period := int64(p.CapturePeriod)
			r := epoch % period
			if r < 0 {
				r += period
			}
			consider(time.Unix(epoch+period-r, 0))
			if r == 0 {
				g.scheduledCall(p, 2, int8(0), true)
			}
		}
	}
	if g.executed == nil {
		g.executed = make(map[objects.IGXDLMSBase]int64)
	}
	for _, obj := range g.Objects {
		if a, ok := obj.(*objects.GXDLMSActionSchedule); ok {
			table := a.Target
			if table == nil {
				table = g.scriptTable(a.ExecutedScriptLogicalName)
			}
			if table == nil {
				continue
			}
			for _, d := range a.ExecutionTime {
				consider(nextScheduled(d, now))
				if last, seen := g.executed[a]; (!seen || last < epoch) && compareScheduled(d, now) == 0 {
					g.executed[a] = epoch
					g.scheduledScript(table, a.ExecutedScriptSelector, now)
				}
			}
		}
	}
	for _, obj := range g.Objects {
		if c, ok := obj.(*objects.GXDLMSActivityCalendar); ok {
			d := c.Time
			if !d.Value.IsZero() && d.Skip&(dateMask|clockMask) != dateMask|clockMask {
				consider(nextScheduled(d, now))
				if compareScheduled(d, now) == 0 {
					g.scheduledCall(c, 1, int8(0), true)
				}
			}
			id, found := g.calendarDay(c, now)
			if !found {
				continue
			}
			for _, day := range c.DayProfileTableActive {
				for _, action := range day.DaySchedules {
					d := action.StartTime.GXDateTime
					d.Skip |= dateMask | enums.DateTimeSkipsDayOfWeek
					consider(nextScheduled(d, now))
					if id == day.DayID && compareScheduled(d, now) == 0 {
						g.scheduledScript(g.scriptTable(action.ScriptLogicalName), action.ScriptSelector, now)
					}
				}
			}
		}
	}
	for _, obj := range g.Objects {
		if a, ok := obj.(*objects.GXDLMSAutoConnect); ok {
			for _, w := range a.CallingWindow {
				consider(nextScheduled(w.Key, now))
				if last, seen := g.executed[a]; (!seen || last < epoch) && inWindow(w, now) {
					g.executed[a] = epoch
					g.scheduledCall(a, 1, int8(0), true)
				}
			}
		}
	}
	s := g.Settings
	if s != nil && (s.Connected&enums.ConnectionStateDlms != 0 || len(s.PreEstablishedSystemTitle) != 0) && !g.session.lastRequest.IsZero() {
		var timeout uint16
		if useHdlc(s.InterfaceType) && g.HdlcSetup != nil {
			timeout = g.HdlcSetup.InactivityTimeout
		}
		if s.InterfaceType == enums.InterfaceTypeWRAPPER && g.WrapperSetup != nil {
			timeout = g.WrapperSetup.InactivityTimeout
		}
		if timeout != 0 {
			deadline := g.session.lastRequest.Add(time.Duration(timeout) * time.Second)
			if !deadline.After(now) {
				if g.Disconnected != nil {
					g.Disconnected()
				}
				g.Reset()
			} else {
				consider(deadline)
			}
		}
	}
	if next.IsZero() {
		return 0, false
	}
	return next.Sub(now), true
}
