package loopexit

func processLifetimeMarkerCases() []checkFileTestCase {
	cases := processLifetimeMarkerSuppressCases()
	return append(cases, processLifetimeMarkerBoundaryCases()...)
}

func processLifetimeMarkerSuppressCases() []checkFileTestCase {
	return []checkFileTestCase{
		{
			name: "marker with a reason on the same line suppresses the finding",
			source: "package foo\n" +
				"import \"time\"\n" +
				"func run(ticker *time.Ticker) {\n" +
				"\tfor { //pulsarules:process-lifetime lives with the process\n" +
				"\t\t<-ticker.C\n" +
				"\t}\n" +
				"}\n",
			expect: 0,
		},
		{
			name: "marker with a reason on the line above suppresses the finding",
			source: "package foo\n" +
				"import \"time\"\n" +
				"func run(ticker *time.Ticker) {\n" +
				"\t//pulsarules:process-lifetime lives with the process\n" +
				"\tfor {\n" +
				"\t\t<-ticker.C\n" +
				"\t}\n" +
				"}\n",
			expect: 0,
		},
		{
			name: "marker with no reason on the line above reports the reason finding instead",
			source: "package foo\n" +
				"import \"time\"\n" +
				"func run(ticker *time.Ticker) {\n" +
				"\t//pulsarules:process-lifetime\n" +
				"\tfor {\n" +
				"\t\t<-ticker.C\n" +
				"\t}\n" +
				"}\n",
			expect:     1,
			wantSubstr: "has no stated reason",
			wantLine:   5,
		},
		{
			name: "marker with no reason on the same line reports the reason finding instead",
			source: "package foo\n" +
				"import \"time\"\n" +
				"func run(ticker *time.Ticker) {\n" +
				"\tfor { //pulsarules:process-lifetime\n" +
				"\t\t<-ticker.C\n" +
				"\t}\n" +
				"}\n",
			expect:     1,
			wantSubstr: "has no stated reason",
			wantLine:   4,
		},
	}
}

func processLifetimeMarkerBoundaryCases() []checkFileTestCase {
	return []checkFileTestCase{
		{
			name: "a marker with no word boundary is not a marker at all",
			source: "package foo\n" +
				"import \"time\"\n" +
				"func run(ticker *time.Ticker) {\n" +
				"\tfor { //pulsarules:process-lifetimeX\n" +
				"\t\t<-ticker.C\n" +
				"\t}\n" +
				"}\n",
			expect:     1,
			wantSubstr: "ticker-paced loop has no",
			wantLine:   4,
		},
		{
			name: "a hyphen-suffixed near-marker is not a marker at all",
			source: "package foo\n" +
				"import \"time\"\n" +
				"func run(ticker *time.Ticker) {\n" +
				"\tfor { //pulsarules:process-lifetime-forever\n" +
				"\t\t<-ticker.C\n" +
				"\t}\n" +
				"}\n",
			expect:     1,
			wantSubstr: "ticker-paced loop has no",
			wantLine:   4,
		},
		{
			name: "a marker trailing an unrelated preceding statement does not suppress the loop",
			source: "package foo\n" +
				"import \"time\"\n" +
				"func run(ticker *time.Ticker) {\n" +
				"\tmark() //pulsarules:process-lifetime unrelated note\n" +
				"\tfor {\n" +
				"\t\t<-ticker.C\n" +
				"\t}\n" +
				"}\n" +
				"func mark() {}\n",
			expect:     1,
			wantSubstr: "ticker-paced loop has no",
			wantLine:   5,
		},
	}
}
