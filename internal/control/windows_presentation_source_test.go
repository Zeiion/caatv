package control

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPresentCastExternalRequiresDedicatedWindowForeground(t *testing.T) {
	_, testFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve test source path")
	}
	sourcePath := filepath.Join(filepath.Dir(testFile), "windows.go")
	sourceBytes, err := os.ReadFile(sourcePath)
	if err != nil {
		t.Fatalf("read %s: %v", sourcePath, err)
	}
	source := string(sourceBytes)
	start := strings.Index(source, "func (w *WindowsExecutor) PresentCastExternal")
	end := strings.Index(source, "func (w *WindowsExecutor) CloseCastExternal")
	if start < 0 || end <= start {
		t.Fatal("locate PresentCastExternal source")
	}
	body := source[start:end]

	// The Windows-only PowerShell cannot execute on every test host, so keep its
	// focus-success contract visible to native tests as well as cross-compilation.
	required := []string{
		`public static extern IntPtr GetForegroundWindow();`,
		`public static void UnlockForeground()`,
		`$focusRequested = [CAATVCastPageWindow]::SetForegroundWindow($h)`,
		`[CAATVCastPageWindow]::UnlockForeground()`,
		`$foreground = [CAATVCastPageWindow]::GetForegroundWindow()`,
		`$isForeground = $foreground -eq $h`,
		`$geometryPass =`,
		`$windowCoverage =`,
		`-and $windowCoverage -ge 0.90`,
		`if ($geometryPass -and $isForeground)`,
		`Write-Output ('CAATV_CAST_PAGE_PID=' + [string]$p.Id)`,
		`$focusFailureObserved = $true`,
		`if ($focusFailureObserved) { exit 5 }`,
		`case 5:`,
		`专用网页投屏窗口未取得 Windows 前台焦点`,
	}
	for _, fragment := range required {
		if !strings.Contains(body, fragment) {
			t.Errorf("PresentCastExternal missing foreground contract %q", fragment)
		}
	}
	if strings.Contains(body, `[CAATVCastPageWindow]::SetForegroundWindow($h) | Out-Null`) {
		t.Error("PresentCastExternal discards SetForegroundWindow rejection")
	}
	firstFocus := strings.Index(body, `$focusRequested = [CAATVCastPageWindow]::SetForegroundWindow($h)`)
	unlock := strings.Index(body, `[CAATVCastPageWindow]::UnlockForeground()`)
	secondFocus := -1
	if unlock >= 0 {
		if offset := strings.Index(body[unlock:], `$focusRequested = [CAATVCastPageWindow]::SetForegroundWindow($h)`); offset >= 0 {
			secondFocus = unlock + offset
		}
	}
	if firstFocus < 0 || unlock <= firstFocus || secondFocus <= unlock {
		t.Fatalf("PresentCastExternal must retry exact foreground after the bounded unlock pulse: first=%d unlock=%d second=%d", firstFocus, unlock, secondFocus)
	}
}

func TestPresentCastReceiverRequiresOneExactVisibleWindowAndForegroundOrTopmost(t *testing.T) {
	source := readWindowsExecutorSource(t)
	body := windowsMethodSource(t, source, "PresentCastReceiver", "CloseCastReceiver")
	for _, fragment := range []string{
		`public static IntPtr[] VisibleCastWindows(int processId)`,
		`$windowCandidates = @()`,
		`if ($windowCandidates.Count -gt 1)`,
		`$candidate = $windowCandidates[0]`,
		`public static extern IntPtr GetForegroundWindow();`,
		`EntryPoint = "GetWindowLongW"`,
		`$focusRequested = [CAATVCastWindow]::SetForegroundWindow($h)`,
		`$foreground = [CAATVCastWindow]::GetForegroundWindow()`,
		`$isForeground = $foreground -eq $h`,
		`$top = [CAATVCastWindow]::SetWindowPos($h, [IntPtr](-1)`,
		`$topmost = (([CAATVCastWindow]::GetWindowLong($h, -20) -band 0x00000008) -ne 0)`,
		`$windowCoverage =`,
		`-and $windowCoverage -ge 0.90`,
		`if ($geometryPass -and ($isForeground -or $topmost)) {`,
		`CAATV_CAST_RECEIVER_IDENTITY=`,
		`if ($focusFailureObserved) { exit 5 }`,
		`case castReceiverAmbiguousWindowExit:`,
		`exact profile 存在多个可见投屏窗口，目标有歧义`,
		`专用媒体投屏窗口既未取得 Windows 前台焦点也未保持置顶`,
	} {
		if !strings.Contains(body, fragment) {
			t.Errorf("PresentCastReceiver missing exact-window contract %q", fragment)
		}
	}
	if strings.Contains(body, "Sort-Object StartTime -Descending") || strings.Contains(body, "Select-Object -First 1") {
		t.Fatal("PresentCastReceiver still silently chooses one window from an ambiguous exact-profile set")
	}
	if strings.Contains(body, `SetWindowPos($h, [IntPtr](-2)`) {
		t.Fatal("PresentCastReceiver removes topmost state before verifying remote media visibility")
	}
	countAt := strings.Index(body, "$windowCandidates.Count -gt 1")
	selectAt := strings.Index(body, "$candidate = $windowCandidates[0]")
	if countAt < 0 || selectAt <= countAt {
		t.Fatalf("receiver window is selected before ambiguity is rejected: count=%d select=%d", countAt, selectAt)
	}
}

func TestWindowsStartupCastCleanupSweepsBothExactProfiles(t *testing.T) {
	source := readWindowsExecutorSource(t)
	body := windowsMethodSource(t, source, "CleanupStaleCastProfiles", "OpenCastExternal")
	for _, fragment := range []string{
		"w.CloseCastReceiver(ctx)",
		"w.CloseCastExternal(ctx)",
		"w.clearCastPageInputIdentity(castPageInputInactive)",
		"errors.Join(cleanupError",
	} {
		if !strings.Contains(body, fragment) {
			t.Errorf("startup exact-profile cleanup missing %q", fragment)
		}
	}
	receiverAt := strings.Index(body, "w.CloseCastReceiver(ctx)")
	pageAt := strings.Index(body, "w.CloseCastExternal(ctx)")
	if receiverAt < 0 || pageAt <= receiverAt {
		t.Fatalf("startup cleanup must demote the topmost receiver before page cleanup: receiver=%d page=%d", receiverAt, pageAt)
	}
}

func TestWindowsPageCastGlobalInputsUseForegroundGuard(t *testing.T) {
	source := readWindowsExecutorSource(t)
	tests := []struct {
		name      string
		next      string
		guardCall string
	}{
		{name: "MovePointer", next: "Click", guardCall: "w.withCastPageInputTarget"},
		{name: "Click", next: "ButtonDown", guardCall: "w.withCastPageInputTarget"},
		{name: "ButtonDown", next: "ButtonUp", guardCall: "w.withCastPageInputTarget"},
		{name: "ButtonUp", next: "Scroll", guardCall: "w.withCastPageInputTarget"},
		{name: "Scroll", next: "KeyTap", guardCall: "w.withCastPageInputTarget"},
		{name: "KeyTap", next: "SendText", guardCall: "w.withCastPageInputFocus"},
		{name: "SendText", next: "MediaCommand", guardCall: "w.withCastPageInputTarget"},
	}

	for _, method := range []struct{ name, next, gate string }{
		{name: "Click", next: "ButtonDown", gate: "w.verifyCastPagePointerTarget(target)"},
		{name: "ButtonDown", next: "ButtonUp", gate: "w.verifyCastPagePointerTarget(target)"},
		{name: "ButtonUp", next: "Scroll", gate: "w.ensureCastPagePointerTarget(target, true)"},
		{name: "Scroll", next: "KeyTap", gate: "w.verifyCastPagePointerTarget(target)"},
	} {
		body := windowsMethodSource(t, source, method.name, method.next)
		if !strings.Contains(body, method.gate) {
			t.Errorf("%s can inject without cursor hit-testing the dedicated page window", method.name)
		}
	}
	moveBody := windowsMethodSource(t, source, "MovePointer", "Click")
	for _, fragment := range []string{"castPageInputClientBounds", "clampCastPagePointer", "w.verifyCastPagePointerTarget(target)"} {
		if !strings.Contains(moveBody, fragment) {
			t.Errorf("MovePointer missing page-window boundary contract %q", fragment)
		}
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			body := windowsMethodSource(t, source, test.name, test.next)
			if !strings.Contains(body, test.guardCall) {
				t.Fatalf("%s can inject without %s", test.name, test.guardCall)
			}
		})
	}

	guardBody := windowsMethodSource(t, source, "withCastPageInputTarget", "resolveCastPageInputWindow")
	for _, fragment := range []string{
		"w.resolveCastPageInputWindow(ctx)",
		"w.focusCastPageInputWindow(ctx, hwnd, pid, created)",
		"w.verifyCastPageInputWindow(hwnd, pid, created)",
		"return inject(castPageInputTarget{",
	} {
		if !strings.Contains(guardBody, fragment) {
			t.Errorf("input guard missing %q", fragment)
		}
	}

	resolverBody := windowsMethodSource(t, source, "resolveCastPageInputWindow", "queryCastPageProfilePID")
	for _, fragment := range []string{
		"state == castPageInputInactive",
		"hwnd := uintptr(w.castPageWindowHWND.Load())",
		"w.verifyCastPageWindowIdentity(hwnd, pid, created)",
		"w.bindUniqueCastPageInputWindow(pid, created)",
		"w.queryCastPageProfilePID(ctx, state)",
	} {
		if !strings.Contains(resolverBody, fragment) {
			t.Errorf("input target resolution missing %q", fragment)
		}
	}

	textBody := windowsMethodSource(t, source, "SendText", "MediaCommand")
	for _, fragment := range []string{
		"CAATVCastTextFocus",
		"GetForegroundWindow()",
		"exit 6",
		"发送文本前网页投屏专用窗口已失去前台焦点",
	} {
		if !strings.Contains(textBody, fragment) {
			t.Errorf("SendText final focus gate missing %q", fragment)
		}
	}

	pointerBody := windowsMethodSource(t, source, "verifyCastPagePointerTarget", "verifyCastPageWindowIdentity")
	for _, fragment := range []string{
		"castPageInputClientBounds(target.hwnd)",
		"windowFromScreenPoint(pos)",
		"procGetAncestor.Call",
		"root != target.hwnd",
		"procGetWindowThreadPID.Call(root",
		"rootPID != target.pid",
		"processCreationMatches(rootPID, target.created)",
		"return w.verifyCastPageInputWindow(target.hwnd, target.pid, target.created)",
		"procGetClientRect.Call",
		"procClientToScreen.Call",
	} {
		if !strings.Contains(pointerBody, fragment) {
			t.Errorf("pointer target gate missing %q", fragment)
		}
	}

	focusBody := windowsMethodSource(t, source, "focusCastPageInputWindow", "verifyCastPageInputWindow")
	for _, fragment := range []string{
		"procSetForegroundWindow.Call(hwnd)",
		"tapVirtualKey(virtualKeyMenu)",
		"w.verifyCastPageWindowIdentity(hwnd, pid, created)",
		"w.verifyCastPageInputWindow(hwnd, pid, created)",
	} {
		if !strings.Contains(focusBody, fragment) {
			t.Errorf("page focus retry missing %q", fragment)
		}
	}
	firstSet := strings.Index(focusBody, "procSetForegroundWindow.Call(hwnd)")
	unlockAt := strings.Index(focusBody, "tapVirtualKey(virtualKeyMenu)")
	if firstSet < 0 || unlockAt <= firstSet {
		t.Fatalf("page focus unlock pulse must follow an initial bounded foreground attempt: set=%d unlock=%d", firstSet, unlockAt)
	}
}

func TestWindowsPageCastPersistsOneExactTopLevelWindowBinding(t *testing.T) {
	source := readWindowsExecutorSource(t)

	if !strings.Contains(source, "castPageWindowHWND") || !strings.Contains(source, "castPageWindowHWND         atomic.Uint64") {
		t.Fatal("WindowsExecutor does not persist the bound page-cast HWND")
	}
	if strings.Contains(source, "visibleWindowForProcess(") {
		t.Fatal("page-cast input can still dynamically select a same-PID window")
	}

	presentBody := windowsMethodSource(t, source, "PresentCastExternal", "CloseCastExternal")
	for _, fragment := range []string{
		"w.castPageWindowHWND.Store(0)",
		"w.castPageRebindRequired.Store(true)",
		"w.bindUniqueCastPageInputWindow(pid, created)",
	} {
		if !strings.Contains(presentBody, fragment) {
			t.Errorf("PresentCastExternal missing persistent HWND binding contract %q", fragment)
		}
	}

	resolverBody := windowsMethodSource(t, source, "resolveCastPageInputWindow", "bindUniqueCastPageInputWindow")
	loadAt := strings.Index(resolverBody, "hwnd := uintptr(w.castPageWindowHWND.Load())")
	verifyAt := strings.Index(resolverBody, "w.verifyCastPageWindowIdentity(hwnd, pid, created)")
	returnAt := strings.Index(resolverBody, "return hwnd, pid, created, true, nil")
	firstBindAt := strings.Index(resolverBody, "w.bindUniqueCastPageInputWindow(pid, created)")
	if loadAt < 0 || verifyAt <= loadAt || returnAt <= verifyAt || firstBindAt <= returnAt {
		t.Fatalf("resolver does not prefer and retain the exact stored HWND: load=%d verify=%d return=%d firstBind=%d", loadAt, verifyAt, returnAt, firstBindAt)
	}
	if !strings.Contains(resolverBody, "请显式执行 rebind_page") {
		t.Fatal("invalid stored HWND does not fail closed with an explicit rebind requirement")
	}
	for _, fragment := range []string{
		"w.castPageRebindRequired.Load()",
		"w.requireCastPageRebind(",
	} {
		if !strings.Contains(resolverBody, fragment) {
			t.Errorf("resolver missing durable explicit-rebind gate %q", fragment)
		}
	}

	bindBody := windowsMethodSource(t, source, "bindUniqueCastPageInputWindow", "requireCastPageRebind")
	for _, fragment := range []string{
		"uniqueVisibleWindowForProcess(pid)",
		"w.verifyCastPageWindowIdentity(hwnd, pid, created)",
		"w.castPageWindowHWND.Store(uint64(hwnd))",
		"w.castPageRebindRequired.Store(false)",
	} {
		if !strings.Contains(bindBody, fragment) {
			t.Errorf("unique HWND bind path missing %q", fragment)
		}
	}
	rebindBody := windowsMethodSource(t, source, "requireCastPageRebind", "queryCastPageProfilePID")
	for _, fragment := range []string{
		"w.castPageRebindRequired.Store(true)",
		"请显式执行 rebind_page",
	} {
		if !strings.Contains(rebindBody, fragment) {
			t.Errorf("explicit-rebind rejection path missing %q", fragment)
		}
	}

	uniqueBody := windowsFunctionSource(t, source, "uniqueVisibleWindowForProcess", "windowFromScreenPoint")
	for _, fragment := range []string{
		"procEnumWindows.Call",
		"procIsWindowVisible.Call(hwnd)",
		"visibleWindows = append(visibleWindows, hwnd)",
		"len(visibleWindows) == 0",
		"len(visibleWindows) != 1",
		"目标有歧义",
	} {
		if !strings.Contains(uniqueBody, fragment) {
			t.Errorf("unique top-level HWND resolver missing %q", fragment)
		}
	}
	if strings.Contains(uniqueBody, "bestWindow") || strings.Contains(uniqueBody, "bestArea") {
		t.Fatal("unique HWND resolver still chooses a largest window from an ambiguous set")
	}
	identityBody := windowsMethodSource(t, source, "verifyCastPageWindowIdentity", "markCastPageInputActive")
	for _, fragment := range []string{
		"procGetAncestor.Call(hwnd, uintptr(getAncestorRoot))",
		"root != hwnd",
		"不再是已绑定的顶层窗口",
	} {
		if !strings.Contains(identityBody, fragment) {
			t.Errorf("persisted HWND identity check missing top-level contract %q", fragment)
		}
	}
	markBody := windowsMethodSource(t, source, "markCastPageInputActive", "rememberCastPageProcess")
	if !strings.Contains(markBody, "w.castPageRebindRequired.Store(true)") {
		t.Fatal("newly opened page process can accept input before PresentCastExternal binds its HWND")
	}

	rememberBody := windowsMethodSource(t, source, "rememberCastPageProcess", "clearCastPageInputIdentity")
	clearStart := strings.Index(source, "func (w *WindowsExecutor) clearCastPageInputIdentity")
	clearEnd := strings.Index(source, "func uniqueVisibleWindowForProcess")
	if clearStart < 0 || clearEnd <= clearStart {
		t.Fatal("locate WindowsExecutor.clearCastPageInputIdentity source")
	}
	for name, body := range map[string]string{
		"rememberCastPageProcess":    rememberBody,
		"clearCastPageInputIdentity": source[clearStart:clearEnd],
	} {
		if !strings.Contains(body, "w.castPageWindowHWND.Store(0)") {
			t.Errorf("%s does not clear the prior HWND binding", name)
		}
	}
	rememberClearAt := strings.Index(rememberBody, "w.castPageWindowHWND.Store(0)")
	rememberLookupAt := strings.Index(rememberBody, "processCreationToken(pid)")
	if rememberClearAt < 0 || rememberLookupAt <= rememberClearAt {
		t.Fatalf("rememberCastPageProcess can retain an old HWND when process identity lookup fails: clear=%d lookup=%d", rememberClearAt, rememberLookupAt)
	}

	_, testFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve test source path")
	}
	bindingPath := filepath.Join(filepath.Dir(testFile), "cast_page_input_binding_windows.go")
	bindingBytes, err := os.ReadFile(bindingPath)
	if err != nil {
		t.Fatalf("read %s: %v", bindingPath, err)
	}
	bindingSource := string(bindingBytes)
	for _, fragment := range []string{
		"w.resolveCastPageInputWindow(ctx)",
		"WindowHandle:           uint64(hwnd)",
	} {
		if !strings.Contains(bindingSource, fragment) {
			t.Errorf("CurrentCastExternalInputBinding does not report the exact persisted binding %q", fragment)
		}
	}
}

func TestWindowsPageCastRejectsAmbiguousExactProfileProcesses(t *testing.T) {
	source := readWindowsExecutorSource(t)
	presentBody := windowsMethodSource(t, source, "PresentCastExternal", "CloseCastExternal")
	queryBody := windowsMethodSource(t, source, "queryCastPageProfilePID", "focusCastPageInputWindow")

	for _, fragment := range []string{
		"$windowProcesses = @(@(Get-CAATVProfileProcesses)",
		"[CAATVCastPageWindow]::IsWindowVisible($_.MainWindowHandle)",
		"if ($windowProcesses.Count -gt 1)",
		"$p = $windowProcesses[0]",
		"case castPageProfileAmbiguousProcessExit:",
		"exact profile 存在多个具有可见顶层窗口的浏览器进程，目标有歧义",
		"请显式执行 rebind_page",
	} {
		if !strings.Contains(presentBody, fragment) {
			t.Errorf("PresentCastExternal missing global exact-profile process uniqueness contract %q", fragment)
		}
	}

	for _, fragment := range []string{
		"public static class CAATVCastPageProfileWindow",
		"$matches = @(Get-CAATVProfileProcesses)",
		"$windowProcesses = @($matches",
		"[CAATVCastPageProfileWindow]::IsWindowVisible($_.MainWindowHandle)",
		"if ($windowProcesses.Count -eq 0)",
		"if ($windowProcesses.Count -ne 1)",
		"$p = $windowProcesses[0]",
		"exitCode == castPageProfileAmbiguousProcessExit",
		"w.requireCastPageRebind(",
		"目标有歧义",
	} {
		if !strings.Contains(queryBody, fragment) {
			t.Errorf("queryCastPageProfilePID missing global exact-profile process uniqueness contract %q", fragment)
		}
	}

	for name, body := range map[string]string{
		"PresentCastExternal":     presentBody,
		"queryCastPageProfilePID": queryBody,
	} {
		if strings.Contains(body, "Sort-Object StartTime -Descending") || strings.Contains(body, "Select-Object -First 1") {
			t.Errorf("%s can still silently select one exact-profile browser process from an ambiguous set", name)
		}
		countAt := strings.Index(body, "$windowProcesses.Count")
		selectAt := strings.Index(body, "$p = $windowProcesses[0]")
		if countAt < 0 || selectAt <= countAt {
			t.Errorf("%s selects a process before validating exact-profile process cardinality: count=%d select=%d", name, countAt, selectAt)
		}
	}
}

func TestCloseCastExternalOnlyDisablesGuardAfterVerifiedCleanup(t *testing.T) {
	source := readWindowsExecutorSource(t)
	body := windowsMethodSource(t, source, "CloseCastExternal", "withCastPageInputFocus")
	activeAt := strings.Index(body, "w.castPageInputState.Store(int32(castPageInputActive))")
	runAt := strings.Index(body, "if err := cmd.Run(); err != nil")
	inactiveAt := strings.Index(body, "w.clearCastPageInputIdentity(castPageInputInactive)")
	if activeAt < 0 || runAt <= activeAt || inactiveAt <= runAt {
		t.Fatalf("cleanup guard ordering is unsafe: active=%d run=%d inactive=%d", activeAt, runAt, inactiveAt)
	}
}

func TestButtonUpReleasesHeldMouseEvenWhenPageFocusGuardFails(t *testing.T) {
	source := readWindowsExecutorSource(t)
	body := windowsMethodSource(t, source, "ButtonUp", "Scroll")
	guardAt := strings.Index(body, "guardErr := w.withCastPageInputTarget")
	fallbackAt := strings.LastIndex(body, "w.fireMouse(ctx, upFlag)")
	returnAt := strings.LastIndex(body, "return guardErr")
	if guardAt < 0 || fallbackAt <= guardAt || returnAt <= fallbackAt {
		t.Fatalf("ButtonUp does not fail-safe release after a focus rejection: guard=%d fallback=%d return=%d", guardAt, fallbackAt, returnAt)
	}
	if !strings.Contains(body, "w.ensureCastPagePointerTarget(target, true)") {
		t.Fatal("ButtonUp does not safely reposition and reverify an off-target pointer before release")
	}
}

func readWindowsExecutorSource(t *testing.T) string {
	t.Helper()
	_, testFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve test source path")
	}
	sourcePath := filepath.Join(filepath.Dir(testFile), "windows.go")
	sourceBytes, err := os.ReadFile(sourcePath)
	if err != nil {
		t.Fatalf("read %s: %v", sourcePath, err)
	}
	return string(sourceBytes)
}

func windowsMethodSource(t *testing.T, source, name, next string) string {
	t.Helper()
	start := strings.Index(source, "func (w *WindowsExecutor) "+name)
	end := strings.Index(source, "func (w *WindowsExecutor) "+next)
	if start < 0 || end <= start {
		t.Fatalf("locate WindowsExecutor.%s source", name)
	}
	return source[start:end]
}

func windowsFunctionSource(t *testing.T, source, name, next string) string {
	t.Helper()
	start := strings.Index(source, "func "+name)
	end := strings.Index(source, "func "+next)
	if start < 0 || end <= start {
		t.Fatalf("locate Windows function %s", name)
	}
	return source[start:end]
}
