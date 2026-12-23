# Standards and scope

The 3GPP and ETSI archives and the 3GPP change requests were checked on
**2026-12-23**.

| Document | Version | Clauses used | Sources |
| --- | --- | --- | --- |
| 3GPP TS 23.032, *Universal Geographical Area Description (GAD)* | V19.0.0 (2025-09) | §§5.3, 5.6 horizontal axes, §6 coding, §7.2 Table 2a, §7.3 figures, §8 velocity, Annex A | [3GPP archive](https://www.3gpp.org/ftp/Specs/archive/23_series/23.032/) (`23032-j00.zip`, 2025-10-06), [ETSI TS 123 032 V19.0.0](https://www.etsi.org/deliver/etsi_ts/123000_123099/123032/19.00.00_60/ts_123032v190000p.pdf) |

The newest 3GPP archive file is `23032-j00.zip` and the latest
[ETSI publication](https://www.etsi.org/deliver/etsi_ts/123000_123099/123032/)
is 19.00.00. The [3GPP change request database](https://portal.3gpp.org/ChangeRequests.aspx?q=1&specnumber=23.032)
lists CR 0030 (SP-241465, approved at SA#106, 2024-12, first in V18.3.0)
as the latest change request to TS 23.032. The ETSI PDF renders the
figures and equations embedded as images in the archive's Word file.

## Scope

TS 23.032 codes eleven shapes in octets (§7.3) and four velocity types (§8,
Table 3); this module decodes, encodes and validates all of them. The shapes of
§5.8 to §5.12 (local and relative locations, range and direction) and the
relative velocity of §8.4a have no octet coding there and are out of scope, as
are the polygon geometry rules of §5.4 (no crossing lines, no diametrically
opposed successive points).

The field layouts of the high-accuracy shapes (§7.3.3a, §7.3.3b, §7.3.6a and
§7.3.6b) exist only as figures; Annex A gives the compact notation of the other
shapes and of the velocity types.

## Where the specification is inconsistent or silent

- §5.6 specifies r1 ≥ r2 for the horizontal axes. Sections 6 and 7 give no
  receiver rule for reversed axes. To preserve received positions byte for
  byte, `Decode`, `Validate` and `Encode` accept `SemiMajor < SemiMinor`.
  Senders can use `CheckAxes` for all six ellipse and ellipsoid shapes
  (§§5.3–5.3b, 5.6–5.6b). Equal axes pass. Only the horizontal axes must
  share a range (§§7.3.3b, 7.3.6b). The vertical axis is independent.
- §6.1 mentions +180° longitude, but the bin rule would require N = 2^23,
  outside the signed 24-bit field. `LongitudeFromDegrees` rejects +180°
  and accepts −180° for the same meridian.
- Figure 17 (§8.15) draws the velocity type of horizontal with vertical velocity
  and uncertainty as `0010`; Table 3 and Annex A give `0011`. The code follows
  Table 3.
- §6.1a maps a latitude of +90° to N = 2^31, which a 32-bit two's complement
  field cannot hold. The code uses 2^31−1, extending the top bin to include 90°
  as §6.1 does for the 24-bit latitude.
- §6.5 calls confidence codes 100 < K ≤ 128 unusable; the field has 7 bits, so
  the range is 101 to 127. Decoding accepts and preserves them; `Percent`
  reports them, like 0, as no information.
- §8.8 says bearing codes 360 ≤ N < 511 are not used; 511 is as unusable, since
  N ≤ b < N+1 puts it outside 0° to 360°. Bearings 360 to 511 are rejected.
- The functions of §6.2, §6.2a, §6.2b, §6.4 and §8.11 give the value of each
  code but no rule for choosing a code. The constructors choose the smallest code
  whose value is at least the input. For distances, both directions use the
  exact formula rounded once to the nearest float64. High-accuracy horizontal
  and vertical fields share the §6.2a and §6.2b tables (§§7.3.6a, 7.3.6b).
  Extended codes 254 and 255 mean 200 m and over 200 m respectively.
- §6.3a defines a = N·2^−7 without a bin rule. The constructor checks the
  inclusive range −500 to 10000 m before applying ⌊128·a⌋ as in §6.1a.
- Annex A writes every spare bit as `<spare>` while the figures mark some as
  "0 spare" and the type-of-shape octet as "spare". Decoding requires all of
  them to be zero (issue #1).
- The example tables are approximate: Table 1 prints 3034.8 m as "3 km",
  20474.0 m as "20 km" and 1806.6 km as "1800 km"; Table 6.2a-1 truncates to five
  decimals and Table 6.2b-1 rounds. The tests compare each row at the precision
  it is printed.

## Independent decoders

The classic and high-accuracy shapes and the velocity types are cross-checked
against Wireshark's GAD dissector and libosmocore's GAD code; versions, the
regeneration procedure and the defects found in those decoders are in
[testdata/crosscheck/README.md](testdata/crosscheck/README.md).

Recheck the archive for newer versions before a significant revisit of this
package, and update this file with the date of the check.
