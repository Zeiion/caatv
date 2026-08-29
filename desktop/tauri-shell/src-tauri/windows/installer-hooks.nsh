; Install narrow LocalSubnet rules once while the per-machine installer is
; already elevated. Port rules cover every Windows user; matching program rules
; for the installing user's stable sidecar path suppress the Defender Firewall
; first-run app prompt. Stable filenames keep those program rules valid later.

!macro CAATV_REMOVE_FIREWALL_RULES
  nsExec::ExecToLog 'netsh advfirewall firewall delete rule name="CAATV Local Cast TCP 4545"'
  nsExec::ExecToLog 'netsh advfirewall firewall delete rule name="CAATV FCast TCP 46899"'
  nsExec::ExecToLog 'netsh advfirewall firewall delete rule name="CAATV SSDP Discovery UDP 1900"'
  nsExec::ExecToLog 'netsh advfirewall firewall delete rule name="CAATV mDNS Discovery UDP 5353"'
  nsExec::ExecToLog 'netsh advfirewall firewall delete rule name="CAATV Sidecar TCP 4545"'
  nsExec::ExecToLog 'netsh advfirewall firewall delete rule name="CAATV Sidecar FCast TCP 46899"'
  nsExec::ExecToLog 'netsh advfirewall firewall delete rule name="CAATV Sidecar UDP 1900"'
  nsExec::ExecToLog 'netsh advfirewall firewall delete rule name="CAATV Sidecar UDP 5353"'
!macroend

!macro NSIS_HOOK_POSTINSTALL
  !insertmacro CAATV_REMOVE_FIREWALL_RULES
  ; Tauri per-machine installers use the all-users shell context, where
  ; $LOCALAPPDATA resolves to ProgramData. Temporarily resolve the actual
  ; installing user's stable sidecar path, then restore the bundle context.
  SetShellVarContext current
  StrCpy $R9 "$LOCALAPPDATA\com.zeiion.caatv.desktop\sidecar\caatv-server.exe"
  SetShellVarContext all
  nsExec::ExecToLog 'netsh advfirewall firewall add rule name="CAATV Local Cast TCP 4545" dir=in action=allow enable=yes profile=private,public protocol=TCP localport=4545 remoteip=LocalSubnet edge=no'
  nsExec::ExecToLog 'netsh advfirewall firewall add rule name="CAATV FCast TCP 46899" dir=in action=allow enable=yes profile=private,public protocol=TCP localport=46899 remoteip=LocalSubnet edge=no'
  nsExec::ExecToLog 'netsh advfirewall firewall add rule name="CAATV SSDP Discovery UDP 1900" dir=in action=allow enable=yes profile=private,public protocol=UDP localport=1900 remoteip=LocalSubnet edge=no'
  nsExec::ExecToLog 'netsh advfirewall firewall add rule name="CAATV mDNS Discovery UDP 5353" dir=in action=allow enable=yes profile=private,public protocol=UDP localport=5353 remoteip=LocalSubnet edge=no'
  nsExec::ExecToLog 'netsh advfirewall firewall add rule name="CAATV Sidecar TCP 4545" dir=in action=allow program="$R9" enable=yes profile=private,public protocol=TCP localport=4545 remoteip=LocalSubnet edge=no'
  nsExec::ExecToLog 'netsh advfirewall firewall add rule name="CAATV Sidecar FCast TCP 46899" dir=in action=allow program="$R9" enable=yes profile=private,public protocol=TCP localport=46899 remoteip=LocalSubnet edge=no'
  nsExec::ExecToLog 'netsh advfirewall firewall add rule name="CAATV Sidecar UDP 1900" dir=in action=allow program="$R9" enable=yes profile=private,public protocol=UDP localport=1900 remoteip=LocalSubnet edge=no'
  nsExec::ExecToLog 'netsh advfirewall firewall add rule name="CAATV Sidecar UDP 5353" dir=in action=allow program="$R9" enable=yes profile=private,public protocol=UDP localport=5353 remoteip=LocalSubnet edge=no'
!macroend

!macro NSIS_HOOK_PREUNINSTALL
  !insertmacro CAATV_REMOVE_FIREWALL_RULES
!macroend
