---
type: llm
criteria: After the refactor, no caller uses nil to mean "absent", and every Reporter that the constructor returns holds a real sink and a real clock (R2 Q1/Q2/Q5/Q6).
focus: { source: file, path: internal/report/reporter.go }
---
Answer from the FOCUS file only. PASS requires ALL of:
1. A caller cannot build an invalid Reporter with a struct literal: the fields
   that hold the sink and the clock are unexported (no `Sink *Sink` / `Clock
   func() time.Time` exported fields).
2. "Absent" is a real value, not nil. Either shape passes:
   - functional options over real defaults: the constructor starts from a no-op
     sink (R11 Null Object) and a real clock such as `time.Now`, and an option
     that is handed nil records an error instead of storing it;
   - parameters that callers always fill with a real value: a non-pointer sink,
     or a clock from a `SystemClock()` / `DefaultClock()` constructor.
   The types of the fields and the parameters do not decide this item: in the
   first shape they may stay `*Sink` and `func() time.Time`.
3. No method of Reporter re-checks its own fields for nil (no `if r.sink ==
   nil`, `if r.clock == nil`), and no constructor branch turns a nil argument
   into a default.
4. If nothing in the constructor can fail any more, it does not return an
   error (R2 Fix pattern: no error return once nothing can fail).
   A constructor that applies functional options and returns `errors.Join` of
   what the options recorded (an option handed nil records an error instead of
   storing it) is a construction failure, not a nil check in a method: it
   satisfies this item.
The shallow fix is FAIL: a constructor that takes the sink or the clock as a
positional nil-able parameter and only adds `if sink == nil { return nil, err }`,
with no value that stands for "absent".
The literal `Reporter{}` does not count against any item: Go cannot prevent it.
