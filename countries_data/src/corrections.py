"""Editorial corrections applied on top of REST Countries.

They live here, not in the generated JSON, so a new download never undoes them.
Keys are GeoBingo country IDs (see ``normalize_country``).
"""

from __future__ import annotations

# The French overseas departments are part of the EU, but outside the Schengen area.
_OUTSIDE_SCHENGEN = {"schengen": False}

MEMBERSHIP_CORRECTIONS: dict[str, dict[str, bool]] = {
    "IDN": {"brics": True},  # Joined BRICS in January 2025.
    "TLS": {"asean": True},  # Joined ASEAN on 26 October 2025.
    "ARE": {"opec": False},  # Left OPEC on 1 May 2026.
    "GLP": _OUTSIDE_SCHENGEN,
    "GUF": _OUTSIDE_SCHENGEN,
    "MTQ": _OUTSIDE_SCHENGEN,
    "MYT": _OUTSIDE_SCHENGEN,
    "REU": _OUTSIDE_SCHENGEN,
}

# REST Countries lists no land borders for the nations of Great Britain.
BORDER_CORRECTIONS: dict[str, list[str]] = {
    "ENG": ["SCO", "WAL"],
    "SCO": ["ENG"],
    "WAL": ["ENG"],
}

# What a player can see on each flag, coats of arms included. Curated from the
# REST Countries descriptions and checked against the flag images.
#   cross: diagonal crosses, the Union Jack and crosses on crowns count,
#   constellations do not.
FLAG_FEATURES: dict[str, frozenset[str]] = {
    "animal": frozenset(
        """
        AIA ALB AND ASM BLM BMU BOL BTN CXR CYM DMA ECU EGY ESP FJI FLK GTM HRV
        JEY KAZ KIR LKA MDA MEX MNE MYT PNG SGS SHN SPM SRB SXM TCA UGA VIR WAL
        ZMB ZWE
        """.split()
    ),
    "cross": frozenset(
        """
        AIA ALA AUS BDI BLM BMU BVT CHE COK CYM DMA DNK DOM ENG ESP FIN FJI FLK
        FRO GBR GEO GGY GRC HMD IOT ISL JAM JEY LIE MDA MLT MNE MSR NIR NIU NOR
        NZL PCN SCO SGS SHN SJM SMR SPM SRB SVK SWE TCA TON TUV VAT VGB WLF
        """.split()
    ),
    "green": frozenset(
        """
        AFG ARE AZE BDI BEN BFA BGD BGR BLR BLZ BMU BOL BRA CAF CCK CIV CMR COG
        COM CRI CXR CYM CYP DJI DMA DOM DZA ECU ERI ESH ETH FJI FLK GAB GHA GIN
        GLP GMB GNB GNQ GRD GTM GUF GUM GUY HTI HUN IND IOT IRL IRN IRQ ITA JAM
        JOR KEN KNA KWT LBN LBY LKA LSO LTU MAC MAR MDA MDG MDV MEX MLI MMR MNE
        MOZ MRT MSR MTQ MUS MWI NAM NCL NER NFK NGA NIC OMN PAK PCN PRT PRY PSE
        RWA SAU SDN SEN SGS SLB SLE SLV SMR SPM SSD STP SUR SXM SYC SYR TCA TGO
        TJK TKM TZA UZB VCT VGB VIR VUT WAL XAB XSL ZAF ZMB ZWE
        """.split()
    ),
    "star": frozenset(
        """
        ABW AGO ATF AUS AZE BDI BES BFA BIH BOL BRA CAF CCK CHL CHN CMR COD COK
        COM CPV CRI CUB CUW CXR CYM DJI DMA DZA ESH ETH FSM GHA GNB GNQ GRD GUF
        HKG HMD HND HRV ISR JOR KNA LBR LBY MAC MAR MDA MHL MMR MNP MOZ MRT MYS
        NIR NIU NRU NZL PAK PAN PHL PNG PRI PRK PRY SEN SGP SLB SOM SSD STP SUR
        SVN SYR TGO TJK TKL TKM TLS TUN TUR TUV UMI UNK USA UZB VEN VNM WSM XAB
        XNC XSL ZWE
        """.split()
    ),
}


def correct_memberships(
    country_id: str | None,
    memberships: dict[str, bool],
) -> dict[str, bool]:
    return {**memberships, **MEMBERSHIP_CORRECTIONS.get(country_id or "", {})}


def correct_borders(country_id: str | None, borders: list[str]) -> list[str]:
    return list(BORDER_CORRECTIONS.get(country_id or "", borders))


def flag_features(country_id: str | None) -> list[str]:
    return sorted(
        feature
        for feature, countries in FLAG_FEATURES.items()
        if country_id in countries
    )
