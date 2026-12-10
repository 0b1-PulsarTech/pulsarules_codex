package trust

import "testing"

func TestDigestOfSampleIsStable(t *testing.T) {
	t.Parallel()

	const golden = "ddee5a6ad0e7c81f5c3bfb48abce18f12ffb76d55552ed800d167c286665dcd1"
	if got := DigestOf("", sampleEntries()); string(got) != golden {
		t.Fatalf("digest = %s, want %s", got, golden)
	}
}
