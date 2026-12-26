package zabbix

import "encoding/json"

// Weekdays is a bit mask of weekdays for maintenance. Monday is bit zero.
type Weekdays int

// Combine weekday flags with the bitwise OR operator.
const (
	WeekdaysMonday Weekdays = 1 << iota
	WeekdaysTuesday
	WeekdaysWednesday
	WeekdaysThursday
	WeekdaysFriday
	WeekdaysSaturday
	WeekdaysSunday
)

// Valid reports whether at least one known day and no unknown days are set.
func (d Weekdays) Valid() bool { return d > 0 && d < 128 }

// Months is a bit mask of months for maintenance. January is bit zero.
type Months int

// Combine month flags with the bitwise OR operator.
const (
	MonthsJanuary Months = 1 << iota
	MonthsFebruary
	MonthsMarch
	MonthsApril
	MonthsMay
	MonthsJune
	MonthsJuly
	MonthsAugust
	MonthsSeptember
	MonthsOctober
	MonthsNovember
	MonthsDecember
)

// Valid reports whether at least one known month and no unknown months are set.
func (m Months) Valid() bool { return m > 0 && m < 4096 }

// MaintenanceSchedule selects the recurrence of a maintenance period.
// Recurring start times are seconds since midnight in the server time zone.
// Nil start times and intervals request the defaults of the server.
type MaintenanceSchedule interface{ maintenanceSchedule() }

// OneTimeMaintenance starts once at StartDate in Unix seconds.
type OneTimeMaintenance struct{ StartDate *int64 }

// DailyMaintenance runs every 1 to 999 days.
type DailyMaintenance struct{ StartTime, Every *int }

// WeeklyMaintenance runs on Days every 1 to 99 weeks.
type WeeklyMaintenance struct {
	Days             Weekdays
	StartTime, Every *int
}

// MonthlyMaintenanceByDay runs on a numbered day (1 to 31) in selected months.
type MonthlyMaintenanceByDay struct {
	Months    Months
	Day       int
	StartTime *int
}

// MonthlyMaintenanceByWeekday runs on selected weekdays in selected months.
// Every selects the first through fourth occurrence, or 5 for the last.
type MonthlyMaintenanceByWeekday struct {
	Months           Months
	Days             Weekdays
	StartTime, Every *int
}

func (OneTimeMaintenance) maintenanceSchedule()          {}
func (DailyMaintenance) maintenanceSchedule()            {}
func (WeeklyMaintenance) maintenanceSchedule()           {}
func (MonthlyMaintenanceByDay) maintenanceSchedule()     {}
func (MonthlyMaintenanceByWeekday) maintenanceSchedule() {}

// MaintenancePeriodInput selects one schedule and a duration in seconds.
// Nil Period requests the server default of one hour.
type MaintenancePeriodInput struct {
	Schedule MaintenanceSchedule `json:"-"`
	Period   *int                `json:"period,omitempty"`
}

type maintenancePeriod struct {
	Kind      int      `json:"timeperiod_type"`
	Every     *int     `json:"every,omitempty"`
	Month     Months   `json:"month,omitempty"`
	DayOfWeek Weekdays `json:"dayofweek,omitempty"`
	Day       int      `json:"day,omitempty"`
	StartTime *int     `json:"start_time,omitempty"`
	Period    *int     `json:"period,omitempty"`
	StartDate *int64   `json:"start_date,omitempty"`
}

// MarshalJSON emits only the fields of the selected recurrence.
func (p MaintenancePeriodInput) MarshalJSON() ([]byte, error) {
	period, err := p.wire()
	if err != nil {
		return nil, err
	}
	return json.Marshal(period)
}

func (p MaintenancePeriodInput) validate() error {
	_, err := p.wire()
	return err
}

func (p MaintenancePeriodInput) wire() (maintenancePeriod, error) {
	if p.Period != nil && (*p.Period < 300 || *p.Period > 1000*86400-60) {
		return maintenancePeriod{}, ValidationError("maintenance duration must be 300 to 86399940 seconds")
	}
	w, err := scheduleFields(p.Schedule)
	if err != nil {
		return maintenancePeriod{}, err
	}
	w.Period = p.Period
	if w.StartTime != nil && (*w.StartTime < 0 || *w.StartTime > 86340) {
		return maintenancePeriod{}, ValidationError("maintenance start time must be 0 to 86340 seconds")
	}
	if w.Every != nil {
		upper := 5
		if w.Kind == 2 {
			upper = 999
		}
		if w.Kind == 3 {
			upper = 99
		}
		if *w.Every < 1 || *w.Every > upper {
			return maintenancePeriod{}, ValidationError("invalid maintenance repetition interval")
		}
	}
	return w, nil
}

func scheduleFields(schedule MaintenanceSchedule) (maintenancePeriod, error) {
	switch s := schedule.(type) {
	case OneTimeMaintenance:
		if s.StartDate != nil && *s.StartDate < 0 {
			return maintenancePeriod{}, ValidationError("negative maintenance start date")
		}
		return maintenancePeriod{StartDate: s.StartDate}, nil
	case DailyMaintenance:
		return maintenancePeriod{Kind: 2, StartTime: s.StartTime, Every: s.Every}, nil
	case WeeklyMaintenance:
		if !s.Days.Valid() {
			return maintenancePeriod{}, ValidationError("weekly maintenance requires valid weekdays")
		}
		return maintenancePeriod{Kind: 3, DayOfWeek: s.Days, StartTime: s.StartTime, Every: s.Every}, nil
	case MonthlyMaintenanceByDay:
		if !s.Months.Valid() || s.Day < 1 || s.Day > 31 {
			return maintenancePeriod{}, ValidationError("monthly maintenance requires months and a day from 1 to 31")
		}
		return maintenancePeriod{Kind: 4, Month: s.Months, Day: s.Day, StartTime: s.StartTime}, nil
	case MonthlyMaintenanceByWeekday:
		if !s.Months.Valid() || !s.Days.Valid() {
			return maintenancePeriod{}, ValidationError("monthly maintenance requires months and weekdays")
		}
		return maintenancePeriod{Kind: 4, Month: s.Months, DayOfWeek: s.Days, StartTime: s.StartTime, Every: s.Every}, nil
	case *OneTimeMaintenance:
		if s != nil {
			return scheduleFields(*s)
		}
	case *DailyMaintenance:
		if s != nil {
			return scheduleFields(*s)
		}
	case *WeeklyMaintenance:
		if s != nil {
			return scheduleFields(*s)
		}
	case *MonthlyMaintenanceByDay:
		if s != nil {
			return scheduleFields(*s)
		}
	case *MonthlyMaintenanceByWeekday:
		if s != nil {
			return scheduleFields(*s)
		}
	}
	return maintenancePeriod{}, ValidationError("a supported non-nil maintenance schedule is required")
}
