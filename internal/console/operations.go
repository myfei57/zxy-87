package console

import (
	"net/http"

	"gasturbine/internal/comp"
)

func (s *Server) fuelOpen(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Fuel().Open(req.Unit); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	_ = s.supervisor.Notify("fuel", req.Unit, "fuel valve opened")
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "valve": "open"})
}

func (s *Server) fuelClose(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Fuel().Close(req.Unit); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	_ = s.supervisor.Notify("fuel", req.Unit, "fuel valve closed")
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "valve": "closed"})
}

func (s *Server) fuelRetry(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Fuel().RetryOpen(req.Unit); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	_ = s.supervisor.Notify("fuel", req.Unit, "fuel retry opened")
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "retry": s.supervisor.Fuel().RetryCount(req.Unit)})
}

func (s *Server) fuelArbitrate(w http.ResponseWriter, r *http.Request) {
	var req arbiterRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	demand := s.supervisor.Fuel().Arbitrate(req.Unit, req.Governor, req.Protection)
	writeJSON(w, http.StatusOK, demand)
}

func (s *Server) fuelValve(w http.ResponseWriter, r *http.Request) {
	var req valveRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Fuel().SetValvePosition(req.Unit, req.Position); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "position": s.supervisor.Fuel().ValvePosition(req.Unit)})
}

func (s *Server) fuelSetpoint(w http.ResponseWriter, r *http.Request) {
	var req setpointRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Fuel().ApplySetpoint(req.Unit, "governor", req.Value); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "setpoint": s.supervisor.Fuel().CurrentSetpoint(req.Unit)})
}

func (s *Server) fuelLatch(w http.ResponseWriter, r *http.Request) {
	var req latchRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Fuel().Latch(req.Unit, req.Reason); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "latched": true})
}

func (s *Server) fuelUnlatch(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Fuel().Unlatch(req.Unit); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "latched": false})
}

func (s *Server) sealEstablish(w http.ResponseWriter, r *http.Request) {
	var req pressureRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Seal().Establish(req.Unit, req.Pressure); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	_ = s.supervisor.Notify("seal", req.Unit, "seal gas established")
	writeJSON(w, http.StatusOK, s.supervisor.Seal().Status(req.Unit))
}

func (s *Server) sealRelieve(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Seal().Relieve(req.Unit); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	_ = s.supervisor.Notify("seal", req.Unit, "seal gas relieved")
	writeJSON(w, http.StatusOK, s.supervisor.Seal().Status(req.Unit))
}

func (s *Server) lubeEstablish(w http.ResponseWriter, r *http.Request) {
	var req pressureRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Lube().Establish(req.Unit, req.Pressure); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	_ = s.supervisor.Notify("lube", req.Unit, "lube pressure established")
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "pressure": s.supervisor.Lube().Pressure(req.Unit)})
}

func (s *Server) lubeTank(w http.ResponseWriter, r *http.Request) {
	var req tankRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Lube().SetTankLevel(req.Unit, req.Level); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "tank": s.supervisor.Lube().TankLevel(req.Unit)})
}

func (s *Server) lubePrelube(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Lube().PreLube(req.Unit); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "state": "prelube"})
}

func (s *Server) lubeOilTemp(w http.ResponseWriter, r *http.Request) {
	var req sampleRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Lube().SetOilTemp(req.Unit, req.Temp); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "oiltemp": s.supervisor.Lube().OilTemp(req.Unit)})
}

func (s *Server) lubeStop(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Lube().Stop(req.Unit); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	_ = s.supervisor.Notify("lube", req.Unit, "lube stopped")
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "state": "stopped"})
}

func (s *Server) ignCrank(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Ign().Crank(req.Unit); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	_ = s.supervisor.Notify("ign", req.Unit, "cranking started")
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "crank": "active"})
}

func (s *Server) ignFire(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Ign().Fire(req.Unit); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	_ = s.supervisor.Notify("ign", req.Unit, "igniter fired")
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "fired": true})
}

func (s *Server) ignSpark(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Ign().SparkTest(req.Unit); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "spark": "ok"})
}

func (s *Server) ignFlame(w http.ResponseWriter, r *http.Request) {
	var req flameRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Ign().ReportFlame(req.Unit, req.Detected); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "flame": s.supervisor.Ign().Flame(req.Unit)})
}

func (s *Server) ignWindow(w http.ResponseWriter, r *http.Request) {
	var req windowRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Ign().SetLightOffWindow(req.Unit, req.Seconds); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "seconds": s.supervisor.Ign().LightOffWindow(req.Unit)})
}

func (s *Server) ignFail(w http.ResponseWriter, r *http.Request) {
	var req latchRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Ign().FailLatch(req.Unit, req.Reason); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	_ = s.supervisor.Notify("ign", req.Unit, "ignition failed and latched")
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "latched": true})
}

func (s *Server) ignReset(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Ign().ResetLatch(req.Unit); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "latched": s.supervisor.Ign().Latched(req.Unit)})
}

func (s *Server) bleedValve(w http.ResponseWriter, r *http.Request) {
	var req valveRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Bleed().SetValve(req.Unit, req.Position); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	_ = s.supervisor.Notify("bleed", req.Unit, "bleed valve adjusted")
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "position": req.Position})
}

func (s *Server) bleedOpen(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Bleed().Open(req.Unit); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	_ = s.supervisor.Notify("bleed", req.Unit, "bleed valve opened")
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "valve": "open", "position": 100})
}

func (s *Server) bleedClose(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Bleed().Close(req.Unit); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	_ = s.supervisor.Notify("bleed", req.Unit, "bleed valve closed")
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "valve": "closed"})
}

func (s *Server) combSample(w http.ResponseWriter, r *http.Request) {
	var req sampleRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Comb().Sample(req.Unit, req.Temp); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	eval := s.supervisor.Comb().Eval(req.Unit, req.Temp)
	_ = s.supervisor.Notify("comb", req.Unit, "exhaust temperature sampled")
	writeJSON(w, http.StatusOK, eval)
}

func (s *Server) combProtect(w http.ResponseWriter, r *http.Request) {
	var req sampleRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Comb().TempProtect(req.Unit, req.Temp); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "setpoint": s.supervisor.Fuel().CurrentSetpoint(req.Unit)})
}

func (s *Server) combAvg(w http.ResponseWriter, r *http.Request) {
	var req sampleRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Comb().SetAvgExhaust(req.Unit, req.Temp); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "avg": s.supervisor.Comb().AvgExhaust(req.Unit)})
}

func (s *Server) combSensors(w http.ResponseWriter, r *http.Request) {
	var req countRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Comb().SetSensorCount(req.Unit, req.Count); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "sensors": s.supervisor.Comb().SensorCount(req.Unit)})
}

func (s *Server) combReset(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Comb().ClearAlarm(req.Unit); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	_ = s.supervisor.Notify("comb", req.Unit, "exhaust alarm cleared")
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "alarm": false})
}

func (s *Server) combReload(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Comb().Reload(req.Unit); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "reloadable": s.supervisor.Comb().Reloadable(req.Unit)})
}

func (s *Server) compPersist(w http.ResponseWriter, r *http.Request) {
	var req persistRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Comp().Persist(req.Unit, comp.State{Unit: req.Unit, Stage: req.Stage, Load: req.Load, RotorRPM: req.RotorRPM}); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	_ = s.supervisor.Notify("comp", req.Unit, "compressor state persisted")
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "durable": s.supervisor.Comp().Durable(req.Unit)})
}

func (s *Server) compRecalibrate(w http.ResponseWriter, r *http.Request) {
	var req recalibrateRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Comp().Recalibrate(req.Unit, req.Points); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	_ = s.supervisor.Notify("comp", req.Unit, "efficiency curve recalibrated")
	writeJSON(w, http.StatusOK, s.supervisor.Comp().Curve(req.Unit))
}

func (s *Server) compBaseline(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Comp().SetBaseline(req.Unit, comp.DefaultCurve(req.Unit)); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.supervisor.Comp().Baseline(req.Unit))
}

func (s *Server) compAdvance(w http.ResponseWriter, r *http.Request) {
	var req stageRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Comp().Advance(req.Unit, req.Stage); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "stage": s.supervisor.Comp().StageOf(req.Unit)})
}

func (s *Server) compMaxLoad(w http.ResponseWriter, r *http.Request) {
	var req loadRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Comp().SetMaxLoad(req.Unit, req.Load); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "maxLoad": s.supervisor.Comp().MaxLoad(req.Unit)})
}

func (s *Server) compSurge(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Comp().RecordSurge(req.Unit); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	_ = s.supervisor.Notify("comp", req.Unit, "surge event recorded")
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "surgeCount": s.supervisor.Comp().SurgeCount(req.Unit)})
}

func (s *Server) genSpeed(w http.ResponseWriter, r *http.Request) {
	var req rpmRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Gen().SetSpeed(req.Unit, req.RPM); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "rpm": req.RPM})
}

func (s *Server) genLoad(w http.ResponseWriter, r *http.Request) {
	var req loadRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Gen().SetLoad(req.Unit, req.Load); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "load": req.Load})
}

func (s *Server) genCoast(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Gen().CoastDown(req.Unit); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	_ = s.supervisor.Notify("gen", req.Unit, "rotor coasting down")
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "coasting": true})
}

func (s *Server) genSync(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Gen().SyncGrid(req.Unit); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	_ = s.supervisor.Notify("gen", req.Unit, "breaker closed to grid")
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "grid": "connected"})
}

func (s *Server) genTrip(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Gen().TripBreaker(req.Unit); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	_ = s.supervisor.Notify("gen", req.Unit, "breaker tripped")
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "grid": "tripped"})
}

func (s *Server) genGrid(w http.ResponseWriter, r *http.Request) {
	var req labelRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Gen().SetGridLabel(req.Unit, req.Label); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "grid": s.supervisor.Gen().GridLabel(req.Unit)})
}

func (s *Server) genVoltage(w http.ResponseWriter, r *http.Request) {
	var req voltageRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Gen().SetGridVoltage(req.Unit, req.Volts); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "volts": s.supervisor.Gen().GridVoltage(req.Unit)})
}

func (s *Server) unitRegister(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.Register(req.Unit); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": req.Unit, "registered": true})
}

func (s *Server) unitStart(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.RequireRegistered(req.Unit); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if err := s.supervisor.StartUnit(req.Unit); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.supervisor.UnitState(req.Unit))
}

func (s *Server) unitStop(w http.ResponseWriter, r *http.Request) {
	var req unitRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.supervisor.RequireRegistered(req.Unit); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if err := s.supervisor.StopUnit(req.Unit); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.supervisor.UnitState(req.Unit))
}
