---
slug: omada-field-maps-1
title: Omada field maps, part 1: eight tasks from change to proof
summary: Short, repeatable Omada procedures (adopting across subnets, management VLANs, port profiles, SSIDs, guest isolation, ACLs, VPN and backups), each ending in a verification step.
tags: omada, networking, field-guide
---
A field map is one task on one screen: where to go, what to change, how to prove it worked, and the mistake to avoid. These eight cover the work I do on nearly every Omada site. They all use the example network from [the deployment checklist](/writing/omada-deployment-checklist): Management on VLAN 1, Staff 10, Guest 20, IoT 30, all in 10.10.x.0/24.

Part four of the Omada field guide, with more maps to come. See also [the job record](/writing/omada-job-record) and [troubleshooting flows](/writing/omada-troubleshooting-flows).

> [!NOTE]
> Menu paths below use Controller 5.x names. On 6.x, switch port settings live on their own Port Profile page, and some menus are grouped differently. The setting names themselves haven't changed.

---

## Map 1: adopt devices on another subnet

**Where:** the DHCP server for the device's subnet (on an Omada gateway, the LAN's DHCP options).

**Change:**

1. Add DHCP Option 138 with the controller's IP address, `10.10.1.5`.
2. Make sure the device's subnet can reach the controller on UDP 29810 and TCP 29814 (plus 29817 on Controller 6.x).
3. Renew the device's lease: power-cycle it, or bounce its port.

**Verify:**

- [ ] The device appears as Pending on the controller
- [ ] It adopts and stays Connected through a reboot

> [!WARNING]
> Option 138 needs Controller 5.9 or later. On older controllers, or where you don't control DHCP, set the Inform URL on the device itself, or use the Discovery Utility from a PC in that subnet.

---

## Map 2: move a switch onto a management VLAN without losing it

**Where:** the switch's device settings (its Management VLAN or IP settings), plus the profile on its uplink port.

**Change:**

1. First, make sure every hop between the switch and the controller carries the management VLAN, tagged or native.
2. Give the switch a fixed address: a DHCP reservation, or a static IP in the reserved block.
3. Now change the switch's management VLAN.
4. Wait for it to reprovision before touching the next switch.

**Verify:**

- [ ] The switch returns to Connected with its new management address
- [ ] The controller can still reach it after a reboot

> [!WARNING]
> Work from the switch furthest from the controller back towards the core. Move the core first and every switch behind it loses its path at once.

---

## Map 3: build a port profile for staff desks

**Where:** Settings › Wired Networks › LAN › Profiles on 5.x, or the Port Profile page on 6.x.

**Change:**

1. Create a profile `Desk-Staff`: native network **Staff** (VLAN 10), no tagged networks.
2. Turn on loopback detection, and leave PoE off unless desks have phones.
3. Apply it to the desk ports, using the labels on the cables rather than port numbers from memory.

**Verify:**

- [ ] A laptop on a desk port gets a 10.10.10.x lease
- [ ] The same laptop cannot see any other VLAN (no tagged traffic reaches it)

> [!IMPORTANT]
> Don't leave desk ports on the default profile that tags every network. It works, which is exactly why it gets left in place, and it hands every VLAN to whatever is plugged into the wall.

---

## Map 4: put an SSID on its own VLAN

**Where:** Settings › Wireless Networks › WLAN, opening the SSID's advanced settings.

**Change:**

1. Create the SSID `Harbour-Devices` with WPA2-PSK on 2.4 GHz.
2. Set its VLAN to **IoT** (30).
3. Check the AP ports use a profile that tags VLAN 30 (`AP-Trunk`: native 1, tagged 10, 20 and 30).

**Verify:**

- [ ] A phone joined to the SSID gets a 10.10.30.x lease
- [ ] The controller's client list shows the phone on the IoT network

> [!TIP]
> An SSID that associates but never gets an address almost always means its VLAN isn't tagged on the AP's switch port.

---

## Map 5: isolate guests properly

**Where:** the guest SSID's settings, and Authentication › Portal if you want a portal.

**Change:**

1. On the guest SSID, set its VLAN to **Guest** (20) and turn on **Guest Network**. That blocks guest clients from private address ranges.
2. Optionally add a portal (a simple password or a terms-of-use page) and a rate limit.
3. If the guest network uses an internal DNS server, add an explicit allow for DNS to that server only. Otherwise give guests a public resolver.

**Verify:**

- [ ] A guest phone loads a public website
- [ ] The guest phone cannot open `http://10.10.1.1` or ping any 10.10.x.x address
- [ ] Two guest phones cannot reach each other

---

## Map 6: stop IoT from reaching Staff

**Where:** Settings › Network Security › ACL › Gateway ACL (if the gateway routes), or Switch ACL (if a Layer 3 switch routes).

**Change:**

1. Create an IP group, or use the network objects, for **Staff** and **IoT**.
2. Add a rule: permit Staff to IoT, so staff can still print.
3. Below it, add a rule: deny IoT to Staff, direction LAN to LAN.
4. Check the rule order: the permit sits above the deny.

**Verify:**

- [ ] A Staff laptop can print to 10.10.30.10
- [ ] A device on IoT cannot ping 10.10.10.x
- [ ] Both results recorded in the job record's ACL sheet

> [!WARNING]
> If Staff and IoT have interfaces on a Layer 3 switch, their traffic never reaches the gateway, so a gateway ACL quietly does nothing. Put the rule where the routing happens.

---

## Map 7: connect two sites with IPsec

**Where:** VPN settings on each Omada gateway, or the controller's site-to-site VPN feature when both gateways are on the same controller.

**Change:**

1. Confirm the subnets don't overlap: this site uses 10.10.0.0/16 and HQ uses 10.20.0.0/16.
2. Create the tunnel with matching peer addresses, pre-shared key and proposals on both sides. Store the key in the password manager.
3. List only the networks that need to cross the tunnel. Staff should, Guest shouldn't.
4. Allow UDP 500 and 4500 through anything that sits in front of either gateway.

**Verify:**

- [ ] The tunnel shows as up on both gateways
- [ ] A Staff PC here reaches an HQ server, and an HQ PC reaches a server here
- [ ] Guest cannot reach HQ

---

## Map 8: make backups you can actually restore

**Where:** Settings › Maintenance › Backup & Restore.

**Change:**

1. Turn on auto-backup on a daily schedule with sensible retention.
2. Point it at storage that doesn't die with the controller: a USB stick in a hardware controller is better than nothing, and a copy pulled off-box is better still.
3. After handover, export a manual backup named `client_site_YYYY-MM-DD_known-good`.

**Verify:**

- [ ] The backup file exists, has a sensible size and a current date
- [ ] Once per client, restore it to a spare or test controller and check the sites, networks, SSIDs and devices are all present

> [!IMPORTANT]
> A backup you have never restored is a hope, not a backup.
