//go:build windows

package control

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// The routing API used by Windows' own Volume Mixer is not part of the public
// Core Audio SDK. The two interface layouts below track the Windows 10 and
// Windows 11 variants used by EarTrumpet. Keeping this in one isolated helper
// lets CAATV fail cleanly if a future Windows release changes that contract;
// endpoint/session enumeration itself remains on documented MMDevice/WASAPI.
const audioRoutingPowerShellPrelude = `$ErrorActionPreference = "Stop"
$utf8 = New-Object System.Text.UTF8Encoding($false)
[Console]::OutputEncoding = $utf8
$OutputEncoding = $utf8
$audioRoutingSource = @'
using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Linq;
using System.Runtime.InteropServices;

namespace CAATV.AudioRouting {
  enum EDataFlow { Render, Capture, All }
  enum ERole { Console, Multimedia, Communications }

  [StructLayout(LayoutKind.Sequential)]
  struct PROPERTYKEY {
    public Guid fmtid;
    public uint pid;
    public PROPERTYKEY(Guid format, uint property) { fmtid = format; pid = property; }
  }

  [StructLayout(LayoutKind.Explicit)]
  struct PROPVARIANT {
    [FieldOffset(0)] public ushort vt;
    [FieldOffset(8)] public IntPtr pointerValue;
  }

  [ComImport, Guid("BCDE0395-E52F-467C-8E3D-C4579291692E")]
  class MMDeviceEnumeratorComObject { }

  [ComImport, Guid("870AF99C-171D-4F9E-AF0D-E63DF40C2BC9")]
  class PolicyConfigClient { }

  [ComImport, Guid("F8679F50-850A-41CF-9C72-430F290290C8"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
  interface IPolicyConfig {
    [PreserveSig] int GetMixFormat([MarshalAs(UnmanagedType.LPWStr)] string deviceId, IntPtr format);
    [PreserveSig] int GetDeviceFormat([MarshalAs(UnmanagedType.LPWStr)] string deviceId, int defaultFormat, IntPtr format);
    [PreserveSig] int ResetDeviceFormat([MarshalAs(UnmanagedType.LPWStr)] string deviceId);
    [PreserveSig] int SetDeviceFormat([MarshalAs(UnmanagedType.LPWStr)] string deviceId, IntPtr endpointFormat, IntPtr mixFormat);
    [PreserveSig] int GetProcessingPeriod([MarshalAs(UnmanagedType.LPWStr)] string deviceId, int defaultPeriod, IntPtr defaultValue, IntPtr minimumValue);
    [PreserveSig] int SetProcessingPeriod([MarshalAs(UnmanagedType.LPWStr)] string deviceId, IntPtr period);
    [PreserveSig] int GetShareMode([MarshalAs(UnmanagedType.LPWStr)] string deviceId, IntPtr mode);
    [PreserveSig] int SetShareMode([MarshalAs(UnmanagedType.LPWStr)] string deviceId, IntPtr mode);
    [PreserveSig] int GetPropertyValue([MarshalAs(UnmanagedType.LPWStr)] string deviceId, IntPtr key, IntPtr value);
    [PreserveSig] int SetPropertyValue([MarshalAs(UnmanagedType.LPWStr)] string deviceId, IntPtr key, IntPtr value);
    [PreserveSig] int SetDefaultEndpoint([MarshalAs(UnmanagedType.LPWStr)] string deviceId, ERole role);
    [PreserveSig] int SetEndpointVisibility([MarshalAs(UnmanagedType.LPWStr)] string deviceId, int visible);
  }

  [ComImport, Guid("A95664D2-9614-4F35-A746-DE8DB63617E6"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
  interface IMMDeviceEnumerator {
    [PreserveSig] int EnumAudioEndpoints(EDataFlow dataFlow, int stateMask, [MarshalAs(UnmanagedType.Interface)] out IMMDeviceCollection devices);
    [PreserveSig] int GetDefaultAudioEndpoint(EDataFlow dataFlow, ERole role, [MarshalAs(UnmanagedType.Interface)] out IMMDevice device);
    [PreserveSig] int GetDevice([MarshalAs(UnmanagedType.LPWStr)] string id, [MarshalAs(UnmanagedType.Interface)] out IMMDevice device);
    [PreserveSig] int RegisterEndpointNotificationCallback(IntPtr client);
    [PreserveSig] int UnregisterEndpointNotificationCallback(IntPtr client);
  }

  [ComImport, Guid("0BD7A1BE-7A1A-44DB-8397-CC5392387B5E"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
  interface IMMDeviceCollection {
    [PreserveSig] int GetCount(out uint count);
    [PreserveSig] int Item(uint index, out IMMDevice device);
  }

  [ComImport, Guid("D666063F-1587-4E43-81F1-B948E807363F"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
  interface IMMDevice {
    [PreserveSig] int Activate(ref Guid iid, int clsCtx, IntPtr activationParams, [MarshalAs(UnmanagedType.IUnknown)] out object instance);
    [PreserveSig] int OpenPropertyStore(int access, out IPropertyStore properties);
    [PreserveSig] int GetId([MarshalAs(UnmanagedType.LPWStr)] out string id);
    [PreserveSig] int GetState(out int state);
  }

  [ComImport, Guid("886D8EEB-8CF2-4446-8D02-CDBA1DBDCF99"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
  interface IPropertyStore {
    [PreserveSig] int GetCount(out uint count);
    [PreserveSig] int GetAt(uint index, out PROPERTYKEY key);
    [PreserveSig] int GetValue(ref PROPERTYKEY key, out PROPVARIANT value);
  }

  [ComImport, Guid("77AA99A0-1BD6-484F-8BC7-2C654C9A9B6F"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
  interface IAudioSessionManager2 {
    [PreserveSig] int GetAudioSessionControl(ref Guid sessionGuid, uint flags, out IntPtr sessionControl);
    [PreserveSig] int GetSimpleAudioVolume(ref Guid sessionGuid, uint flags, out IntPtr audioVolume);
    [PreserveSig] int GetSessionEnumerator(out IAudioSessionEnumerator sessionEnumerator);
  }

  [ComImport, Guid("E2F5BB11-0570-40CA-ACDD-3AA01277DEE8"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
  interface IAudioSessionEnumerator {
    [PreserveSig] int GetCount(out int count);
    [PreserveSig] int GetSession(int index, out IAudioSessionControl session);
  }

  [ComImport, Guid("F4B1A599-7266-4319-A8CA-E70ACB11E8CD"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
  interface IAudioSessionControl { }

  [ComImport, Guid("BFB7FF88-7239-4FC9-8FA2-07C950BE9C6D"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
  interface IAudioSessionControl2 {
    [PreserveSig] int GetState(out int state);
    [PreserveSig] int GetDisplayName([MarshalAs(UnmanagedType.LPWStr)] out string displayName);
    [PreserveSig] int SetDisplayName([MarshalAs(UnmanagedType.LPWStr)] string value, ref Guid eventContext);
    [PreserveSig] int GetIconPath([MarshalAs(UnmanagedType.LPWStr)] out string iconPath);
    [PreserveSig] int SetIconPath([MarshalAs(UnmanagedType.LPWStr)] string value, ref Guid eventContext);
    [PreserveSig] int GetGroupingParam(out Guid groupingId);
    [PreserveSig] int SetGroupingParam(ref Guid groupingId, ref Guid eventContext);
    [PreserveSig] int RegisterAudioSessionNotification(IntPtr client);
    [PreserveSig] int UnregisterAudioSessionNotification(IntPtr client);
    [PreserveSig] int GetSessionIdentifier([MarshalAs(UnmanagedType.LPWStr)] out string sessionIdentifier);
    [PreserveSig] int GetSessionInstanceIdentifier([MarshalAs(UnmanagedType.LPWStr)] out string sessionInstanceIdentifier);
    [PreserveSig] int GetProcessId(out uint processId);
    [PreserveSig] int IsSystemSoundsSession();
    [PreserveSig] int SetDuckingPreference([MarshalAs(UnmanagedType.Bool)] bool optOut);
  }

  [ComImport, Guid("87CE5498-68D6-44E5-9215-6DA47EF883D8"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
  interface ISimpleAudioVolume {
    [PreserveSig] int SetMasterVolume(float level, ref Guid eventContext);
    [PreserveSig] int GetMasterVolume(out float level);
    [PreserveSig] int SetMute([MarshalAs(UnmanagedType.Bool)] bool muted, ref Guid eventContext);
    [PreserveSig] int GetMute(out bool muted);
  }

  [ComImport, Guid("ab3d4648-e242-459f-b02f-541c70306324"), InterfaceType(ComInterfaceType.InterfaceIsIInspectable)]
  interface IAudioPolicyConfigFactory21H2 {
    int M01(); int M02(); int M03(); int M04(); int M05(); int M06(); int M07(); int M08(); int M09(); int M10(); int M11();
    int M12(); int M13(); int M14(); int M15(); int M16(); int M17(); int M18(); int M19();
    [PreserveSig] int SetPersistedDefaultAudioEndpoint(uint processId, EDataFlow flow, ERole role, IntPtr deviceId);
    [PreserveSig] int GetPersistedDefaultAudioEndpoint(uint processId, EDataFlow flow, ERole role, [MarshalAs(UnmanagedType.HString)] out string deviceId);
    [PreserveSig] int ClearAllPersistedApplicationDefaultEndpoints();
  }

  [ComImport, Guid("2a59116d-6c4f-45e0-a74f-707e3fef9258"), InterfaceType(ComInterfaceType.InterfaceIsIInspectable)]
  interface IAudioPolicyConfigFactoryDownlevel {
    int M01(); int M02(); int M03(); int M04(); int M05(); int M06(); int M07(); int M08(); int M09(); int M10(); int M11();
    int M12(); int M13(); int M14(); int M15(); int M16(); int M17(); int M18(); int M19();
    [PreserveSig] int SetPersistedDefaultAudioEndpoint(uint processId, EDataFlow flow, ERole role, IntPtr deviceId);
    [PreserveSig] int GetPersistedDefaultAudioEndpoint(uint processId, EDataFlow flow, ERole role, [MarshalAs(UnmanagedType.HString)] out string deviceId);
    [PreserveSig] int ClearAllPersistedApplicationDefaultEndpoints();
  }

  public sealed class AudioDeviceData {
    public string Id { get; set; }
    public string Name { get; set; }
    public string MpvDevice { get; set; }
    public bool Console { get; set; }
    public bool Default { get; set; }
    public bool Communications { get; set; }
  }

  public sealed class AudioApplicationData {
    public uint ProcessId { get; set; }
    public string ProcessName { get; set; }
    public string DisplayName { get; set; }
    public string DeviceId { get; set; }
    public string DeviceName { get; set; }
    public string RouteDeviceId { get; set; }
    public float Volume { get; set; }
    public bool Muted { get; set; }
  }

  public sealed class AudioRoutingData {
    public bool Available { get; set; }
    public string Policy { get; set; }
    public AudioDeviceData[] Devices { get; set; }
    public AudioApplicationData[] Applications { get; set; }
    public string Status { get; set; }
  }

  public static class AudioRouter {
    const int CLSCTX_ALL = 23;
    const int DEVICE_STATE_ACTIVE = 1;
    const int STGM_READ = 0;
    static readonly PROPERTYKEY FriendlyNameKey = new PROPERTYKEY(new Guid("A45C254E-DF1C-4EFD-8020-67D146A850E0"), 14);

    [DllImport("ole32.dll")]
    static extern int PropVariantClear(ref PROPVARIANT value);

    [DllImport("combase.dll")]
    static extern int RoInitialize(uint initType);

    [DllImport("combase.dll")]
    static extern int RoGetActivationFactory(IntPtr classId, ref Guid iid, out IntPtr factory);

    [DllImport("combase.dll", CharSet = CharSet.Unicode)]
    static extern int WindowsCreateString(string source, int length, out IntPtr value);

    [DllImport("combase.dll")]
    static extern int WindowsDeleteString(IntPtr value);

    [DllImport("combase.dll")]
    static extern IntPtr WindowsGetStringRawBuffer(IntPtr value, out uint length);

    static string DeviceName(IMMDevice device) {
      IPropertyStore store;
      if (device.OpenPropertyStore(STGM_READ, out store) < 0 || store == null) return "音频输出";
      var key = FriendlyNameKey;
      PROPVARIANT value;
      if (store.GetValue(ref key, out value) < 0) return "音频输出";
      try { return value.vt == 31 && value.pointerValue != IntPtr.Zero ? Marshal.PtrToStringUni(value.pointerValue) : "音频输出"; }
      finally { PropVariantClear(ref value); }
    }

    static string DeviceId(IMMDevice device) {
      string id;
      Marshal.ThrowExceptionForHR(device.GetId(out id));
      return id ?? "";
    }

    static string DefaultId(IMMDeviceEnumerator enumerator, ERole role) {
      IMMDevice device;
      return enumerator.GetDefaultAudioEndpoint(EDataFlow.Render, role, out device) >= 0 && device != null ? DeviceId(device) : "";
    }

    static string MpvDevice(string endpointId) {
      var open = (endpointId ?? "").LastIndexOf('{');
      return open >= 0 && endpointId.EndsWith("}") ? "wasapi/" + endpointId.Substring(open) : "";
    }

    static IMMDevice[] Devices(IMMDeviceEnumerator enumerator) {
      IMMDeviceCollection collection;
      Marshal.ThrowExceptionForHR(enumerator.EnumAudioEndpoints(EDataFlow.Render, DEVICE_STATE_ACTIVE, out collection));
      uint count;
      Marshal.ThrowExceptionForHR(collection.GetCount(out count));
      var result = new List<IMMDevice>();
      for (uint i = 0; i < count; i++) {
        IMMDevice device;
        if (collection.Item(i, out device) >= 0 && device != null) result.Add(device);
      }
      return result.ToArray();
    }

    static IEnumerable<AudioApplicationData> Applications(IMMDevice device, string deviceId, string deviceName) {
      var iid = typeof(IAudioSessionManager2).GUID;
      object managerObject;
      if (device.Activate(ref iid, CLSCTX_ALL, IntPtr.Zero, out managerObject) < 0) yield break;
      var manager = (IAudioSessionManager2)managerObject;
      IAudioSessionEnumerator sessions;
      if (manager.GetSessionEnumerator(out sessions) < 0 || sessions == null) yield break;
      int count;
      if (sessions.GetCount(out count) < 0) yield break;
      for (var i = 0; i < count; i++) {
        IAudioSessionControl control;
        if (sessions.GetSession(i, out control) < 0 || control == null) continue;
        var control2 = control as IAudioSessionControl2;
        var volume = control as ISimpleAudioVolume;
        if (control2 == null || volume == null) continue;
        uint pid;
        if (control2.GetProcessId(out pid) < 0 || pid == 0) continue;
        string processName;
        try { processName = Process.GetProcessById((int)pid).ProcessName; }
        catch { continue; }
        string displayName = "";
        control2.GetDisplayName(out displayName);
        float level;
        bool muted;
        if (volume.GetMasterVolume(out level) < 0 || volume.GetMute(out muted) < 0) continue;
        yield return new AudioApplicationData {
          ProcessId = pid, ProcessName = processName, DisplayName = displayName ?? "",
          DeviceId = deviceId, DeviceName = deviceName, Volume = level, Muted = muted
        };
      }
    }

    static IntPtr HString(string value) {
      if (value == null) return IntPtr.Zero;
      IntPtr result;
      Marshal.ThrowExceptionForHR(WindowsCreateString(value, value.Length, out result));
      return result;
    }

    static IntPtr Factory(Guid iid) {
      RoInitialize(1);
      var className = HString("Windows.Media.Internal.AudioPolicyConfig");
      try {
        IntPtr factory;
        Marshal.ThrowExceptionForHR(RoGetActivationFactory(className, ref iid, out factory));
        return factory;
      } finally { if (className != IntPtr.Zero) WindowsDeleteString(className); }
    }

    static string PolicyName() { return Environment.OSVersion.Version.Build >= 22000 ? "windows-11" : "windows-10"; }

    static string UnpackedRenderDeviceId(string packed) {
      const string prefix = @"\\?\SWD#MMDEVAPI#";
      const string suffix = "#{e6327cad-dcec-4949-ae8a-991e976a79d2}";
      if (String.IsNullOrWhiteSpace(packed) || !packed.StartsWith(prefix, StringComparison.OrdinalIgnoreCase) || !packed.EndsWith(suffix, StringComparison.OrdinalIgnoreCase)) return "";
      return packed.Substring(prefix.Length, packed.Length - prefix.Length - suffix.Length);
    }

    static Dictionary<uint, string> PersistedRoutes(IEnumerable<uint> processIds) {
      var routes = processIds.Distinct().ToDictionary(processId => processId, processId => "");
      if (routes.Count == 0) return routes;
      if (Environment.OSVersion.Version.Build >= 22000) {
        var iid = typeof(IAudioPolicyConfigFactory21H2).GUID;
        var pointer = Factory(iid);
        try {
          var policy = (IAudioPolicyConfigFactory21H2)Marshal.GetObjectForIUnknown(pointer);
          foreach (var processId in routes.Keys.ToArray()) {
            string packed;
            if (policy.GetPersistedDefaultAudioEndpoint(processId, EDataFlow.Render, ERole.Multimedia, out packed) >= 0)
              routes[processId] = UnpackedRenderDeviceId(packed);
          }
        } finally { Marshal.Release(pointer); }
      } else {
        var iid = typeof(IAudioPolicyConfigFactoryDownlevel).GUID;
        var pointer = Factory(iid);
        try {
          var policy = (IAudioPolicyConfigFactoryDownlevel)Marshal.GetObjectForIUnknown(pointer);
          foreach (var processId in routes.Keys.ToArray()) {
            string packed;
            if (policy.GetPersistedDefaultAudioEndpoint(processId, EDataFlow.Render, ERole.Multimedia, out packed) >= 0)
              routes[processId] = UnpackedRenderDeviceId(packed);
          }
        } finally { Marshal.Release(pointer); }
      }
      return routes;
    }

    public static AudioRoutingData List() {
      var enumerator = (IMMDeviceEnumerator)(new MMDeviceEnumeratorComObject());
      var consoleId = DefaultId(enumerator, ERole.Console);
      var defaultId = DefaultId(enumerator, ERole.Multimedia);
      var communicationsId = DefaultId(enumerator, ERole.Communications);
      var devices = new List<AudioDeviceData>();
      var applications = new List<AudioApplicationData>();
      foreach (var device in Devices(enumerator)) {
        var id = DeviceId(device);
        var name = DeviceName(device);
        devices.Add(new AudioDeviceData {
          Id = id, Name = name, MpvDevice = MpvDevice(id), Console = id == consoleId, Default = id == defaultId,
          Communications = id == communicationsId
        });
        applications.AddRange(Applications(device, id, name));
      }
      var deduped = applications
        .GroupBy(item => item.ProcessId.ToString() + "|" + item.DeviceId)
        .Select(group => group.First())
        .OrderBy(item => item.ProcessName).ThenBy(item => item.ProcessId).ToArray();
      var persistedRoutes = PersistedRoutes(deduped.Select(item => item.ProcessId));
      foreach (var application in deduped) application.RouteDeviceId = persistedRoutes[application.ProcessId];
      return new AudioRoutingData {
        Available = devices.Count > 0,
        Policy = PolicyName(),
        Devices = devices.OrderByDescending(item => item.Default).ThenBy(item => item.Name).ToArray(),
        Applications = deduped,
        Status = devices.Count > 0 ? devices.Count + " 个输出设备 · " + deduped.Length + " 个活动应用" : "未检测到音频输出设备"
      };
    }

    static string PackedRenderDeviceId(string endpointId) {
      if (String.IsNullOrWhiteSpace(endpointId)) return null;
      return @"\\?\SWD#MMDEVAPI#" + endpointId.Trim() + "#{e6327cad-dcec-4949-ae8a-991e976a79d2}";
    }

    public static void SetDefault(string endpointId) {
      if (String.IsNullOrWhiteSpace(endpointId)) throw new ArgumentException("audio device ID is required");
      var trimmed = endpointId.Trim();
      var enumerator = (IMMDeviceEnumerator)(new MMDeviceEnumeratorComObject());
      if (!Devices(enumerator).Any(device => DeviceId(device) == trimmed)) throw new ArgumentException("active audio output device not found");
      var original = new[] { DefaultId(enumerator, ERole.Console), DefaultId(enumerator, ERole.Multimedia), DefaultId(enumerator, ERole.Communications) };
      var policy = (IPolicyConfig)(new PolicyConfigClient());
      try {
        for (var roleValue = 0; roleValue <= 2; roleValue++)
          Marshal.ThrowExceptionForHR(policy.SetDefaultEndpoint(trimmed, (ERole)roleValue));
      } catch {
        for (var roleValue = 0; roleValue <= 2; roleValue++) {
          if (!String.IsNullOrWhiteSpace(original[roleValue]))
            policy.SetDefaultEndpoint(original[roleValue], (ERole)roleValue);
        }
        throw;
      } finally { Marshal.FinalReleaseComObject(policy); }
    }

    public static void SetDefaultForRole(string endpointId, int roleValue) {
      if (roleValue < 0 || roleValue > 2 || String.IsNullOrWhiteSpace(endpointId)) throw new ArgumentException("valid endpoint and role are required");
      var trimmed = endpointId.Trim();
      var enumerator = (IMMDeviceEnumerator)(new MMDeviceEnumeratorComObject());
      if (!Devices(enumerator).Any(device => DeviceId(device) == trimmed)) throw new ArgumentException("active audio output device not found");
      var policy = (IPolicyConfig)(new PolicyConfigClient());
      try { Marshal.ThrowExceptionForHR(policy.SetDefaultEndpoint(trimmed, (ERole)roleValue)); }
      finally { Marshal.FinalReleaseComObject(policy); }
    }

    public static void Route(uint processId, string endpointId) {
      if (processId == 0) throw new ArgumentException("process ID is required");
      if (!String.IsNullOrWhiteSpace(endpointId)) {
        var enumerator = (IMMDeviceEnumerator)(new MMDeviceEnumeratorComObject());
        IMMDevice target;
        Marshal.ThrowExceptionForHR(enumerator.GetDevice(endpointId.Trim(), out target));
      }
      var packed = PackedRenderDeviceId(endpointId);
      var device = HString(packed);
      try {
        if (Environment.OSVersion.Version.Build >= 22000) {
          var iid = typeof(IAudioPolicyConfigFactory21H2).GUID;
          var pointer = Factory(iid);
          try {
            var policy = (IAudioPolicyConfigFactory21H2)Marshal.GetObjectForIUnknown(pointer);
            for (var roleValue = 0; roleValue <= 2; roleValue++)
              Marshal.ThrowExceptionForHR(policy.SetPersistedDefaultAudioEndpoint(processId, EDataFlow.Render, (ERole)roleValue, device));
          } finally { Marshal.Release(pointer); }
        } else {
          var iid = typeof(IAudioPolicyConfigFactoryDownlevel).GUID;
          var pointer = Factory(iid);
          try {
            var policy = (IAudioPolicyConfigFactoryDownlevel)Marshal.GetObjectForIUnknown(pointer);
            for (var roleValue = 0; roleValue <= 2; roleValue++)
              Marshal.ThrowExceptionForHR(policy.SetPersistedDefaultAudioEndpoint(processId, EDataFlow.Render, (ERole)roleValue, device));
          } finally { Marshal.Release(pointer); }
        }
      } finally { if (device != IntPtr.Zero) WindowsDeleteString(device); }
    }
  }
}
'@
Add-Type -TypeDefinition $audioRoutingSource -Language CSharp
`

const listAudioRoutingPowerShell = audioRoutingPowerShellPrelude + `
[CAATV.AudioRouting.AudioRouter]::List() | ConvertTo-Json -Depth 5 -Compress
`

const routeAudioApplicationPowerShell = audioRoutingPowerShellPrelude + `
$processId = [uint32]::Parse([string]$env:CAATV_AUDIO_PROCESS_ID)
$deviceId = [string]$env:CAATV_AUDIO_DEVICE_ID
[CAATV.AudioRouting.AudioRouter]::Route($processId, $deviceId)
Write-Output "ok"
`

const setDefaultAudioDevicePowerShell = audioRoutingPowerShellPrelude + `
$deviceId = [string]$env:CAATV_AUDIO_DEVICE_ID
[CAATV.AudioRouting.AudioRouter]::SetDefault($deviceId)
Write-Output "ok"
`

func (w *WindowsExecutor) AudioRouting(ctx context.Context) (AudioRoutingSnapshot, error) {
	output, err := runAudioRoutingPowerShell(ctx, listAudioRoutingPowerShell, nil)
	if err != nil {
		return AudioRoutingSnapshot{}, err
	}
	var snapshot AudioRoutingSnapshot
	if err := json.Unmarshal([]byte(strings.TrimSpace(output)), &snapshot); err != nil {
		return AudioRoutingSnapshot{}, fmt.Errorf("decode audio routing: %w", err)
	}
	if snapshot.Devices == nil {
		snapshot.Devices = []AudioDeviceInfo{}
	}
	if snapshot.Applications == nil {
		snapshot.Applications = []AudioApplicationInfo{}
	}
	return snapshot, nil
}

func (w *WindowsExecutor) RouteAudioApplication(ctx context.Context, processID uint32, deviceID string) error {
	if processID == 0 {
		return errors.New("audio process ID is required")
	}
	_, err := runAudioRoutingPowerShell(ctx, routeAudioApplicationPowerShell, map[string]string{
		"CAATV_AUDIO_PROCESS_ID": strconv.FormatUint(uint64(processID), 10),
		"CAATV_AUDIO_DEVICE_ID":  strings.TrimSpace(deviceID),
	})
	return err
}

func (w *WindowsExecutor) SetDefaultAudioDevice(ctx context.Context, deviceID string) error {
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return errors.New("audio device ID is required")
	}
	_, err := runAudioRoutingPowerShell(ctx, setDefaultAudioDevicePowerShell, map[string]string{
		"CAATV_AUDIO_DEVICE_ID": deviceID,
	})
	return err
}

func runAudioRoutingPowerShell(ctx context.Context, script string, env map[string]string) (string, error) {
	cmd := hiddenPowerShellCommandContext(ctx, script)
	cmd.Env = os.Environ()
	for key, value := range env {
		cmd.Env = append(cmd.Env, key+"="+value)
	}
	output, err := cmd.CombinedOutput()
	text := strings.TrimSpace(strings.TrimPrefix(string(output), "\ufeff"))
	if err != nil {
		return "", fmt.Errorf("audio routing: %w (%s)", err, text)
	}
	return text, nil
}
