# Notices

GoTerm's RIPscrip engine (rip.go, rip_draw.go, rip_text.go, rip_ui.go, rip_data.go) is derived from
SyncTERM's ripper.c (https://gitlab.synchro.net/main/sbbs, src/syncterm), Copyright Stephen Hurd and
contributors, licensed under the GNU General Public License version 2 or (at your option) any later version.
The data tables in rip_data.go (Borland stroke fonts, the 8x8 and 7x8 bitmap fonts, font metrics, the EGA
palette and the BGI sine table) were extracted from that file.

GoTerm's audio APC, CTerm font and picture-mask code also follow SyncTERM's behaviour.

Because this derived code is under the GPL, a GoTerm build that includes it is distributed under the GPL as well
(version 2 or later): whoever receives the program must be able to get the complete source code. The release
source zip contains it.
