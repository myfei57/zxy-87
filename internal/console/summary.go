package console

import "net/http"

func (s *Server) summary(w http.ResponseWriter, r *http.Request) {
	units := s.supervisor.Units()
	out := make([]map[string]any, 0, len(units))
	for _, unit := range units {
		load := s.supervisor.Gen().Load(unit)
		margin := s.supervisor.Bleed().Margin(unit, load)
		surge := s.supervisor.Comp().SurgeDemand(unit, load, s.supervisor.Bleed().Position(unit))
		out = append(out, map[string]any{
			"unit":       unit,
			"phase":      s.supervisor.UnitState(unit).Phase,
			"load":       load,
			"speed":      s.supervisor.Gen().Speed(unit),
			"surge":      surge,
			"margin":     margin,
			"setpoint":   s.supervisor.Fuel().CurrentSetpoint(unit),
			"lowLimit":   s.supervisor.Fuel().LowLimit(unit),
			"stage":      s.supervisor.Comp().StageOf(unit),
			"grid":       s.supervisor.Gen().GridLabel(unit),
			"surgeCount": s.supervisor.Comp().SurgeCount(unit),
			"lightOff":   s.supervisor.Ign().LightOffWindow(unit),
			"auditCount": s.supervisor.Audit().CountByUnit(unit),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"units":      out,
		"kinds":      s.supervisor.Audit().Counts(),
		"total":      s.supervisor.Audit().Total(),
		"registered": len(units),
	})
}
