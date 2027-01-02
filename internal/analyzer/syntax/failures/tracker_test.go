package failures

import (
	"fmt"
	"slices"
	"testing"
)

type trackerCase struct {
	name  string
	steps []func(track *Tracker)
	want  []EarlyUse
}

func pair(values ...string) func(track *Tracker) {
	return func(track *Tracker) {
		track.Bind(EarlyUse{Opened: 1, Error: "err", Name: "find", Count: len(values) + 1}, values)
		track.EndStatement()
	}
}

func fact(value string, kind UseKind) EarlyUse {
	return EarlyUse{
		Line: 2, Opened: 1, Value: value, Error: "err", Name: "find", Count: 2, Kind: kind,
	}
}

func member(name string, line int) func(track *Tracker) {
	return func(track *Tracker) {
		track.ReadValue(name, Use{Line: line, Kind: UseMember})
		track.EndStatement()
	}
}

func check(track *Tracker) {
	track.ReadError("err")
	track.EndStatement()
}

func joint(parts ...func(track *Tracker)) func(track *Tracker) {
	return func(track *Tracker) {
		track.Condition(func() {
			for _, part := range parts {
				part(track)
			}
		})
	}
}

func compared(track *Tracker) {
	track.ReadValue("user", Use{Line: 2, Kind: UseOther})
	track.EndStatement()
}

func write(names ...string) func(track *Tracker) {
	return func(track *Tracker) {
		for _, name := range names {
			track.Write(name)
		}
		track.EndStatement()
	}
}

func drop(name string) func(track *Tracker) {
	return func(track *Tracker) {
		track.Drop(name)
		track.EndStatement()
	}
}

func alias(from, into string) func(track *Tracker) {
	return func(track *Tracker) {
		track.ReadValue(from, Use{Line: 2, Kind: UseStored, Alias: into})
		track.Write(into)
		track.EndStatement()
	}
}

func scoped(steps ...func(track *Tracker)) func(track *Tracker) {
	return func(track *Tracker) {
		track.Open()
		for _, step := range steps {
			step(track)
		}
		track.Close()
	}
}

func orderCases() []trackerCase {
	user := pair("user")
	early := []EarlyUse{fact("user", UseMember)}
	return []trackerCase{
		{
			name:  "a use before the check is a fact",
			steps: []func(track *Tracker){user, member("user", 2), check},
			want:  early,
		},
		{
			name:  "a check before the use is silent",
			steps: []func(track *Tracker){user, check, member("user", 3)},
		},
		{
			name:  "a scope that ends with the error unread gives the fact",
			steps: []func(track *Tracker){scoped(user, member("user", 2))},
			want:  early,
		},
		{
			name:  "a pair ends with its scope",
			steps: []func(track *Tracker){scoped(user), member("user", 2), check},
		},
		{
			name:  "a pair outlives an inner scope",
			steps: []func(track *Tracker){user, scoped(member("user", 2)), check},
			want:  early,
		},
		{
			name: "a field read ahead of the error in one condition is a fact",
			steps: []func(track *Tracker){
				user, joint(member("user", 2), check),
			},
			want: early,
		},
		{
			name:  "an error read ahead of the field in one condition is silent",
			steps: []func(track *Tracker){user, joint(check, member("user", 2))},
		},
		{
			name:  "a simple test joined to the error check is silent",
			steps: []func(track *Tracker){user, joint(compared, check)},
		},
		{
			name:  "a simple use in an earlier condition still counts",
			steps: []func(track *Tracker){user, joint(compared), joint(check)},
			want:  []EarlyUse{fact("user", UseOther)},
		},
		{
			name: "the value and the error in one statement are silent",
			steps: []func(track *Tracker){user, func(track *Tracker) {
				track.ReadValue("user", Use{Line: 2, Kind: UseGiven})
				track.ReadError("err")
				track.EndStatement()
			}},
		},
		{
			name:  "a dropped value is silent",
			steps: []func(track *Tracker){user, drop("user"), member("user", 3)},
		},
		{
			name:  "a dropped error is silent",
			steps: []func(track *Tracker){user, drop("err"), member("user", 3)},
		},
		{
			name:  "a drop after an early use keeps the fact",
			steps: []func(track *Tracker){user, member("user", 2), drop("user")},
			want:  early,
		},
	}
}

func rewriteCases() []trackerCase {
	user := pair("user")
	early := []EarlyUse{fact("user", UseMember)}
	return []trackerCase{
		{
			name:  "a rewritten value is silent",
			steps: []func(track *Tracker){user, write("user"), member("user", 3)},
		},
		{
			name:  "a value rewritten after its use is a fact",
			steps: []func(track *Tracker){user, member("user", 2), write("user"), check},
			want:  early,
		},
		{
			name:  "an error rewritten after the use is a fact",
			steps: []func(track *Tracker){user, member("user", 2), write("err")},
			want:  early,
		},
		{
			name: "a use through an alias is a fact",
			steps: []func(track *Tracker){
				user,
				alias("user", "copied"),
				member("copied", 2),
				check,
			},
			want: []EarlyUse{fact("copied", UseMember)},
		},
		{
			name: "an alias read after the check is silent",
			steps: []func(track *Tracker){
				user, alias("user", "copied"), check, member("copied", 3),
			},
		},
		{
			name: "a rewritten alias leaves the pair open",
			steps: []func(track *Tracker){
				user, alias("user", "copied"), write("copied"), member("copied", 9),
				member("user", 2), check,
			},
			want: early,
		},
		{
			name: "a pair gives one fact",
			steps: []func(track *Tracker){
				user, member("user", 2), member("user", 3), check, member("user", 4), check,
			},
			want: early,
		},
		{
			name: "the position and the field of the value are kept",
			steps: []func(track *Tracker){pair("_", "user"), func(track *Tracker) {
				track.ReadValue("user", Use{
					Line: 2, Kind: UseGiven, Given: "save", Field: "value",
				})
				track.EndStatement()
			}, check},
			want: []EarlyUse{{
				Line: 2, Opened: 1, Value: "user", Error: "err", Name: "find", Position: 1,
				Count: 3, Field: "value", Kind: UseGiven, Given: "save",
			}},
		},
	}
}

func TestTracker(t *testing.T) {
	t.Parallel()

	for _, testCase := range slices.Concat(orderCases(), rewriteCases()) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			track := &Tracker{}
			for _, step := range testCase.steps {
				step(track)
			}
			if got := track.Facts(); !slices.Equal(got, testCase.want) {
				t.Errorf("facts = %s, want %s", fmt.Sprintf("%+v", got),
					fmt.Sprintf("%+v", testCase.want))
			}
		})
	}
}

func TestTracker_IsIdle(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		steps []func(track *Tracker)
		want  bool
	}{
		{name: "nothing was bound", want: true},
		{name: "a bound pair is waiting", steps: []func(track *Tracker){pair("user")}},
		{
			name:  "the error was checked",
			steps: []func(track *Tracker){pair("user"), check},
			want:  true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			track := &Tracker{}
			for _, step := range testCase.steps {
				step(track)
			}
			if got := track.IsIdle(); got != testCase.want {
				t.Errorf("IsIdle() = %t, want %t", got, testCase.want)
			}
		})
	}
}
