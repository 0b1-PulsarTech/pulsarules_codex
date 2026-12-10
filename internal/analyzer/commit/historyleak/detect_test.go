package historyleak

import "testing"

func TestHasHomePath(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want bool
	}{
		{"linux home", "cd /home/jdoe/work", true},
		{"var home", "cd /var/home/jdoe/work", true},
		{"mac home", `path "/Users/jdoe/src"`, true},
		{"windows home", `C:\Users\jdoe\src`, true},
		{"windows home lowercase drive", `d:\users\jdoe\src`, true},
		{"windows escaped in json", `"C:\\Users\\jdoe\\src"`, true},
		{"home without a trailing slash", "cd /home/jdoe", true},
		{"generic user", "/home/user/work", false},
		{"generic username", "/Users/username/work", false},
		{"generic user in any case", "/home/User/work", false},
		{"fixture names", "/home/alice/x /home/bob/y /home/tester/z", false},
		{"windows generic", `C:\Users\Public\Documents`, false},
		{"shared mac", "/Users/Shared/x", false},
		{"ci runner", "/home/runner/work/repo", false},
		{"home variable", "$HOME/work and ~/work", false},
		{"shell variable user", "/home/$USER/work", false},
		{"angle placeholder", "/home/<user>/work", false},
		{"brace placeholder", "/Users/{name}/work", false},
		{"empty segment", "/home/ is a dir", false},
		{"url path", "https://example.test/home/dashboard/", false},
		{"module path", "example.test/acme/home/jdoe", false},
		{"no marker", "plain text", false},
		{"second path leaks", "/home/user/a then /home/jdoe/b", true},
		{"placeholder then parent step", "/home/user/../jdoe", true},
		{"placeholder then dot step", "/home/user/./x", false},
		{"parent step out of home", "/home/../etc", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := hasHomePath(testCase.text); got != testCase.want {
				t.Fatalf("hasHomePath(%q) = %v, want %v", testCase.text, got, testCase.want)
			}
		})
	}
}

func TestHasIPv4(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want bool
	}{
		{"private address", "host 10.1.2.3 up", true},
		{"public address", "dial 8.8.4.4:53", true},
		{"cidr", "route 172.16.0.0/12", true},
		{"loopback", "127.0.0.1", false},
		{"loopback range", "127.8.9.10", false},
		{"unspecified", "bind 0.0.0.0", false},
		{"doc range one", "192.0.2.17", false},
		{"doc range two", "198.51.100.200", false},
		{"doc range three", "203.0.113.5", false},
		{"just outside doc range", "203.0.114.5", true},
		{"netmask", "255.255.255.0", false},
		{"octet out of range", "300.1.2.3", false},
		{"leading zero octet", "01.2.3.4", false},
		{"three groups", "1.2.3", false},
		{"five groups", "1.3.6.1.4.1", false},
		{"version suffix", "v1.2.3.4", false},
		{"embedded in a word", "abc10.1.2.3", false},
		{"dotted prefix", "x.10.1.2.3", false},
		{"two addresses second leaks", "127.0.0.1 and 10.9.8.7", true},
		{"no digits", "plain text", false},
		{"assembly version", `[assembly: AssemblyVersion("1.0.0.0")]`, false},
		{"version key", `Version = "2.1.0.4"`, false},
		{"release word", "release 1.2.3.4", false},
		{"oid context", `oid: "9.5.4.3"`, false},
		{"x500 oid", `CN = "2.5.4.3"`, false},
		{"x500 san oid", `"2.5.29.17"`, false},
		{"public resolver", "dns 1.1.1.1", true},
		{"bare quoted still flagged", `"2.1.0.4"`, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := hasIPv4(testCase.text); got != testCase.want {
				t.Fatalf("hasIPv4(%q) = %v, want %v", testCase.text, got, testCase.want)
			}
		})
	}
}
