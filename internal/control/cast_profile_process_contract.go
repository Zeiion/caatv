package control

import (
	"fmt"
	"strings"
)

// castChromiumProfilePowerShellPrelude defines the exact process predicate used
// by Windows cast presentation and cleanup. CommandLineToArgvW splits the native
// command line first, so a flag-looking substring inside a URL or another quoted
// argument cannot inherit authority. ExecutablePath must also equal one of
// CAATV's discovered browser binaries.
func castChromiumProfilePowerShellPrelude(profileDir string, browserPaths []string, queryExitCode int) string {
	literals := make([]string, 0, len(browserPaths))
	for _, browserPath := range browserPaths {
		browserPath = strings.TrimSpace(browserPath)
		if browserPath == "" {
			continue
		}
		literals = append(literals, "'"+escapePowerShellSingleQuoted(browserPath)+"'")
	}
	return fmt.Sprintf(`if (-not ('CAATVCommandLineArgv' -as [type])) { Add-Type @'
using System;
using System.ComponentModel;
using System.Runtime.InteropServices;
public static class CAATVCommandLineArgv {
  [DllImport("shell32.dll", SetLastError = true)]
  private static extern IntPtr CommandLineToArgvW([MarshalAs(UnmanagedType.LPWStr)] string commandLine, out int argumentCount);
  [DllImport("kernel32.dll")]
  private static extern IntPtr LocalFree(IntPtr memory);
  public static string[] Parse(string commandLine) {
    if (String.IsNullOrWhiteSpace(commandLine)) return new string[0];
    int argumentCount;
    IntPtr argumentVector = CommandLineToArgvW(commandLine, out argumentCount);
    if (argumentVector == IntPtr.Zero) throw new Win32Exception(Marshal.GetLastWin32Error());
    try {
      string[] arguments = new string[argumentCount];
      for (int index = 0; index < argumentCount; index++) {
        IntPtr argument = Marshal.ReadIntPtr(argumentVector, index * IntPtr.Size);
        arguments[index] = Marshal.PtrToStringUni(argument) ?? String.Empty;
      }
      return arguments;
    } finally {
      LocalFree(argumentVector);
    }
  }
}
'@ }; $needle = '%s'; $expectedBrowsers = @(%s); $profileArgumentPrefix = '--user-data-dir='; $profileArgumentName = '--user-data-dir'; function Test-CAATVProfileCommandLine([string]$commandLine) { if ([string]::IsNullOrWhiteSpace($commandLine)) { return $false }; try { $arguments = @([CAATVCommandLineArgv]::Parse($commandLine)) } catch { return $false }; $matchCount = 0; $matchedValue = ''; for ($index = 1; $index -lt $arguments.Length; $index++) { $argument = [string]$arguments[$index]; if ([StringComparer]::Ordinal.Equals($argument, '--')) { break }; if ([StringComparer]::Ordinal.Equals($argument, $profileArgumentName)) { $matchCount++; $matchedValue = ''; continue }; if ($argument.StartsWith($profileArgumentPrefix, [StringComparison]::Ordinal)) { $matchCount++; $matchedValue = $argument.Substring($profileArgumentPrefix.Length) } }; return ($matchCount -eq 1) -and [StringComparer]::OrdinalIgnoreCase.Equals($matchedValue, $needle) }; function Test-CAATVBrowserPath([string]$path) { if ([string]::IsNullOrWhiteSpace($path)) { return $false }; foreach ($expected in $expectedBrowsers) { if ([StringComparer]::OrdinalIgnoreCase.Equals([IO.Path]::GetFullPath($path), [IO.Path]::GetFullPath($expected))) { return $true } }; return $false }; function Get-CAATVProfileProcesses { try { return @(Get-CimInstance Win32_Process -ErrorAction Stop | Where-Object { $_.Name -match '^(chrome|msedge|brave|chromium)\.exe$' -and (Test-CAATVBrowserPath $_.ExecutablePath) -and (Test-CAATVProfileCommandLine $_.CommandLine) }) } catch { Write-Error ('CAATV process query failed: ' + $_.Exception.Message); exit %d } }`, escapePowerShellSingleQuoted(strings.TrimSpace(profileDir)), strings.Join(literals, ","), queryExitCode)
}

// castChromiumProfileClosePowerShell closes and, if necessary, terminates only
// freshly revalidated process objects. Accessing Handle before Kill binds the
// operation to that process instance, while creation time and image path prevent
// a reused PID from inheriting an earlier snapshot's authority.
func castChromiumProfileClosePowerShell(profileDir string, browserPaths []string) string {
	return castChromiumProfilePowerShellPrelude(profileDir, browserPaths, 4) + `; function Get-CAATVCreationFileTime($snapshot) { try { return ([DateTime]$snapshot.CreationDate).ToUniversalTime().ToFileTimeUtc() } catch { return [int64]0 } }; function Open-CAATVVerifiedProcess($snapshot) { $p = $null; try { $p = [Diagnostics.Process]::GetProcessById([int]$snapshot.ProcessId) } catch [ArgumentException] { return $null }; try { $handle = $p.Handle; $expectedCreated = Get-CAATVCreationFileTime $snapshot; $actualCreated = $p.StartTime.ToUniversalTime().ToFileTimeUtc(); $actualPath = $p.MainModule.FileName; if ($handle -eq [IntPtr]::Zero -or $expectedCreated -le 0 -or $actualCreated -ne $expectedCreated -or -not [StringComparer]::OrdinalIgnoreCase.Equals([IO.Path]::GetFullPath($actualPath), [IO.Path]::GetFullPath([string]$snapshot.ExecutablePath))) { throw 'CAATV process identity changed' }; return $p } catch { if ($p) { $p.Dispose() }; throw } }; $matches = @(Get-CAATVProfileProcesses); foreach ($snapshot in $matches) { $p = $null; try { $p = Open-CAATVVerifiedProcess $snapshot; if ($p -and -not $p.HasExited -and $p.MainWindowHandle -ne 0) { $null = $p.CloseMainWindow() } } catch { Write-Error ('CAATV close identity check failed: ' + $_.Exception.Message); exit 5 } finally { if ($p) { $p.Dispose() } } }; if ($matches.Count -gt 0) { Start-Sleep -Milliseconds 350; foreach ($snapshot in @(Get-CAATVProfileProcesses)) { $p = $null; try { $p = Open-CAATVVerifiedProcess $snapshot; if ($p -and -not $p.HasExited) { $handle = $p.Handle; $p.Kill(); if (-not $p.WaitForExit(2000)) { throw 'CAATV process did not exit' } } } catch { Write-Error ('CAATV kill identity check failed: ' + $_.Exception.Message); exit 5 } finally { if ($p) { $p.Dispose() } } }; Start-Sleep -Milliseconds 180 }; $remaining = @(Get-CAATVProfileProcesses); if ($remaining.Count -gt 0) { exit 2 }; exit 0`
}

func escapePowerShellSingleQuoted(value string) string {
	return strings.ReplaceAll(value, "'", "''")
}
