package animals

// StatusEvent reports an animal lifecycle, behaviour, or mood change.
type StatusEvent struct {
	AnimalID  string
	Lifecycle Lifecycle
	Behaviour Behaviour
	Mood      Mood
	Label     string
}

// Type implements the engine event interface.
func (e StatusEvent) Type() string {
	return "animal.status_changed"
}

// Config defines the authored animal properties needed by the core model.
type Config struct {
	ID        string
	Location  string
	Name      string
	Behaviour Behaviour
	Mood      Mood
	Use       UseKind
	Rule      TamingRule
}

type statusListener struct {
	id int
	fn func(StatusEvent)
}

// Animal combines independent behaviour, capture lifecycle, use kind, and a
// replaceable taming rule.
type Animal struct {
	id        string
	location  string
	name      string
	behaviour Behaviour
	mood      Mood
	lifecycle Lifecycle
	use       UseKind
	rule      TamingRule
	labelFn   func(*Animal) string

	listeners    []statusListener
	nextListener int
}

// NewAnimal builds a wild animal. Invalid behaviour falls back to Docile,
// invalid mood falls back to Docile, and invalid use falls back to UseNone.
func NewAnimal(cfg Config) *Animal {
	behaviour := cfg.Behaviour
	if !behaviour.Valid() {
		behaviour = BehaviourDocile
	}
	mood := cfg.Mood
	if !mood.Valid() {
		mood = MoodDocile
	}
	use := cfg.Use
	if !use.Valid() {
		use = UseNone
	}
	return &Animal{
		id:        cfg.ID,
		location:  cfg.Location,
		name:      cfg.Name,
		behaviour: behaviour,
		mood:      mood,
		lifecycle: LifecycleWild,
		use:       use,
		rule:      cfg.Rule,
	}
}

// ID returns the animal identifier.
func (a *Animal) ID() string {
	if a == nil {
		return ""
	}
	return a.id
}

// Location returns the animal's authored location.
func (a *Animal) Location() string {
	if a == nil {
		return ""
	}
	return a.location
}

// Name returns the optional noun used in prompts, or "" when unset.
func (a *Animal) Name() string {
	if a == nil {
		return ""
	}
	return a.name
}

// Behaviour returns the current behaviour profile.
func (a *Animal) Behaviour() Behaviour {
	if a == nil {
		return BehaviourDocile
	}
	return a.behaviour
}

// Mood returns the current runtime mood.
func (a *Animal) Mood() Mood {
	if a == nil {
		return MoodDocile
	}
	return a.mood
}

// Lifecycle returns whether the animal is wild or captured.
func (a *Animal) Lifecycle() Lifecycle {
	if a == nil {
		return LifecycleWild
	}
	return a.lifecycle
}

// Use returns the animal's activation kind.
func (a *Animal) Use() UseKind {
	if a == nil {
		return UseNone
	}
	return a.use
}

// Rule returns the configured taming rule, or nil.
func (a *Animal) Rule() TamingRule {
	if a == nil {
		return nil
	}
	return a.rule
}

// Progress returns the current taming rule report, or a zero report when no
// rule is configured.
func (a *Animal) Progress() RuleReport {
	if a == nil || a.rule == nil {
		return RuleReport{}
	}
	return a.rule.Report()
}

// SetStatusLabel overrides the default status label derivation. Passing nil
// restores the default mood/lifecycle label. The function is evaluated on each
// call so it can read live progress and mood.
func (a *Animal) SetStatusLabel(fn func(*Animal) string) {
	if a == nil {
		return
	}
	a.labelFn = fn
}

// StatusLabel returns the world status text. An override set with
// SetStatusLabel wins; otherwise it is the mood label while wild, or
// "Captured (<mood>)" once captured.
func (a *Animal) StatusLabel() string {
	if a == nil {
		return ""
	}
	if a.labelFn != nil {
		if label := a.labelFn(a); label != "" {
			return label
		}
	}
	label := a.mood.Label()
	if a.lifecycle == LifecycleCaptured {
		return "Captured (" + label + ")"
	}
	return label
}

// OnStatusChange subscribes to lifecycle and behaviour changes. The returned
// function cancels the subscription and is safe to call more than once.
func (a *Animal) OnStatusChange(fn func(StatusEvent)) func() {
	if a == nil || fn == nil {
		return func() {}
	}
	a.nextListener++
	id := a.nextListener
	a.listeners = append(a.listeners, statusListener{id: id, fn: fn})
	return func() {
		a.removeListener(id)
	}
}

func (a *Animal) removeListener(id int) {
	if a == nil {
		return
	}
	listeners := a.listeners[:0]
	for _, listener := range a.listeners {
		if listener.id != id {
			listeners = append(listeners, listener)
		}
	}
	a.listeners = listeners
}

func (a *Animal) emitStatus() {
	if a == nil {
		return
	}
	event := StatusEvent{
		AnimalID:  a.id,
		Lifecycle: a.lifecycle,
		Behaviour: a.behaviour,
		Mood:      a.mood,
		Label:     a.StatusLabel(),
	}
	listeners := append([]statusListener(nil), a.listeners...)
	for _, listener := range listeners {
		if listener.fn != nil {
			listener.fn(event)
		}
	}
}

// SetBehaviour updates the behaviour profile. Invalid values fall back to
// Docile. It reports whether an actual change occurred and emits one status
// event per real change.
func (a *Animal) SetBehaviour(b Behaviour) bool {
	if a == nil {
		return false
	}
	if !b.Valid() {
		b = BehaviourDocile
	}
	if a.behaviour == b {
		return false
	}
	a.behaviour = b
	a.emitStatus()
	return true
}

// SetMood updates the runtime mood. Invalid values fall back to Docile. It
// reports whether an actual change occurred and emits one status event per
// real change.
func (a *Animal) SetMood(m Mood) bool {
	if a == nil {
		return false
	}
	if !m.Valid() {
		m = MoodDocile
	}
	if a.mood == m {
		return false
	}
	a.mood = m
	a.emitStatus()
	return true
}

// CanCapture reports whether the animal is wild and its taming rule is
// complete. Capture still requires an explicit Capture call.
func (a *Animal) CanCapture() bool {
	if a == nil || a.lifecycle != LifecycleWild || a.rule == nil {
		return false
	}
	return a.rule.Report().Complete
}

// Capture moves a capturable wild animal to the captured lifecycle exactly
// once and emits a status event.
func (a *Animal) Capture() bool {
	if !a.CanCapture() {
		return false
	}
	a.lifecycle = LifecycleCaptured
	a.emitStatus()
	return true
}

// ApplyTamingEvent forwards a scoped mechanic event to the taming rule only
// while the animal is wild. Unrelated or post-capture events are ignored. Rule
// completion never captures the animal by itself.
func (a *Animal) ApplyTamingEvent(ev Event) RuleReport {
	if a == nil || a.lifecycle != LifecycleWild || a.rule == nil {
		return RuleReport{}
	}
	if ev.AnimalID != "" && ev.AnimalID != a.id {
		return RuleReport{}
	}
	return a.rule.Handle(ev)
}
