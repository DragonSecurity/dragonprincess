---
slug: omada-troubleshooting-flows
title: Omada troubleshooting flows: start where the packet starts
summary: Layered troubleshooting for Omada networks (power, link, IP, adoption, Wi-Fi clients, then VLANs, ACLs and VPNs), with the proof that closes each step.
tags: omada, networking, field-guide, troubleshooting
---
Almost every wasted hour I've seen on an Omada site came from starting in the wrong layer: rewriting ACLs for a problem that was a bad patch lead, or factory-resetting an AP that had no power budget left. These flows run bottom-up. Each step ends in a **proof**. Don't move up a layer until you have it.

Part three of the Omada field guide. See also [the deployment checklist](/writing/omada-deployment-checklist), [the job record](/writing/omada-job-record) and [field maps](/writing/omada-field-maps-1).

## Reference: what the controller needs to reach

Most "won't adopt" tickets are a path problem. These are the ports TP-Link documents for current controllers:

| Port | Protocol | Used for |
| --- | --- | --- |
| 29810 | UDP | Device discovery |
| 29811–29813 | TCP | Management, adoption and upgrades for older (v4-era) firmware |
| 29814 | TCP | Device management for firmware built for Controller 5.x and later |
| 29815 | TCP | Device info, packet captures and DPI statistics (5.9+) |
| 29816 | TCP | Remote terminal sessions to devices (5.9+) |
| 29817 | TCP | Device communication added in Controller 6.0 |
| 27001 | UDP | Omada app discovering the controller on the local network |
| 8043 / 8088 | TCP | Controller web UI, HTTPS and HTTP (Software Controller defaults) |

> [!TIP]
> If the controller runs on a host with its own firewall, open these on the host too. A Linux box with `ufw` enabled will discover devices and then never finish adopting them.

## Reference: what the device status is telling you

| Status | Meaning | First thing to check |
| --- | --- | --- |
| Pending | Seen, not adopted | Adopt it, or work out why it's on this controller |
| Managed by Others | Belongs to another controller | Forget it on the old controller, or factory-reset it |
| Adopting / Provisioning / Configuring | Mid-adoption or applying config | Wait; don't pull power during an upgrade |
| Connected | Healthy and managed | n/a |
| Heartbeat Missed | No inform for about 30 seconds; becomes Disconnected after about 5 minutes | Path from device to controller, and its management VLAN |
| Isolated | A mesh AP that has lost its uplink to a wired AP | Mesh parent, or run a cable |
| Disconnected | Gone | Power and link first |

## Flow 1: power and PoE

**Symptom:** no LEDs, a boot loop, or a device that drops whenever another one is plugged in.

1. Confirm what the device needs: 802.3af, 802.3at or 802.3bt, from its datasheet.
2. Check the switch port is enabled and PoE is on for that port or profile.
3. Look at the switch's PoE budget in the controller. If total draw is near the limit, the switch sheds the lowest-priority ports first.
4. Swap in a cable you know is good. Cheap CCA (copper-clad aluminium) cable passes data tests and fails under PoE load.
5. Prove it directly: power the device from a known-good injector of the right class.

**Proof:** the device boots and stays up for five minutes on the port it will live on.

> [!IMPORTANT]
> Power faults impersonate everything above them: link flaps, adoption loops, "random" Wi-Fi drops. Rule power out before you touch configuration.

## Flow 2: physical link

**Symptom:** link down, link at 100 Mb/s instead of 1 Gb/s, or a link that flaps.

1. Read the port's negotiated speed and duplex in the controller. A gigabit link stuck at 100 Mb/s usually means one bad pair.
2. Run the switch's cable test, if your model supports it, and compare the fault distance with the run length.
3. Reseat or re-terminate both ends. Most faults sit in the last 30 cm: keystones, patch leads, a crushed run behind a rack.
4. Check for loops: two ports patched together in a wall plate will take down a flat network. Make sure loop prevention (Loopback Detection or STP) is enabled.
5. For SFP uplinks, check the module type and speed match on both ends.

**Proof:** the link holds at the expected speed with no errors climbing in the port counters.

## Flow 3: IP connectivity

**Symptom:** link is up, but the client has no address, a 169.254.x.x address, or no internet.

1. Which VLAN is the client actually in? Check the port's profile (native VLAN) or the SSID's VLAN.
2. Is the DHCP pool for that LAN exhausted, or overlapping a reservation?
3. Can the client reach its gateway? If not, the VLAN isn't tagged somewhere on the path between the client and the gateway.
4. Gateway yes, internet no? Check the WAN status and DNS. Use the controller's network check tool, or ping from the gateway, so you know whether the fault is upstream of you.
5. On networks routed by a Layer 3 switch, check the switch has a default route to the gateway, and that the gateway has return routes for those subnets.

**Proof:** the client holds a lease from the right pool, reaches its gateway, resolves a name and loads a page.

> [!WARNING]
> "VLAN not tagged on one hop" is the most common cause of no-DHCP on Omada sites. Follow the path port by port: access port, uplink, every trunk between, then the gateway's LAN port.

## Flow 4: adoption

**Symptom:** the device never appears, sits in Pending, cycles through Provisioning, or shows Heartbeat Missed.

1. **Never appears?** It's on another subnet from the controller, or 29810/UDP is blocked. Tell it where the controller is, using one of:
   - DHCP Option 138 with the controller's IP (Controller 5.9 or later)
   - the Inform URL set on the device's own web UI
   - the Omada Discovery Utility on a PC in the device's subnet
2. **Managed by Others?** Forget it on the old controller. If you can't, factory-reset it.
3. **Stuck in Provisioning?** The controller can see the device, but the device can't hold its management connection. Check 29814 (and 29817 on 6.x) from the device's subnet to the controller.
4. **Adopts, then Heartbeat Missed?** Something cut the management path after adoption. Usually that's a management VLAN change the uplink doesn't carry, or a gateway ACL catching management traffic.
5. **Firmware too old for the controller?** Upgrade it in standalone mode, then adopt.

**Proof:** the device shows Connected and stays Connected through a reboot.

> [!TIP]
> Change one thing at a time. If you change the AP's management VLAN and the switch profile together and it breaks, you've learned nothing.

## Flow 5: Wi-Fi clients

### Can't connect

1. Is the SSID broadcasting on the band the client supports? IoT devices are often 2.4 GHz only.
2. Security mismatch: a WPA2-only client on a WPA3-only SSID will fail without saying why. Use WPA2/WPA3 where mixed clients exist.
3. Fast roaming (802.11r) confuses some older clients. Test with it off.
4. Portal SSID: can the client resolve and reach the portal before authenticating?

### Connects, but no internet

1. Is the SSID mapped to the right VLAN, and is that VLAN tagged to the AP's port?
2. Does the guest network's isolation block something the client actually needs, such as a local DNS server?

### Slow

1. Check signal and SNR in the client's detail view. A weak signal is a placement problem, not a settings problem.
2. Channel width: 80 or 160 MHz in a dense 5 GHz environment can be slower than 40 MHz.
3. Is the client stuck on 2.4 GHz? Check band steering, and whether the client even supports 5 GHz.
4. Count clients per AP and per radio. One AP serving a full waiting room needs help.
5. Run a wired speed test from the same switch to separate the WAN from the Wi-Fi.

**Proof:** the same test device, at the same spot, gets consistent results across three runs.

## Flow 6: VLANs, ACLs and VPN

### Traffic that should be blocked isn't

1. Where does routing happen for these two VLANs? If a Layer 3 switch routes them, the gateway ACL never sees the traffic. Move the rule to a switch ACL.
2. ACLs are evaluated in order. A broad permit above your deny wins.
3. Check direction: LAN to LAN rules name a source and a destination network. Swapping them is easy to do.

### Traffic that should be allowed isn't

1. Test with the exact source and destination, by IP, before blaming DNS.
2. Look for a deny-all rule that sits above your permit.
3. Guest Network isolation on an SSID blocks private destinations regardless of your ACLs.

### Site-to-site VPN

1. Is the tunnel up on both gateways? If not, check the peer addresses, pre-shared keys and proposals on both sides, and that UDP 500 and 4500 reach both WANs.
2. Is the tunnel up but no traffic flowing? Check for overlapping subnets (two sites both on 192.168.0.0/24 can't route to each other), the local and remote networks configured on each side, and the ACLs on each end.
3. Is traffic one-way? There's a missing route or an ACL on the far side. Test from both ends.

**Proof:** one allowed-path test and one blocked-path test per rule, both recorded in the [job record](/writing/omada-job-record).
