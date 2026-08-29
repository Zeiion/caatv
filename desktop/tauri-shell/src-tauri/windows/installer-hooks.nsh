; Install narrow LocalSubnet/port rules once while the per-machine installer is
; already elevated. Port-scoped rules cover every Windows user; a per-user
; $LOCALAPPDATA path cannot be resolved reliably by an all-users NSIS installer.
; The runtime sidecar also uses a stable filename, so manually approved program
; rules remain valid after updates.

!macro CAATV_REMOVE_FIREWALL_RULES
  nsExec::ExecToLog 'netsh advfirewall firewall delete rule name="CAATV Local Cast TCP 4545"'
  nsExec::ExecToLog 'netsh advfirewall firewall delete rule name="CAATV SSDP Discovery UDP 1900"'
  nsExec::ExecToLog 'netsh advfirewall firewall delete rule name="CAATV mDNS Discovery UDP 5353"'
!macroend

!macro NSIS_HOOK_POSTINSTALL
  !insertmacro CAATV_REMOVE_FIREWALL_RULES
  nsExec::ExecToLog 'netsh advfirewall firewall add rule name="CAATV Local Cast TCP 4545" dir=in action=allow enable=yes profile=private,public protocol=TCP localport=4545 remoteip=LocalSubnet edge=no'
  nsExec::ExecToLog 'netsh advfirewall firewall add rule name="CAATV SSDP Discovery UDP 1900" dir=in action=allow enable=yes profile=private,public protocol=UDP localport=1900 remoteip=LocalSubnet edge=no'
  nsExec::ExecToLog 'netsh advfirewall firewall add rule name="CAATV mDNS Discovery UDP 5353" dir=in action=allow enable=yes profile=private,public protocol=UDP localport=5353 remoteip=LocalSubnet edge=no'
!macroend

!macro NSIS_HOOK_PREUNINSTALL
  !insertmacro CAATV_REMOVE_FIREWALL_RULES
!macroend
