package clock

func pythonWords() words {
	return words{
		sleeps: []callee{
			{site: calleeSite{pkg: "time", name: "sleep"}, label: "time.sleep call"},
			{site: calleeSite{pkg: "asyncio", name: "sleep"}, label: "asyncio.sleep call"},
		},
		timers:      pythonTimers(),
		control:     controlSignals{imports: []string{"freezegun", "time_machine", "looptime"}},
		clockFields: []string{"Callable[[],datetime]", "Callable[[],datetime.datetime]"},
		seamLabel:   "Callable[[], datetime]",
		sleep: wording{
			advice: "pace production code on an event or timer " +
				"and drive test timing with a fake clock, never a real sleep",
			hint: "replace with an awaited event (production) or a frozen clock (tests)",
		},
		seamHint: "drive test timing with a frozen clock instead of seaming time " +
			"with a Callable[[], datetime] field; richer code takes an injected Clock",
		yieldArg: "0",
	}
}

func scriptWords() words {
	return words{
		sleeps: []callee{
			{site: calleeSite{name: "sleep"}, label: "sleep call"},
			{
				site:     calleeSite{name: "setTimeout"},
				label:    "setTimeout wait in a test",
				testOnly: true,
				arg:      1,
			},
		},
		timers:         scriptTimers(),
		browserImports: []string{"puppeteer", "playwright"},
		browser: wording{
			advice: "this suite drives a real browser, so fake timers in the runner never " +
				"reach the page: control the page clock (page.clock or evaluateOnNewDocument " +
				"fake timers), never a real wait",
			hint: "install a page clock (page.clock, evaluateOnNewDocument fake timers) " +
				"or CDP Emulation.setVirtualTimePolicy instead of waiting",
		},
		control: controlSignals{calls: []controlCall{
			{name: "useFakeTimers"}, {receiver: "clock", name: "install"},
		}},
		clockFields: []string{"()=>Date"},
		seamLabel:   "() => Date",
		sleep: wording{
			advice: "pace production code on an event or timer " +
				"and drive test timing with fake timers, never a real wait",
			hint: "replace with an awaited event (production) or vi.useFakeTimers (tests)",
		},
		seamHint: "drive test timing with fake timers instead of seaming time " +
			"with a () => Date field; richer code takes an injected Clock",
		byReceiver: true,
	}
}
