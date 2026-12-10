---
slug: omada-job-record
title: The Omada job record: documentation that survives the next visit
summary: Fill-in sheets for an Omada site, covering controller, IP plan, SSIDs, port map, inventory, ACL intent, VPN and change log, with a worked example for each.
tags: omada, networking, field-guide
---
The controller tells you what's configured. It doesn't tell you why, who asked for it, or what to check first when it breaks. That's the job record's work. This post gives you the sheets I use for Omada sites, each with a completed example you can copy.

Part two of the Omada field guide. See also [the deployment checklist](/writing/omada-deployment-checklist), [troubleshooting flows](/writing/omada-troubleshooting-flows) and [field maps](/writing/omada-field-maps-1).

## Three rules for every entry

1. **Use the controller's exact names.** If the LAN is called `Staff` in Omada, it's `Staff` here, not "staff network" or "Corp".
2. **Record what is, not what was meant.** Write down what's running. Planned changes go in the change log, labelled as planned.
3. **Every value should be checkable.** Write what you looked at and what you saw. "Looks fine" is not a value.

> [!WARNING]
> Never put a password, pre-shared key or VPN secret in the job record. Store it in a password manager and record the item's name.

## Sheet 1: site and controller

| Field | Example |
| --- | --- |
| Client | Harbour Dental Group |
| Site address | Unit 3, 14 Quay Street |
| Primary contact | Practice manager, on-site, mobile on file |
| Equipment access | Comms cupboard behind reception; key at the front desk |
| ISP / service | Fibre, static IPv4 203.0.113.40/29 |
| ISP support | Account number and support line in the password manager item "Harbour ISP" |
| Controller type | Hardware controller (OC series) |
| Controller name / IP | `harbour-oc` / 10.10.1.5 |
| Controller version | as shown under Settings, at handover |
| Omada site name | `Harbour-Quay` |
| Backups | Daily auto-backup, plus a weekly copy pulled to the MSP's storage |

> [!TIP]
> Re-check the two fields that change without you: the WAN address and the controller's reachability. Everything else only changes when someone edits it.

## Sheet 2: networks

One row per LAN. This sheet is the anchor: everything else refers back to it.

| Name | VLAN | Subnet | Gateway | DHCP pool | Reserved | Purpose |
| --- | --- | --- | --- | --- | --- | --- |
| Default | 1 | 10.10.1.0/24 | 10.10.1.1 | .100–.200 | .2–.99 infra | Management |
| Staff | 10 | 10.10.10.0/24 | 10.10.10.1 | .50–.250 | .2–.49 | Clinical and office PCs |
| Guest | 20 | 10.10.20.0/24 | 10.10.20.1 | .20–.250 | none | Waiting room |
| IoT | 30 | 10.10.30.0/24 | 10.10.30.1 | .100–.250 | .2–.99 | Printers, X-ray PC, screens |

Then one line of intent per network. If you can't write the line, you can't defend the ACLs that enforce it.

- **Default:** reachable only from Staff admin workstations and the VPN.
- **Staff:** internet access, plus printers and screens on IoT.
- **Guest:** internet only. No RFC 1918 destinations.
- **IoT:** internet for updates only; no traffic it starts itself may reach Staff.

## Sheet 3: reservations

| Device | MAC | Network | IP | Why it's fixed |
| --- | --- | --- | --- | --- |
| Reception printer | 3C:52:A1:xx:xx:xx | IoT | 10.10.30.10 | Driver points at the IP |
| X-ray workstation | 9C:6B:00:xx:xx:xx | IoT | 10.10.30.20 | Vendor firewall rule |

> [!WARNING]
> Keep reservations out of the DHCP pool. An address that is both reserved and in the pool works perfectly until the day it doesn't.

## Sheet 4: SSIDs

| SSID | Security | Bands | VLAN | Guest isolation | Audience |
| --- | --- | --- | --- | --- | --- |
| Harbour | WPA2/WPA3 | 5 + 6 GHz | 10 | off | Staff |
| Harbour-Guest | WPA2-PSK, rotated monthly | 2.4 + 5 GHz | 20 | on | Visitors |
| Harbour-Devices | WPA2-PSK | 2.4 GHz | 30 | off | IoT |

Record the security mode exactly as Omada labels it. "WPA2/WPA3" and "WPA3" behave differently on older clients, and that difference is what someone will be troubleshooting next year.

## Sheet 5: switch port map

| Switch | Port | Connected device | Profile | Native | Tagged | PoE |
| --- | --- | --- | --- | --- | --- | --- |
| SW1 | 1 | Gateway LAN uplink | Uplink-All | 1 | 10, 20, 30 | off |
| SW1 | 2 | AP-RECEPTION | AP-Trunk | 1 | 10, 20, 30 | on, 802.3at |
| SW1 | 3 | AP-SURGERY-1 | AP-Trunk | 1 | 10, 20, 30 | on, 802.3at |
| SW1 | 9 | Reception PC | Desk-Staff | 10 | none | off |
| SW1 | 10 | Reception printer | Desk-IoT | 30 | none | off |

> [!TIP]
> A port map is only as good as the labels. If the cable says `SW1-P09`, the port map row and the physical port have to agree. Fix whichever one is wrong while you're standing there.

## Sheet 6: device inventory

| Name | Model | MAC | Serial | IP | Location | Firmware |
| --- | --- | --- | --- | --- | --- | --- |
| GW1 | (gateway model) | from controller | from controller | 10.10.1.1 | Cupboard, U1 | at handover |
| SW1 | (switch model) | from controller | from controller | 10.10.1.2 | Cupboard, U2 | at handover |
| AP-RECEPTION | (AP model) | from controller | from controller | 10.10.1.11 | Ceiling, reception | at handover |

Copy model, MAC, serial and firmware from the controller's device view, not from the box. Boxes get swapped; the controller shows what's actually installed.

## Sheet 7: ACL intent

The client doesn't need rule syntax. They need to know what's allowed, what's blocked, and how you proved it.

| Rule (in order) | From | To | Action | Where it lives | Proof |
| --- | --- | --- | --- | --- | --- |
| Staff to IoT printers | Staff | IoT | Permit | Gateway ACL | Printed a test page from a Staff laptop |
| IoT to Staff | IoT | Staff | Deny | Gateway ACL | Ping from the printer VLAN timed out |
| Guest to private ranges | Guest | RFC 1918 | Deny | Guest Network option on the SSID | Guest phone couldn't open 10.10.1.1 |
| Management access | Staff admin group | Default | Permit | Gateway ACL | SSH to the switch from an admin PC |

> [!IMPORTANT]
> Record where each rule lives. If a Layer 3 switch routes between two VLANs, that traffic never reaches the gateway, and a gateway ACL for it does nothing.

## Sheet 8: VPN

| Field | Example |
| --- | --- |
| Name | `harbour-to-hq` |
| Type | Site-to-site IPsec |
| Local / remote networks | 10.10.0.0/16 to 10.20.0.0/16 |
| Peer address | HQ gateway WAN, from the HQ job record |
| Authentication | Pre-shared key, in the password manager item "IPsec harbour-hq" |
| What crosses it | Staff to HQ file and practice-management servers |
| Proof | From a Staff PC, reached the HQ server by name and by IP; tunnel showed as up on both gateways |

## Sheet 9: change log

| When | Who | Area | What changed | Why | Proof | Outcome |
| --- | --- | --- | --- | --- | --- | --- |
| 2026-11-03 14:20 GMT | Tech A | SSID | Guest PSK rotated | Monthly rotation | New PSK tested on a phone | Done |
| 2026-11-17 09:05 GMT | Tech B | Port profile | SW1-P10 Desk-IoT to Desk-Staff | Printer replaced by a PC | PC got a 10.10.10.x lease | Done; reservation removed |

Write each entry so a second technician understands it in under a minute.

## Sheet 10: handover sign-off

- [ ] Job record delivered (sheets 1–9)
- [ ] Known-good controller backup taken, named, and stored in two places
- [ ] Internet and every network verified working, with the results attached
- [ ] ACL intent confirmed against the tests in sheet 7
- [ ] VPN tested from a client on each side
- [ ] Client admin accounts created for named people, with a login tested
- [ ] Temporary installer accounts removed
- [ ] Support route agreed: how to raise an issue, and what counts as urgent
- [ ] Client responsibilities agreed: staff joiners and leavers, telling you about ISP changes
- [ ] Signed and dated by both sides, with the punch list attached
