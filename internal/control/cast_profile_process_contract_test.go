package control

import (
	"strings"
	"testing"
)

func TestCastChromiumProfilePowerShellUsesExactArgumentAndExecutableBoundaries(t *testing.T) {
	t.Parallel()
	script := castChromiumProfilePowerShellPrelude(
		`C:\Temp\caatv-cast-page`,
		[]string{`C:\Program Files\Google\Chrome\Application\chrome.exe`, `C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`},
		12,
	)
	for _, fragment := range []string{
		`CommandLineToArgvW`,
		`LocalFree(argumentVector)`,
		`$arguments = @([CAATVCommandLineArgv]::Parse($commandLine))`,
		`for ($index = 1; $index -lt $arguments.Length; $index++)`,
		`$profileArgumentName = '--user-data-dir'`,
		`[StringComparer]::Ordinal.Equals($argument, '--')`,
		`[StringComparer]::Ordinal.Equals($argument, $profileArgumentName)`,
		`$argument.StartsWith($profileArgumentPrefix, [StringComparison]::Ordinal)`,
		`$matchCount++`,
		`return ($matchCount -eq 1) -and [StringComparer]::OrdinalIgnoreCase.Equals($matchedValue, $needle)`,
		`Test-CAATVBrowserPath $_.ExecutablePath`,
		`[StringComparer]::OrdinalIgnoreCase.Equals`,
		`Get-CimInstance Win32_Process -ErrorAction Stop`,
		`exit 12`,
	} {
		if !strings.Contains(script, fragment) {
			t.Errorf("exact profile predicate missing %q", fragment)
		}
	}
	for _, unsafeFragment := range []string{
		`-like ('*' + $needle + '*')`,
		`CommandLine -like`,
		`$profilePattern`,
		`[Regex]::IsMatch($commandLine`,
		`[string]$arguments[$index + 1], $needle`,
		`$argument.StartsWith($profileArgumentPrefix, [StringComparison]::OrdinalIgnoreCase)`,
	} {
		if strings.Contains(script, unsafeFragment) {
			t.Errorf("profile predicate retains substring match %q", unsafeFragment)
		}
	}
}

func TestCastChromiumProfilePowerShellParsesArgvBeforeMatching(t *testing.T) {
	t.Parallel()
	profile := `C:\Users\First Last\AppData\Local\Temp\caatv-cast-page`
	script := castChromiumProfilePowerShellPrelude(
		profile,
		[]string{`C:\Program Files\Google\Chrome\Application\chrome.exe`},
		12,
	)
	parseAt := strings.Index(script, `[CAATVCommandLineArgv]::Parse($commandLine)`)
	loopAt := strings.Index(script, `for ($index = 1; $index -lt $arguments.Length; $index++)`)
	matchAt := strings.Index(script, `$argument.StartsWith($profileArgumentPrefix`)
	if parseAt < 0 || loopAt <= parseAt || matchAt <= loopAt {
		t.Fatalf("profile predicate does not parse argv before matching: parse=%d loop=%d match=%d", parseAt, loopAt, matchAt)
	}
	for _, forbidden := range []string{
		`Regex]::IsMatch`,
		`(?:^|\s)`,
		`(?=\s|$)`,
	} {
		if strings.Contains(script, forbidden) {
			t.Errorf("raw command-line regex can still authorize a fake flag: %q", forbidden)
		}
	}
}

func TestCastChromiumProfileCloseUsesHandleBoundIdentityBeforeKill(t *testing.T) {
	t.Parallel()
	script := castChromiumProfileClosePowerShell(
		`C:\Temp\caatv-cast-receiver`,
		[]string{`C:\Program Files\Google\Chrome\Application\chrome.exe`},
	)
	for _, fragment := range []string{
		`$handle = $p.Handle`,
		`$p.StartTime.ToUniversalTime().ToFileTimeUtc()`,
		`$p.MainModule.FileName`,
		`$actualCreated -ne $expectedCreated`,
		`$p.Kill()`,
		`$p.WaitForExit(2000)`,
		`CAATV process identity changed`,
	} {
		if !strings.Contains(script, fragment) {
			t.Errorf("handle-bound cleanup missing %q", fragment)
		}
	}
	if strings.Contains(script, "Stop-Process") {
		t.Fatal("cleanup must not kill a numeric PID from an earlier CIM snapshot")
	}
}
