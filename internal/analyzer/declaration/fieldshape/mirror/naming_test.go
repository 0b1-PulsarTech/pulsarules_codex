package mirror

import "testing"

func TestNaming(t *testing.T) {
	t.Parallel()

	suffixes := []string{"Config", "Input"}
	testCases := []struct {
		name        string
		left, right string
		stem        bool
		oneSided    bool
	}{
		{"name plus suffix", "Enricher", "EnricherConfig", true, true},
		{"use case dependencies", "UseCase", "Deps", true, false},
		{"unrelated one suffix", "Booking", "ScheduleInput", false, true},
		{"both suffixed", "BookingInput", "ScheduleInput", false, false},
		{"a bare suffix is not a suffix", "Input", "Booking", false, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			stem := isStem(testCase.left, testCase.right, suffixes)
			sided := endsWithRole(testCase.left, suffixes) != endsWithRole(testCase.right, suffixes)
			if stem != testCase.stem || sided != testCase.oneSided {
				t.Fatalf(
					"stem %v oneSided %v, want %v %v",
					stem,
					sided,
					testCase.stem,
					testCase.oneSided,
				)
			}
		})
	}
}
