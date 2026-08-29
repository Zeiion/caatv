//go:build windows

package control

const coreAudioPowerShellPrelude = `$coreAudioSource = @'
using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Linq;
using System.Runtime.InteropServices;
using System.Text.RegularExpressions;

namespace CAATV {
  enum EDataFlow { Render, Capture, All }
  enum ERole { Console, Multimedia, Communications }

  [ComImport, Guid("BCDE0395-E52F-467C-8E3D-C4579291692E")]
  class MMDeviceEnumeratorComObject { }

  [ComImport, Guid("A95664D2-9614-4F35-A746-DE8DB63617E6"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
  interface IMMDeviceEnumerator {
    [PreserveSig] int EnumAudioEndpoints(EDataFlow dataFlow, int stateMask, out IntPtr devices);
    [PreserveSig] int GetDefaultAudioEndpoint(EDataFlow dataFlow, ERole role, out IMMDevice device);
  }

  [ComImport, Guid("D666063F-1587-4E43-81F1-B948E807363F"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
  interface IMMDevice {
    [PreserveSig] int Activate(ref Guid iid, int clsCtx, IntPtr activationParams, [MarshalAs(UnmanagedType.IUnknown)] out object instance);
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

  public sealed class AudioSessionData {
    public uint ProcessId { get; set; }
    public string ProcessName { get; set; }
    public float Volume { get; set; }
    public bool Muted { get; set; }
  }

  sealed class AudioSessionHandle {
    public IAudioSessionControl Control;
    public ISimpleAudioVolume Volume;
    public uint ProcessId;
    public string ProcessName;
  }

  public static class CoreAudio {
    const int CLSCTX_ALL = 23;

    static IAudioSessionEnumerator Sessions() {
      var deviceEnumerator = (IMMDeviceEnumerator)(new MMDeviceEnumeratorComObject());
      IMMDevice device;
      Marshal.ThrowExceptionForHR(deviceEnumerator.GetDefaultAudioEndpoint(EDataFlow.Render, ERole.Multimedia, out device));
      var iid = typeof(IAudioSessionManager2).GUID;
      object managerObject;
      Marshal.ThrowExceptionForHR(device.Activate(ref iid, CLSCTX_ALL, IntPtr.Zero, out managerObject));
      var manager = (IAudioSessionManager2)managerObject;
      IAudioSessionEnumerator sessions;
      Marshal.ThrowExceptionForHR(manager.GetSessionEnumerator(out sessions));
      return sessions;
    }

    static AudioSessionHandle[] Handles() {
      var result = new List<AudioSessionHandle>();
      var sessions = Sessions();
      int count;
      Marshal.ThrowExceptionForHR(sessions.GetCount(out count));
      for (var i = 0; i < count; i++) {
        IAudioSessionControl control;
        if (sessions.GetSession(i, out control) < 0 || control == null) continue;
        var control2 = control as IAudioSessionControl2;
        var volume = control as ISimpleAudioVolume;
        if (control2 == null || volume == null) continue;
        uint processId;
        if (control2.GetProcessId(out processId) < 0 || processId == 0) continue;
        string processName;
        try { processName = Process.GetProcessById((int)processId).ProcessName; }
        catch { continue; }
        result.Add(new AudioSessionHandle { Control = control, Volume = volume, ProcessId = processId, ProcessName = processName });
      }
      return result.ToArray();
    }

    static string NormalizeProcess(string value) {
      value = (value ?? "").Trim().ToLowerInvariant();
      if (value.EndsWith(".exe")) value = value.Substring(0, value.Length - 4);
      return value;
    }

    static string CompactProcess(string value) {
      return Regex.Replace(NormalizeProcess(value), "[^a-z0-9]", "");
    }

    public static bool Matches(string sourceAppId, string processName) {
      var process = NormalizeProcess(processName);
      var source = NormalizeProcess(sourceAppId);
      if (process.Length < 2 || source.Length < 2) return false;
      if (source == process) return true;
      var compactProcess = CompactProcess(process);
      return Regex.Matches(source, "[a-z0-9_-]+")
        .Cast<Match>()
        .Select(match => NormalizeProcess(match.Value))
        .Any(token => token == process || CompactProcess(token) == compactProcess);
    }

    public static AudioSessionData[] List() {
      var result = new List<AudioSessionData>();
      foreach (var handle in Handles()) {
        float level;
        bool muted;
        if (handle.Volume.GetMasterVolume(out level) < 0 || handle.Volume.GetMute(out muted) < 0) continue;
        result.Add(new AudioSessionData { ProcessId = handle.ProcessId, ProcessName = handle.ProcessName, Volume = level, Muted = muted });
      }
      return result.ToArray();
    }

    public static int Control(string sourceAppId, string action, float value) {
      var matches = Handles().Where(handle => Matches(sourceAppId, handle.ProcessName)).ToArray();
      if (matches.Length == 0) throw new InvalidOperationException("matching audio session not found");
      action = (action ?? "").Trim().ToLowerInvariant();
      var eventContext = Guid.Empty;
      if (action == "set_volume") {
        value = Math.Max(0, Math.Min(1, value));
        foreach (var handle in matches) Marshal.ThrowExceptionForHR(handle.Volume.SetMasterVolume(value, ref eventContext));
        return matches.Length;
      }
      bool muted;
      if (action == "mute") muted = true;
      else if (action == "unmute") muted = false;
      else if (action == "toggle_mute") {
        muted = false;
        foreach (var handle in matches) {
          bool current;
          if (handle.Volume.GetMute(out current) >= 0 && !current) { muted = true; break; }
        }
      } else throw new InvalidOperationException("unsupported audio session action");
      foreach (var handle in matches) Marshal.ThrowExceptionForHR(handle.Volume.SetMute(muted, ref eventContext));
      return matches.Length;
    }
  }
}
'@
Add-Type -TypeDefinition $coreAudioSource -Language CSharp
`
