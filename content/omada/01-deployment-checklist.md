---
slug: omada-deployment-checklist
title: The Omada deployment checklist: plan, build, prove, hand over
summary: A four-phase checklist for TP-Link Omada installs, from PoE budget and VLAN plan to adoption order, validation and a sign-off the client can actually use.
tags: omada, networking, field-guide
---
Most Omada jobs that go wrong don't go wrong on hard problems. They go wrong because something was done out of order: SSIDs before the VLAN plan, a management VLAN change before the uplink was tagged, firewall rules before anyone proved the networks worked. This checklist exists to stop that. Work through it top to bottom and treat each box as a gate.

This is part one of a four-part Omada field guide. The others cover [the job record](/writing/omada-job-record), [troubleshooting flows](/writing/omada-troubleshooting-flows) and [field maps for common tasks](/writing/omada-field-maps-1).

> [!NOTE]
> Written against Omada Controller 5.x and 6.x. TP-Link moves menus between releases (6.0 moved switch port settings into their own Port Profile page, for example), so where a path differs, search for the setting's name.

## The example network

Every post in this series uses the same plan, so the examples line up with each other. Swap in your own values.

| Network | VLAN | Subnet | Gateway | Purpose |
| --- | --- | --- | --- | --- |
| Management | 1 (Default) | 10.10.1.0/24 | 10.10.1.1 | Controller, gateway, switches, APs |
| Staff | 10 | 10.10.10.0/24 | 10.10.10.1 | Trusted work devices |
| Guest | 20 | 10.10.20.0/24 | 10.10.20.1 | Visitors, internet only |
| IoT | 30 | 10.10.30.0/24 | 10.10.30.1 | Printers, screens, sensors |

## Phase 1: plan before you drive there

Everything in phase 1 happens at a desk. The aim is to arrive on site with no open design questions.

### Turn "we need Wi-Fi" into requirements you can test

- [ ] Internet service type, handoff location and whether the ISP gives you a static address, DHCP or PPPoE
- [ ] Device mix: laptops, phones, IoT, cameras, phones on desks
- [ ] Which traffic must be kept apart (staff, guest, IoT, management, voice)
- [ ] Guest expectations: portal or not, bandwidth limits, how long access lasts
- [ ] Coverage by area: open office, meeting rooms, warehouse, outdoors
- [ ] Anything regulatory that dictates logging, admin access or segmentation

> [!IMPORTANT]
> If you can't say how you'll prove a requirement is met, it isn't a requirement yet.

### Walk the site

- [ ] Mark AP locations on a real floor plan, with ceiling type and mounting height
- [ ] Note what will hurt RF: metal shelving, lift shafts, concrete cores, glass
- [ ] Measure cable runs from each AP and wall port back to its switch (copper runs stop at 100 m)
- [ ] Find where the rack goes, and check power, ventilation and a UPS
- [ ] Photograph the ISP handoff and any equipment you're replacing

> [!WARNING]
> Floor plans lie about ceilings. An AP planned for a drop ceiling that turns out to be exposed concrete moves, and your coverage plan moves with it.

### Build the bill of materials and the PoE budget

List every powered device per switch and add up its **maximum** draw from the datasheet, not the typical figure. Then compare it against the switch's total PoE budget and its per-port limit.

| Standard | Power at the switch port | Power at the device |
| --- | --- | --- |
| 802.3af (PoE) | 15.4 W | 12.95 W |
| 802.3at (PoE+) | 30 W | 25.5 W |
| 802.3bt Type 3 | 60 W | 51 W |

Worked example: six APs at a 13 W maximum, two cameras at 6 W and one PTZ camera at 25 W comes to 115 W. On a switch with a 150 W budget that's 77% on day one, which is too tight once a seventh AP gets added. Choose a bigger budget, or split the load across two switches.

- [ ] Every PoE device listed against a switch and a port
- [ ] Total draw at or under roughly 70% of the budget on day one
- [ ] Per-port class checked: a PoE+ AP on an af-only port will boot and then misbehave
- [ ] Gateway sized for real throughput with the features you'll turn on (IDS/IPS and VPN cost throughput)

### Write the IP and VLAN plan

- [ ] One network per purpose, named for what it does rather than where it plugs in
- [ ] Subnets sized for growth, with no overlap with any remote site you'll connect by VPN
- [ ] A reserved block at the bottom of each subnet for infrastructure, with the DHCP pool above it
- [ ] Inter-VLAN intent written in one line per network ("Guest: internet only")
- [ ] Decide where routing happens: on the gateway, or on a Layer 3 switch. This changes where your ACLs have to live.

### Plan the SSIDs

- [ ] One SSID per audience, not per floor: Staff, Guest, IoT
- [ ] Each SSID mapped to exactly one VLAN
- [ ] Security per SSID: WPA2/WPA3 for staff, WPA2-PSK on 2.4 GHz for IoT that can't do better, guest with a portal or PSK
- [ ] Bands per SSID: IoT often needs 2.4 GHz, and staff benefits from 5 and 6 GHz

### Choose and prepare the controller

Omada gives you three ways to run the controller: the **Software Controller** on your own host, a **hardware controller** (the OC series), or the **Cloud-Based Controller**. Some gateways also have a controller built in. Pick one deliberately and write down why.

- [ ] Controller version supports every device model and firmware you're installing
- [ ] Controller reachable from the management network, and not exposed to the internet
- [ ] Site created, with the right country code (it sets the legal channels and power levels) and time zone
- [ ] Site device account set: adopted devices use this account, not the standalone default
- [ ] Owner account plus named admin accounts, and no shared logins
- [ ] Auto-backup turned on, with the backup going somewhere other than the controller itself

## Phase 2: build on site, in order

### Rack and cable

- [ ] Rack stable, with power distribution and the UPS where the plan says
- [ ] Gateway, switches and patch panels mounted so you can still reach the console ports
- [ ] Every cable labelled at both ends before it's patched: `SW1-P07 / AP-OFFICE-2`
- [ ] Every run tested for continuity, and certified if the client is paying for it
- [ ] Uplinks patched first, then APs, then desks

### Adopt in dependency order

Adoption order matters because each layer depends on the one below it.

1. **Gateway first.** It hands out addresses and routes. Assume adoption replaces its standalone configuration with the site's, so capture anything you need from it before you adopt.
2. **Switches next.** Confirm the uplink is up and each switch is reachable on the management network.
3. **APs after the switch ports are ready.** An AP plugged into a port without the right native VLAN will sit in Pending, or adopt and then vanish.
4. **Everything else last:** cameras, phones, controllers for other systems.

- [ ] Each device shows **Connected**, not Pending, Provisioning or Heartbeat Missed
- [ ] Each device renamed to match its label as soon as it adopts

### Firmware before features

- [ ] Check the release notes against your controller version before upgrading anything
- [ ] Upgrade the gateway and switches first, then the APs, one layer at a time
- [ ] Confirm every device comes back **Connected** after each upgrade
- [ ] Only then build networks, SSIDs, profiles, ACLs and VPNs

### Build the configuration

- [ ] LAN networks created with VLAN IDs, gateway addresses and DHCP ranges exactly as planned
- [ ] Switch port profiles per device type: AP trunk, staff desk, IoT, uplink
- [ ] Profiles applied to ports by label, not by guesswork
- [ ] SSIDs created and mapped to VLANs, with Guest Network isolation on the guest SSID
- [ ] ACLs for the inter-VLAN intent (gateway ACLs if the gateway routes, switch ACLs if a Layer 3 switch does)
- [ ] VPN last, once local routing and ACLs are proven

> [!WARNING]
> Changing the management VLAN on a switch or AP before the path to the controller carries that VLAN is the classic way to orphan a device. Tag the uplinks first, then move management.

### Quick loop after every step

- [ ] All devices still **Connected**
- [ ] A test client on each network gets an address from the right range
- [ ] Nothing that worked a step ago has stopped working

## Phase 3: prove it works

Validation means a test you can repeat. A row of green dots in the controller is not validation.

### Every VLAN

- [ ] A test client gets a lease from the right pool
- [ ] The gateway answers, and DNS resolves through the planned resolver
- [ ] The allowed destinations work (Staff to the file server, IoT to the print server)
- [ ] The blocked destinations fail (Guest to 10.10.1.1, IoT to Staff)
- [ ] Each result recorded as pass or fail, with the command you ran

### Every SSID

- [ ] Broadcasting on the planned bands and associating with the planned security
- [ ] The client lands in the right VLAN (check the client list in the controller)
- [ ] The guest SSID cannot reach any private address

### Speed, coverage and roaming

- [ ] The same test laptop used throughout, so results are comparable
- [ ] Throughput measured at desks, meeting rooms and the worst corner, with each location noted
- [ ] Coverage walked along real routes: entrances, corridors, stairwells
- [ ] Roaming tested while moving with a live call or a continuous ping, and drops noted by location
- [ ] If you turned on fast roaming (802.11r), the oldest client on site tested too

## Phase 4: hand over

- [ ] Controller backup exported, named `client_site_YYYY-MM-DD_known-good`, and kept in two places
- [ ] Final firmware versions recorded for every device
- [ ] Job record finished (see [part two](/writing/omada-job-record))
- [ ] Client admin accounts created for named people, invitations sent, and a login tested
- [ ] Your temporary accounts removed
- [ ] A ten-minute walkthrough: which SSID is for whom, how to change the guest password, how to read device health
- [ ] Sign-off collected, with punch-list items written down rather than promised verbally

> [!IMPORTANT]
> You aren't done when the network works. You're done when someone else can run it without calling you.
