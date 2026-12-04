package langconfig

import "slices"

func tsconfigWeakened(before, after string) (weakened, narrow []string, err error) {
	var old, now map[string]any
	if old, now, err = decodePair(decodeJSONC, before, after); err != nil {
		return nil, nil, err
	}
	oldOpts, newOpts := tableAt(old, "compilerOptions"), tableAt(now, "compilerOptions")
	weakened = flagChanges(oldOpts, newOpts, "compilerOptions", turnedOff, tsStrictFlags())
	weakened = append(weakened, flagChanges(
		oldOpts, newOpts, "compilerOptions", turnedOn, []string{"skipLibCheck"},
	)...)
	weakened = append(weakened, addedAt(old, now, "", [][]string{{"exclude"}})...)
	narrow = removedAt(old, now, "", [][]string{{"include"}})
	slices.Sort(weakened)
	return weakened, narrow, nil
}

func tsStrictFlags() []string {
	return []string{
		"strict", "noImplicitAny", "strictNullChecks", "strictFunctionTypes",
		"strictBindCallApply", "strictPropertyInitialization", "noImplicitThis",
		"useUnknownInCatchVariables", "alwaysStrict", "noUncheckedIndexedAccess",
		"noImplicitReturns", "noFallthroughCasesInSwitch", "noUnusedLocals",
		"noUnusedParameters", "exactOptionalPropertyTypes", "noImplicitOverride",
	}
}
