package com.zeiion.caatv.mobile

import org.junit.Assert.*
import org.junit.Test

class ReceiverReconnectPolicyTest {
    @Test fun addressChangeReconnectsOnlyTheRememberedComputer() {
        assertTrue(ReceiverReconnectPolicy.shouldReconnect("pc", "http://old/remote", false, "pc", "http://new/remote"))
        assertFalse(ReceiverReconnectPolicy.shouldReconnect("pc", "http://old/remote", false, "other", "http://new/remote"))
        assertFalse(ReceiverReconnectPolicy.shouldReconnect("pc", "http://same/remote", false, "pc", "http://same/remote"))
    }

    @Test fun intentionalPickerCannotAutomaticallyJumpBack() {
        assertFalse(ReceiverReconnectPolicy.shouldReconnect("pc", "", false, "pc", "http://new/remote"))
        assertTrue(ReceiverReconnectPolicy.shouldReconnect("pc", "", true, "pc", "http://new/remote"))
    }

    @Test fun reusedAddressWithAnotherHostIdentityIsRejected() {
        assertFalse(ReceiverReconnectPolicy.accepts("original", "new-owner"))
        assertFalse(ReceiverReconnectPolicy.accepts("original", ""))
        assertTrue(ReceiverReconnectPolicy.accepts("original", "original"))
        assertTrue(ReceiverReconnectPolicy.accepts("http://legacy/remote", "actual-id"))
    }

    @Test fun staleProbeCannotOverrideManualSelectionOrNewDiscovery() {
        val state = ReceiverReconnectPolicy()
        val oldAddressProbe = state.beginAttempt()
        val newlyDiscoveredAddress = state.beginAttempt()
        assertFalse(state.isCurrent(oldAddressProbe))
        assertTrue(state.isCurrent(newlyDiscoveredAddress))
        state.invalidate()
        assertFalse(state.isCurrent(newlyDiscoveredAddress))
    }
}
