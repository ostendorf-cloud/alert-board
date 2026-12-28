# SPDX-License-Identifier: Elastic-2.0
"""Check the chart lookup against ISO 3166-1 and the text rules of static-server."""

import json
import unittest
from pathlib import Path

CHART = Path(__file__).resolve().parents[1] / "charts" / "alert-board"
# Assigned alpha-2 codes from iso-codes, iso_3166-1.json.
ASSIGNED = """
AD AE AF AG AI AL AM AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BJ BL BM BN
BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ
DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL
GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM
JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME
MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP
NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD
SE SG SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO
TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS YE YT ZA ZM ZW
"""
EU = "AT BE BG CY CZ DE DK EE ES FI FR GR HR HU IE IT LT LU LV MT NL PL PT RO SE SI SK"


class CountryTests(unittest.TestCase):
    def test_localized_names(self) -> None:
        countries = json.loads((CHART / "countries.json").read_text(encoding="utf-8"))
        self.assertCountEqual(countries, ASSIGNED.split())
        for code, country in countries.items():
            with self.subTest(code=code):
                self.assertIs(country["eu"], code in EU.split())
                for locale in ("en-US", "de-DE"):
                    name = country[locale]
                    self.assertTrue(name.strip())
                    self.assertRegex(name, r"^[A-Za-z0-9 _.,:@/+()!?#~*-]{1,200}\Z")

    def test_german_initial_umlauts(self) -> None:
        countries = json.loads((CHART / "countries.json").read_text(encoding="utf-8"))
        for code, name in {
            "EG": "Aegypten",
            "ET": "Aethiopien",
            "GQ": "Aequatorialguinea",
            "UM": "Amerikanische Ueberseeinseln",
        }.items():
            with self.subTest(code=code):
                self.assertEqual(countries[code]["de-DE"], name)
